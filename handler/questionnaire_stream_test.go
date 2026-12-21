package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/guregu/null/v6"
	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/traPtitech/anke-to/controller"
	"github.com/traPtitech/anke-to/model"
	"github.com/traPtitech/anke-to/model/mock_model"
	"github.com/traPtitech/anke-to/openapi"
	"github.com/traPtitech/anke-to/usecase"
	"go.uber.org/mock/gomock"
)

// disconnectedWriter はヘッダ送信後にクライアントが切断した接続を模す。
type disconnectedWriter struct {
	*httptest.ResponseRecorder
	writes int
}

func (w *disconnectedWriter) Write([]byte) (int, error) {
	w.writes++
	return 0, errors.New("broken pipe")
}

func TestGetQuestionnaireResponsesAbortsWhenClientDisconnects(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name     string
		bodySize int
		count    int
	}{
		// 32KiB のバッファを超える場合は途中の書き込みで、収まる場合は最後の Flush で切断を検知する
		{"detected while streaming a large result", 20 * 1024, 4},
		{"detected on final flush of a small result", 10, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			mockQuestionnaire := mock_model.NewMockIQuestionnaire(ctrl)
			mockRespondent := mock_model.NewMockIRespondent(ctrl)
			yielded := 0
			mockRespondent.EXPECT().
				StreamRespondentDetails(gomock.Any(), 1, "alice", usecase.ResponseFilter{IsDraft: new(false)}, gomock.Any()).
				DoAndReturn(func(_ context.Context, _ int, _ string, _ usecase.ResponseFilter, yield func(model.RespondentDetail, bool) error) error {
					for i := 0; i < tc.count; i++ {
						yielded++
						if err := yield(model.RespondentDetail{
							ResponseID:      i + 1,
							TraqID:          "alice",
							QuestionnaireID: 1,
							SubmittedAt:     null.NewTime(now, true),
							ModifiedAt:      now,
							Responses: []model.ResponseBody{
								{QuestionID: 1, QuestionType: "Text", Body: null.NewString(strings.Repeat("a", tc.bodySize), true)},
							},
						}, false); err != nil {
							return err
						}
					}
					return nil
				})

			mw := controller.NewMiddleware(nil, mockRespondent, nil, mockQuestionnaire)
			h := Handler{
				Response:   controller.NewResponse(mockQuestionnaire, mockRespondent, nil, nil, nil, nil),
				Middleware: mw,
			}
			req := httptest.NewRequest(http.MethodGet, "/api/questionnaires/1/responses", nil)
			req.Header.Set("X-Forwarded-User", "alice")
			w := &disconnectedWriter{ResponseRecorder: httptest.NewRecorder()}
			c := echo.New().NewContext(req, w)

			assert.PanicsWithValue(t, http.ErrAbortHandler, func() {
				_ = mw.SetUserIDMiddleware(func(c *echo.Context) error {
					return h.GetQuestionnaireResponses(c, 1, openapi.GetQuestionnaireResponsesParams{})
				})(c)
			})
			assert.Equal(t, http.StatusOK, w.Code, "status line was already committed")
			assert.Equal(t, 1, w.writes, "no further writes after the first failure")
			if tc.count > 1 {
				assert.Less(t, yielded, tc.count, "stops pulling rows from storage once the client is gone")
			}
		})
	}
}
