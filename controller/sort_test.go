package controller

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/traPtitech/anke-to/openapi"
	"github.com/traPtitech/anke-to/usecase"
)

// OpenAPI に並べ替え条件を足したときに、内部の型への変換漏れを検出する。
func TestSortMappingsCoverOpenAPI(t *testing.T) {
	t.Parallel()
	spec, err := openapi.GetSpec()
	require.NoError(t, err)

	questionnaireKeys := spec.Components.Parameters["sortInQuery"].Value.Schema.Value.Enum
	require.Len(t, questionnaireSortFromAPI, len(questionnaireKeys))
	for _, key := range questionnaireKeys {
		sort := openapi.SortInQuery(key.(string))
		search, err := questionnaireSearchFromAPI("alice", openapi.GetQuestionnairesParams{Sort: &sort})
		require.NoError(t, err, key)
		assert.NotEqual(t, usecase.QuestionnaireSortDefault, search.Sort, key)
	}

	responseKeys := spec.Components.Parameters["responseSortInQuery"].Value.Schema.Value.Enum
	require.Len(t, responseSortFromAPI, len(responseKeys))
	for _, key := range responseKeys {
		sort := openapi.ResponseSortInQuery(key.(string))
		filter, err := responseFilterFromAPI(openapi.GetQuestionnaireResponsesParams{Sort: &sort})
		require.NoError(t, err, key)
		assert.NotEqual(t, usecase.ResponseSortDefault, filter.Sort, key)
	}
}

func TestEmptySortUsesDefaultOrder(t *testing.T) {
	t.Parallel()
	for _, key := range []*openapi.SortInQuery{nil, new(openapi.SortInQuery)} {
		search, err := questionnaireSearchFromAPI("alice", openapi.GetQuestionnairesParams{Sort: key})
		require.NoError(t, err)
		assert.Equal(t, usecase.QuestionnaireSortDefault, search.Sort)
	}
	for _, key := range []*openapi.ResponseSortInQuery{nil, new(openapi.ResponseSortInQuery)} {
		filter, err := responseFilterFromAPI(openapi.GetQuestionnaireResponsesParams{Sort: key})
		require.NoError(t, err)
		assert.Equal(t, usecase.ResponseSortDefault, filter.Sort)
		assert.Zero(t, filter.SortByAnswer)
	}
}
