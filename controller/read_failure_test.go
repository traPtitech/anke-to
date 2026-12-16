package controller

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/traPtitech/anke-to/domain"
	"github.com/traPtitech/anke-to/model"
	"github.com/traPtitech/anke-to/usecase"
)

// 設問の設定を読めないときは、作成直後の読み出しも詳細の取得も 500 にする
func TestQuestionnaireReadFailsWhenSettingsCannotBeLoaded(t *testing.T) {
	t.Parallel()
	faulty, _ := newFaultyControllers(failOn("GetOptions"), &recordingWebhook{})

	params := newSampleQuestionnaire()
	params.Title = "settings unreadable"
	_, err := faulty.PostQuestionnaire(newTestEchoContext(), params)
	requireHTTPStatus(t, err, http.StatusInternalServerError)

	detail := createQuestionnaireFor(t, "freadfail", "freadfailtarget", true)
	_, err = faulty.GetQuestionnaire(newTestEchoContext(), detail.QuestionnaireId)
	requireHTTPStatus(t, err, http.StatusInternalServerError)
}

func TestGetResponseFailsWhenAnonymityCannotBeRead(t *testing.T) {
	t.Parallel()
	detail := createQuestionnaireFor(t, "fanonfail", "fanonfailtarget", true)
	created, err := q.PostQuestionnaireResponse(newTestEchoContext(), detail.QuestionnaireId, sampleAnswersFor(t, detail.QuestionnaireId, true), "fanonfailtarget")
	require.NoError(t, err)

	faulty, _ := newFaultyControllers(failOn("GetResponseIsAnonymousByQuestionnaireID"), &recordingWebhook{})
	_, err = faulty.GetResponse(newTestEchoContext(), created.ResponseId)
	requireHTTPStatus(t, err, http.StatusInternalServerError)
}

func TestAnswerCheckerReportsMissingScaleAsInconsistentStorage(t *testing.T) {
	t.Parallel()
	scale := storedQuestion{Questions: model.Questions{ID: 3, Type: string(domain.QuestionScale)}}
	check := NewQuestionStore(IQuestion, IOption, IScaleLabel, IValidation).answerChecker([]storedQuestion{scale})

	err := check(usecase.AnswerableQuestion{ID: 3, Type: domain.QuestionScale}, "1")
	assert.ErrorIs(t, err, usecase.ErrInconsistentStorage)
	assert.NoError(t, check(usecase.AnswerableQuestion{ID: 3, Type: domain.QuestionSingleChoice}, "a"))
}
