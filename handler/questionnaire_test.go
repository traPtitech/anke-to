package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/guregu/null/v6"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/traPtitech/anke-to/controller"
	"github.com/traPtitech/anke-to/model"
	"github.com/traPtitech/anke-to/model/mock_model"
	"github.com/traPtitech/anke-to/openapi"
	"github.com/traPtitech/anke-to/usecase"
	"go.uber.org/mock/gomock"
)

func TestGetQuestionnaireResponsesStreaming(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name        string
		isAnonymous bool
		details     []model.RespondentDetail
	}{
		{
			name:    "zero responses returns valid empty json array",
			details: []model.RespondentDetail{},
		},
		{
			name:        "single non-anonymous response",
			isAnonymous: false,
			details: []model.RespondentDetail{
				{
					ResponseID:      10,
					TraqID:          "alice",
					QuestionnaireID: 1,
					SubmittedAt:     null.NewTime(now, true),
					ModifiedAt:      now,
					Responses: []model.ResponseBody{
						{
							QuestionID:   100,
							QuestionType: "Text",
							Body:         null.NewString("hello", true),
						},
					},
				},
			},
		},
		{
			name:        "multiple anonymous responses hide respondent",
			isAnonymous: true,
			details: []model.RespondentDetail{
				{
					ResponseID:      11,
					TraqID:          "alice",
					QuestionnaireID: 1,
					SubmittedAt:     null.NewTime(now, true),
					ModifiedAt:      now,
					Responses: []model.ResponseBody{
						{
							QuestionID:   100,
							QuestionType: "Number",
							Body:         null.NewString("42", true),
						},
					},
				},
				{
					ResponseID:      12,
					TraqID:          "bob",
					QuestionnaireID: 1,
					SubmittedAt:     null.NewTime(now, true),
					ModifiedAt:      now,
					Responses: []model.ResponseBody{
						{
							QuestionID:     101,
							QuestionType:   "Checkbox",
							OptionResponse: []string{"opt1", "opt2"},
						},
					},
				},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockQuestionnaire := mock_model.NewMockIQuestionnaire(ctrl)
			mockRespondent := mock_model.NewMockIRespondent(ctrl)

			type expectedItem struct {
				responseID int
				traqID     string
			}
			expected := make([]expectedItem, len(tc.details))
			detailsCopy := make([]model.RespondentDetail, len(tc.details))
			for i, d := range tc.details {
				expected[i] = expectedItem{responseID: d.ResponseID, traqID: d.TraqID}
				detailsCopy[i] = d
			}

			mockRespondent.EXPECT().
				StreamRespondentDetails(gomock.Any(), 1, "alice", usecase.ResponseFilter{IsDraft: new(false)}, gomock.Any()).
				DoAndReturn(func(_ context.Context, _ int, _ string, _ usecase.ResponseFilter, yield func(model.RespondentDetail, bool) error) error {
					for _, d := range detailsCopy {
						if err := yield(d, tc.isAnonymous); err != nil {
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

			e := echo.New()
			req := httptest.NewRequest(http.MethodGet, "/api/questionnaires/1/responses", nil)
			req.Header.Set("X-Forwarded-User", "alice")
			rec := httptest.NewRecorder()
			c := e.NewContext(req, rec)

			err := mw.SetUserIDMiddleware(func(c *echo.Context) error {
				return h.GetQuestionnaireResponses(c, 1, openapi.GetQuestionnaireResponsesParams{})
			})(c)
			require.NoError(t, err)
			assert.Equal(t, http.StatusOK, rec.Code)

			var parsed openapi.Responses
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &parsed))
			require.Len(t, parsed, len(expected))
			for i, item := range parsed {
				assert.Equal(t, expected[i].responseID, item.ResponseId)
				if tc.isAnonymous {
					assert.Nil(t, item.Respondent)
				} else if assert.NotNil(t, item.Respondent) {
					assert.Equal(t, expected[i].traqID, *item.Respondent)
				}
			}
		})
	}

	t.Run("pre-header failure returns 500 rather than empty 200", func(t *testing.T) {
		t.Parallel()

		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockQuestionnaire := mock_model.NewMockIQuestionnaire(ctrl)
		mockRespondent := mock_model.NewMockIRespondent(ctrl)
		mockRespondent.EXPECT().
			StreamRespondentDetails(gomock.Any(), 1, "alice", usecase.ResponseFilter{IsDraft: new(false)}, gomock.Any()).
			Return(errors.New("db connection failed"))

		mw := controller.NewMiddleware(nil, mockRespondent, nil, mockQuestionnaire)
		h := Handler{
			Response:   controller.NewResponse(mockQuestionnaire, mockRespondent, nil, nil, nil, nil),
			Middleware: mw,
		}

		e := echo.New()
		req := httptest.NewRequest(http.MethodGet, "/api/questionnaires/1/responses", nil)
		req.Header.Set("X-Forwarded-User", "alice")
		rec := httptest.NewRecorder()
		c := e.NewContext(req, rec)

		err := mw.SetUserIDMiddleware(func(c *echo.Context) error {
			return h.GetQuestionnaireResponses(c, 1, openapi.GetQuestionnaireResponsesParams{})
		})(c)
		var httpErr *echo.HTTPError
		require.ErrorAs(t, err, &httpErr)
		assert.Equal(t, http.StatusInternalServerError, httpErr.Code)
	})

	t.Run("first-item conversion failure returns 500 before committing headers", func(t *testing.T) {
		t.Parallel()

		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockQuestionnaire := mock_model.NewMockIQuestionnaire(ctrl)
		mockRespondent := mock_model.NewMockIRespondent(ctrl)
		mockRespondent.EXPECT().
			StreamRespondentDetails(gomock.Any(), 1, "alice", usecase.ResponseFilter{IsDraft: new(false)}, gomock.Any()).
			DoAndReturn(func(_ context.Context, _ int, _ string, _ usecase.ResponseFilter, yield func(model.RespondentDetail, bool) error) error {
				return yield(model.RespondentDetail{
					ResponseID:      1,
					QuestionnaireID: 1,
					SubmittedAt:     null.NewTime(now, true),
					ModifiedAt:      now,
					Responses: []model.ResponseBody{
						{QuestionID: 1, QuestionType: "Number", Body: null.NewString("not-a-number", true)},
					},
				}, false)
			})

		mw := controller.NewMiddleware(nil, mockRespondent, nil, mockQuestionnaire)
		h := Handler{
			Response:   controller.NewResponse(mockQuestionnaire, mockRespondent, nil, nil, nil, nil),
			Middleware: mw,
		}

		e := echo.New()
		req := httptest.NewRequest(http.MethodGet, "/api/questionnaires/1/responses", nil)
		req.Header.Set("X-Forwarded-User", "alice")
		rec := httptest.NewRecorder()
		c := e.NewContext(req, rec)

		err := mw.SetUserIDMiddleware(func(c *echo.Context) error {
			return h.GetQuestionnaireResponses(c, 1, openapi.GetQuestionnaireResponsesParams{})
		})(c)
		var httpErr *echo.HTTPError
		require.ErrorAs(t, err, &httpErr)
		assert.Equal(t, http.StatusInternalServerError, httpErr.Code)
	})

	t.Run("mid-stream failure aborts HTTP connection even through Echo Recover middleware", func(t *testing.T) {
		t.Parallel()

		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockQuestionnaire := mock_model.NewMockIQuestionnaire(ctrl)
		mockRespondent := mock_model.NewMockIRespondent(ctrl)
		mockRespondent.EXPECT().
			StreamRespondentDetails(gomock.Any(), 1, "alice", usecase.ResponseFilter{IsDraft: new(false)}, gomock.Any()).
			DoAndReturn(func(_ context.Context, _ int, _ string, _ usecase.ResponseFilter, yield func(model.RespondentDetail, bool) error) error {
				if err := yield(model.RespondentDetail{
					ResponseID:      10,
					TraqID:          "alice",
					QuestionnaireID: 1,
					SubmittedAt:     null.NewTime(now, true),
					ModifiedAt:      now,
					Responses: []model.ResponseBody{
						{QuestionID: 1, QuestionType: "Text", Body: null.NewString("first", true)},
					},
				}, false); err != nil {
					return err
				}
				return errors.New("2nd batch db failure")
			})

		mw := controller.NewMiddleware(nil, mockRespondent, nil, mockQuestionnaire)
		h := Handler{
			Response:   controller.NewResponse(mockQuestionnaire, mockRespondent, nil, nil, nil, nil),
			Middleware: mw,
		}

		e := echo.New()
		e.Use(middleware.Recover())
		e.Use(mw.SetUserIDMiddleware)
		e.GET("/api/questionnaires/:questionnaireID/responses", func(c *echo.Context) error {
			return h.GetQuestionnaireResponses(c, 1, openapi.GetQuestionnaireResponsesParams{})
		})

		srv := httptest.NewServer(e)
		defer srv.Close()

		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, srv.URL+"/api/questionnaires/1/responses", nil)
		require.NoError(t, err)
		req.Header.Set("X-Forwarded-User", "alice")

		resp, err := srv.Client().Do(req)
		if err != nil {
			return
		}
		defer resp.Body.Close()
		_, readErr := io.ReadAll(resp.Body)
		require.Error(t, readErr, "aborted mid-stream response must fail client read instead of returning clean EOF")
	})
}
