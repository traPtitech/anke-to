package main

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/traPtitech/anke-to/openapi"
)

func TestQuestionnaireListVisibility(t *testing.T) {
	request, _ := newTestAPI(t)
	prefix := "List" + uuid.NewString()
	created := map[int]int{}
	t.Cleanup(func() { cleanupSpecQuestionnaires(t, created) })
	create := func(admin string, published bool) int {
		t.Helper()
		question := openapi.NewQuestion{Title: "参加日"}
		require.NoError(t, question.FromQuestionSettingsText(openapi.QuestionSettingsText{QuestionType: "Text"}))
		rec := request(http.MethodPost, "/api/questionnaires", admin, openapi.NewQuestionnaire{
			Title: prefix + admin, ResponseViewableBy: "admins", IsPublished: published,
			Admin:     openapi.UsersAndGroups{Users: []string{admin}, Groups: []uuid.UUID{}},
			Target:    openapi.UsersAndGroups{Users: []string{}, Groups: []uuid.UUID{}},
			Questions: []openapi.NewQuestion{question},
		})
		require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
		var detail openapi.QuestionnaireDetail
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &detail))
		created[detail.QuestionnaireId] = detail.QuestionnaireId
		return detail.QuestionnaireId
	}
	mine := create("alice", true)
	draft := create("alice", false)
	other := create("bob", true)
	create("bob", false)
	for _, tc := range []struct {
		name, query string
		want        []int
	}{
		{"default hides all drafts", "", []int{mine, other}},
		{"managed includes own drafts", "&onlyAdministratedByMe=true", []int{mine, draft}},
		{"explicit draft filter cannot expose another admin's draft", "&isDraft=true&onlyAdministratedByMe=false", []int{draft}},
		{"published managed excludes own drafts", "&onlyAdministratedByMe=true&isDraft=false", []int{mine}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := "/api/questionnaires?search=" + prefix + tc.query
			for _, countOnly := range []bool{false, true} {
				if countOnly {
					path += "&countOnly=true&page=999"
				}
				rec := request(http.MethodGet, path, "alice", nil)
				require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
				var list openapi.QuestionnaireList
				require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &list))
				require.Equal(t, len(tc.want), list.TotalRecords)
				require.NotNil(t, list.Questionnaires)
				if countOnly {
					require.Empty(t, list.Questionnaires)
					continue
				}
				var ids []int
				for _, q := range list.Questionnaires {
					ids = append(ids, q.QuestionnaireId)
				}
				require.ElementsMatch(t, tc.want, ids)
			}
		})
	}
	t.Run("invalid search is a client error", func(t *testing.T) {
		rec := request(http.MethodGet, "/api/questionnaires?search=%5B", "alice", nil)
		require.Equal(t, http.StatusBadRequest, rec.Code)
	})
}
