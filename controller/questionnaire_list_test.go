package controller

import (
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/traPtitech/anke-to/model"
	"github.com/traPtitech/anke-to/openapi"
)

func postListQuestionnaire(t *testing.T, params openapi.PostQuestionnaireJSONRequestBody) int {
	t.Helper()
	detail, err := q.PostQuestionnaire(newTestEchoContext(), params)
	require.NoError(t, err)
	// The test runner discards the schema. Concurrent deletes can conflict with response writes.
	return detail.QuestionnaireId
}

func postSampleResponse(t *testing.T, id int, user string, draft bool) int {
	t.Helper()
	res, err := q.PostQuestionnaireResponse(newTestEchoContext(), id, sampleAnswersFor(t, id, draft), user)
	require.NoError(t, err)
	return res.ResponseId
}

func TestGetQuestionnaires(t *testing.T) {
	t.Parallel()
	// Keep the result set independent of other tests sharing the database.
	prefix := uuid.NewString()
	post := func(title, admin, target string, published bool) int {
		t.Helper()
		params := newSampleQuestionnaire()
		params.Title = prefix + title
		params.Admin.Users = []string{admin}
		params.Target.Users = []string{target}
		params.IsPublished = published
		return postListQuestionnaire(t, params)
	}
	a := post(" A", userThree, userOne, true)
	b := post(" B", userOne, userThree, true)
	draft := post(" C", userThree, userOne, false)
	postListQuestionnaire(t, newSampleQuestionnaire())

	type params = openapi.GetQuestionnairesParams
	for _, tc := range []struct {
		name, user string
		query      params
		want       []int
	}{
		{"published", userThree, params{}, []int{a, b}},
		{"target", userOne, params{OnlyTargetingMe: new(true)}, []int{a}},
		{"not targeted", userFive, params{OnlyTargetingMe: new(true)}, nil},
		{"admin including own draft", userThree, params{OnlyAdministratedByMe: new(true)}, []int{a, draft}},
		{"not admin", userFive, params{OnlyAdministratedByMe: new(true)}, nil},
		{"own drafts", userThree, params{IsDraft: new(true)}, []int{draft}},
		{"other user's drafts", userOne, params{IsDraft: new(true)}, nil},
		{"admin and target", userOne, params{OnlyTargetingMe: new(true), OnlyAdministratedByMe: new(true)}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.query.Search = &prefix
			list, err := q.GetQuestionnaires(newTestEchoContext(), tc.user, tc.query)
			require.NoError(t, err)
			var ids []int
			for _, item := range list.Questionnaires {
				ids = append(ids, item.QuestionnaireId)
			}
			assert.ElementsMatch(t, tc.want, ids)
			assert.Equal(t, len(tc.want), list.TotalRecords)
			if len(tc.want) > 0 {
				assert.Equal(t, 1, list.PageMax)
			}
		})
	}

	t.Run("my response summary", func(t *testing.T) {
		postSampleResponse(t, a, userOne, false)
		postSampleResponse(t, b, userOne, true)
		list, err := q.GetQuestionnaires(newTestEchoContext(), userOne, params{Search: &prefix, Sort: new(openapi.SortInQuery("title"))})
		require.NoError(t, err)
		require.Len(t, list.Questionnaires, 2)
		submitted, pending := list.Questionnaires[0], list.Questionnaires[1]
		require.Equal(t, a, submitted.QuestionnaireId)
		require.Equal(t, b, pending.QuestionnaireId)
		assert.True(t, submitted.HasMyResponse)
		assert.NotNil(t, submitted.RespondedDateTimeByMe)
		assert.False(t, submitted.HasMyDraft)
		assert.False(t, pending.HasMyResponse)
		assert.Nil(t, pending.RespondedDateTimeByMe)
		assert.True(t, pending.HasMyDraft)
	})

	for _, order := range []openapi.SortInQuery{"title", "-title", "created_at", "-created_at", "modified_at", "-modified_at"} {
		t.Run("sort "+string(order), func(t *testing.T) {
			list, err := q.GetQuestionnaires(newTestEchoContext(), userOne, params{Search: &prefix, Sort: &order})
			require.NoError(t, err)
			require.Len(t, list.Questionnaires, 2)
			first, second := list.Questionnaires[0], list.Questionnaires[1]
			assert.ElementsMatch(t, []int{a, b}, []int{first.QuestionnaireId, second.QuestionnaireId})
			if order[0] == '-' {
				first, second = second, first
			}
			switch order {
			case "title", "-title":
				assert.Less(t, first.Title, second.Title)
			case "created_at", "-created_at":
				assert.LessOrEqual(t, first.CreatedAt, second.CreatedAt)
			case "modified_at", "-modified_at":
				assert.LessOrEqual(t, first.ModifiedAt, second.ModifiedAt)
			}
		})
	}

	for _, tc := range []struct {
		name string
		page *int
	}{
		{"count only", nil}, {"count ignores page", new(100000000)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			list, err := q.GetQuestionnaires(newTestEchoContext(), userOne, params{Search: &prefix, CountOnly: new(true), Page: tc.page})
			require.NoError(t, err)
			assert.Empty(t, list.Questionnaires)
			assert.Equal(t, 2, list.TotalRecords)
			assert.Equal(t, 1, list.PageMax)
		})
	}
	t.Run("invalid sort", func(t *testing.T) {
		_, err := q.GetQuestionnaires(newTestEchoContext(), userOne, params{Sort: new(openapi.SortInQuery("invalid"))})
		require.ErrorIs(t, err, model.ErrInvalidSortParam)
	})
	t.Run("page out of range", func(t *testing.T) {
		_, err := q.GetQuestionnaires(newTestEchoContext(), userOne, params{Search: &prefix, Page: new(2)})
		require.ErrorIs(t, err, model.ErrTooLargePageNum)
	})
}

func TestGetQuestionnaireResponses(t *testing.T) {
	t.Parallel()
	id := postListQuestionnaire(t, newSampleQuestionnaire())
	first := postSampleResponse(t, id, userOne, false)
	second := postSampleResponse(t, id, userOne, false)
	adminDraft := postSampleResponse(t, id, userOne, true)
	other := postSampleResponse(t, id, userTwo, false)
	otherDraft := postSampleResponse(t, id, userTwo, true)
	submitted := []int{first, second, other}
	owners := map[int]string{first: userOne, second: userOne, adminDraft: userOne, other: userTwo, otherDraft: userTwo}

	type params = openapi.GetQuestionnaireResponsesParams
	check := func(t *testing.T, user string, query params, want []int) openapi.Responses {
		t.Helper()
		rows, err := q.GetQuestionnaireResponses(newTestEchoContext(), id, query, user)
		require.NoError(t, err)
		var ids []int
		for _, row := range rows {
			ids = append(ids, row.ResponseId)
			require.NotNil(t, row.Respondent)
			assert.Equal(t, owners[row.ResponseId], *row.Respondent)
		}
		require.ElementsMatch(t, want, ids)
		return rows
	}
	for _, tc := range []struct {
		name, user string
		query      params
		want       []int
	}{
		{"admin sees submissions", userOne, params{}, submitted},
		{"non-admin sees submissions", userTwo, params{}, submitted},
		{"my submissions and draft", userOne, params{OnlyMyResponse: new(true)}, []int{first, second, adminDraft}},
		{"no responses", userThree, params{OnlyMyResponse: new(true)}, nil},
		{"admin sees only own draft", userOne, params{OnlyMyResponse: new(false), IsDraft: new(true)}, []int{adminDraft}},
		{"non-admin sees only own draft", userTwo, params{OnlyMyResponse: new(false), IsDraft: new(true)}, []int{otherDraft}},
		{"my drafts", userTwo, params{OnlyMyResponse: new(true), IsDraft: new(true)}, []int{otherDraft}},
	} {
		t.Run(tc.name, func(t *testing.T) { check(t, tc.user, tc.query, tc.want) })
	}
	for _, order := range []openapi.ResponseSortInQuery{"submitted_at", "-submitted_at", "modified_at", "-modified_at", "traqid", "-traqid"} {
		t.Run("sort "+string(order), func(t *testing.T) {
			rows := check(t, userOne, params{Sort: &order}, submitted)
			for i := 1; i < len(rows); i++ {
				a, b := rows[i-1], rows[i]
				if order[0] == '-' {
					a, b = b, a
				}
				switch order {
				case "submitted_at", "-submitted_at":
					assert.LessOrEqual(t, a.SubmittedAt, b.SubmittedAt)
				case "modified_at", "-modified_at":
					assert.LessOrEqual(t, a.ModifiedAt, b.ModifiedAt)
				case "traqid", "-traqid":
					assert.LessOrEqual(t, *a.Respondent, *b.Respondent)
				}
			}
		})
	}
	t.Run("invalid sort", func(t *testing.T) {
		_, err := q.GetQuestionnaireResponses(newTestEchoContext(), id, params{Sort: new(openapi.ResponseSortInQuery("invalid"))}, userOne)
		requireHTTPStatus(t, err, http.StatusInternalServerError)
	})
	t.Run("anonymous", func(t *testing.T) {
		body := newSampleQuestionnaire()
		body.IsAnonymous = true
		anon := postListQuestionnaire(t, body)
		want := []int{postSampleResponse(t, anon, userOne, false), postSampleResponse(t, anon, userTwo, false)}
		rows, err := q.GetQuestionnaireResponses(newTestEchoContext(), anon, params{}, userOne)
		require.NoError(t, err)
		var ids []int
		for _, row := range rows {
			ids = append(ids, row.ResponseId)
			assert.Nil(t, row.Respondent)
		}
		assert.ElementsMatch(t, want, ids)
	})
}
