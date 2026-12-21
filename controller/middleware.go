package controller

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	"github.com/traPtitech/anke-to/domain"
	"github.com/traPtitech/anke-to/model"
)

// Middleware Middlewareの構造体
type Middleware struct {
	model.IAdministrator
	model.IRespondent
	model.IQuestion
	model.IQuestionnaire
}

// NewMiddleware Middlewareのコンストラクタ
func NewMiddleware(
	administrator model.IAdministrator,
	respondent model.IRespondent,
	question model.IQuestion,
	questionnaire model.IQuestionnaire,
) *Middleware {
	return &Middleware{
		IAdministrator: administrator,
		IRespondent:    respondent,
		IQuestion:      question,
		IQuestionnaire: questionnaire,
	}
}

const (
	validatorKey       = "validator"
	userIDKey          = "userID"
	questionnaireIDKey = "questionnaireID"
	responseIDKey      = "responseID"
	questionIDKey      = "questionID"
)

/*
	消せないアンケートの発生を防ぐための管理者

暫定的にハードコーディングで対応
*/
var adminUserIDs = []string{"ryoha", "xxarupakaxx", "kaitoyama", "cp20", "itzmeowww"}

// SetUserIDMiddleware X-Forwarded-UserからユーザーIDを取得しセットする
func (m *Middleware) SetUserIDMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		userID := strings.TrimSpace(c.Request().Header.Get("X-Forwarded-User"))
		c.Set(userIDKey, userID)

		return next(c)
	}
}

// TraPMemberAuthenticate traP部員かの認証
func (m *Middleware) TraPMemberAuthenticate(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		userID, err := m.GetUserID(c)
		if err != nil {
			c.Logger().ErrorContext(c.Request().Context(), "failed to get userID", "error", err)
			return echo.NewHTTPError(http.StatusInternalServerError, "failed to get userID").Wrap(err)
		}

		// トークンを持たないユーザはアクセスできない
		if userID == "" || userID == "-" {
			c.Logger().InfoContext(c.Request().Context(), "not logged in")
			return echo.NewHTTPError(http.StatusUnauthorized, "You are not logged in")
		}

		return next(c)
	}
}

// TrapRateLimitMiddlewareFunc traP IDベースのリクエスト制限
func (m *Middleware) TrapRateLimitMiddlewareFunc() echo.MiddlewareFunc {
	config := middleware.RateLimiterConfig{
		Store: middleware.NewRateLimiterMemoryStore(60),
		// ユーザー情報を取り出せないのはサーバー側の不備なので、既定の403に変換しない。
		ErrorHandler: func(_ *echo.Context, err error) error { return err },
		IdentifierExtractor: func(c *echo.Context) (string, error) {
			userID, err := m.GetUserID(c)
			if err != nil {
				c.Logger().ErrorContext(c.Request().Context(), "failed to get userID", "error", err)
				return "", echo.NewHTTPError(http.StatusInternalServerError, "failed to get userID").Wrap(err)
			}

			return userID, nil
		},
	}

	return middleware.RateLimiterWithConfig(config)
}

// QuestionnaireReadAuthenticate アンケートの閲覧権限があるかの認証
func (m *Middleware) QuestionnaireReadAuthenticate(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {

		userID, err := m.GetUserID(c)
		if err != nil {
			c.Logger().ErrorContext(c.Request().Context(), "failed to get userID", "error", err)
			return echo.NewHTTPError(http.StatusInternalServerError, "failed to get userID").Wrap(err)
		}

		strQuestionnaireID := c.Param("questionnaireID")
		questionnaireID, err := strconv.Atoi(strQuestionnaireID)
		if err != nil {
			c.Logger().InfoContext(c.Request().Context(), "failed to convert questionnaireID to int", "error", err)
			return echo.NewHTTPError(http.StatusBadRequest, fmt.Sprintf("invalid questionnaireID:%s(error: %v)", strQuestionnaireID, err))
		}

		// 管理者ならOK
		for _, adminID := range adminUserIDs {
			if userID == adminID {
				c.Set(questionnaireIDKey, questionnaireID)

				return next(c)
			}
		}
		isAdmin, err := m.IAdministrator.CheckQuestionnaireAdmin(c.Request().Context(), userID, questionnaireID)
		if err != nil {
			c.Logger().ErrorContext(c.Request().Context(), "failed to check questionnaire admin", "error", err)
			return echo.NewHTTPError(http.StatusInternalServerError, "failed to check if you are administrator").Wrap(err)
		}
		if isAdmin {
			c.Set(questionnaireIDKey, questionnaireID)
			return next(c)
		}

		// 公開されたらOK
		// 公開状態だけ分かればよいので、対象者・回答者一覧まで取る GetQuestionnaireInfo は使わない
		isPublished, err := m.IQuestionnaire.GetQuestionnaireIsPublished(c.Request().Context(), questionnaireID)
		if errors.Is(err, model.ErrRecordNotFound) {
			c.Logger().InfoContext(c.Request().Context(), "questionnaire not found", "error", err)
			return echo.NewHTTPError(http.StatusNotFound, fmt.Sprintf("questionnaire not found:%d", questionnaireID))
		}
		if err != nil {
			c.Logger().ErrorContext(c.Request().Context(), "failed to get questionnaire read privilege info", "error", err)
			return echo.NewHTTPError(http.StatusInternalServerError, "failed to get questionnaire read privilege info").Wrap(err)
		}
		decision := domain.AuthorizeQuestionnaireRead(
			domain.QuestionnaireAccess{IsPublished: isPublished},
			domain.ActorRole{UserID: userID, IsAdmin: isAdmin},
		)
		if decision != domain.DecisionAllowed {
			return c.String(DecisionStatus(decision), "The questionnaire is not published.")
		}

		c.Set(questionnaireIDKey, questionnaireID)

		return next(c)
	}
}

// QuestionnaireAdministratorAuthenticate アンケートの管理者かどうかの認証
func (m *Middleware) QuestionnaireAdministratorAuthenticate(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {

		userID, err := m.GetUserID(c)
		if err != nil {
			c.Logger().ErrorContext(c.Request().Context(), "failed to get userID", "error", err)
			return echo.NewHTTPError(http.StatusInternalServerError, "failed to get userID").Wrap(err)
		}

		strQuestionnaireID := c.Param("questionnaireID")
		questionnaireID, err := strconv.Atoi(strQuestionnaireID)
		if err != nil {
			c.Logger().InfoContext(c.Request().Context(), "failed to convert questionnaireID to int", "error", err)
			return echo.NewHTTPError(http.StatusBadRequest, fmt.Sprintf("invalid questionnaireID:%s(error: %v)", strQuestionnaireID, err))
		}

		for _, adminID := range adminUserIDs {
			if userID == adminID {
				c.Set(questionnaireIDKey, questionnaireID)

				return next(c)
			}
		}
		isAdmin, err := m.IAdministrator.CheckQuestionnaireAdmin(c.Request().Context(), userID, questionnaireID)
		if err != nil {
			c.Logger().ErrorContext(c.Request().Context(), "failed to check questionnaire admin", "error", err)
			return echo.NewHTTPError(http.StatusInternalServerError, "failed to check if you are administrator").Wrap(err)
		}
		if !isAdmin {
			return c.String(http.StatusForbidden, "You are not a administrator of this questionnaire.")
		}

		c.Set(questionnaireIDKey, questionnaireID)

		return next(c)
	}
}

// ResponseReadAuthenticate 回答閲覧権限があるかの認証
func (m *Middleware) ResponseReadAuthenticate(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {

		userID, err := m.GetUserID(c)
		if err != nil {
			c.Logger().ErrorContext(c.Request().Context(), "failed to get userID", "error", err)
			return echo.NewHTTPError(http.StatusInternalServerError, "failed to get userID").Wrap(err)
		}

		strResponseID := c.Param("responseID")
		responseID, err := strconv.Atoi(strResponseID)
		if err != nil {
			c.Logger().InfoContext(c.Request().Context(), "failed to convert responseID to int", "error", err)
			return echo.NewHTTPError(http.StatusBadRequest, fmt.Sprintf("invalid responseID:%s(error: %v)", strResponseID, err))
		}

		// 回答者ならOK
		respondent, err := m.IRespondent.GetRespondent(c.Request().Context(), responseID)
		if errors.Is(err, model.ErrRecordNotFound) {
			c.Logger().InfoContext(c.Request().Context(), "response not found", "error", err)
			return echo.NewHTTPError(http.StatusNotFound, fmt.Sprintf("response not found:%d", responseID))
		}
		if err != nil {
			c.Logger().ErrorContext(c.Request().Context(), "failed to check if you are a respondent", "error", err)
			return echo.NewHTTPError(http.StatusInternalServerError, "failed to check if you are a respondent").Wrap(err)
		}
		if respondent == nil {
			c.Logger().ErrorContext(c.Request().Context(), "respondent is nil")
			return echo.NewHTTPError(http.StatusInternalServerError, "")
		}
		if respondent.UserTraqid == userID {
			privilegeInfo, err := m.IQuestionnaire.GetResponseReadPrivilegeInfoByQuestionnaireID(c.Request().Context(), userID, respondent.QuestionnaireID)
			if errors.Is(err, model.ErrRecordNotFound) {
				c.Logger().InfoContext(c.Request().Context(), "questionnaire not found for response", "error", err)
				return echo.NewHTTPError(http.StatusNotFound, fmt.Sprintf("response not found:%d", responseID))
			}
			if err != nil {
				c.Logger().ErrorContext(c.Request().Context(), "failed to get parent questionnaire privilege info", "error", err)
				return echo.NewHTTPError(http.StatusInternalServerError, "failed to get parent questionnaire privilege info").Wrap(err)
			}
			viewableBy, err := domain.ParseDBResSharedTo(privilegeInfo.ResSharedTo)
			if err != nil {
				c.Logger().ErrorContext(c.Request().Context(), "failed to check response read privilege", "error", err)
				return echo.NewHTTPError(http.StatusInternalServerError, "failed to check response read privilege").Wrap(err)
			}
			decision, err := domain.AuthorizeResponseRead(
				domain.QuestionnaireAccess{
					IsPublished:        privilegeInfo.IsPublished,
					ResponseViewableBy: viewableBy,
				},
				domain.ResponseAccess{
					IsSubmitted: respondent.SubmittedAt.Valid,
					IsOwner:     true,
				},
				domain.ActorRole{
					UserID:               userID,
					IsAdmin:              privilegeInfo.IsAdministrator,
					HasSubmittedResponse: privilegeInfo.IsRespondent,
				},
			)
			if err != nil {
				c.Logger().ErrorContext(c.Request().Context(), "failed to check response read privilege", "error", err)
				return echo.NewHTTPError(http.StatusInternalServerError, "failed to check response read privilege").Wrap(err)
			}
			if decision != domain.DecisionAllowed {
				return c.String(DecisionStatus(decision), "You do not have permission to view this response.")
			}
			return next(c)
		}

		// 回答者以外は一時保存の回答は閲覧できない
		if !respondent.SubmittedAt.Valid {
			c.Logger().InfoContext(c.Request().Context(), "not submitted")

			// Note: 一時保存の回答の存在もわかってはいけないので、Respondentが見つからない時と全く同じエラーを返す
			return echo.NewHTTPError(http.StatusNotFound, fmt.Sprintf("response not found:%d", responseID))
		}

		// アンケートごとの回答閲覧権限チェック
		responseReadPrivilegeInfo, err := m.IQuestionnaire.GetResponseReadPrivilegeInfoByResponseID(c.Request().Context(), userID, responseID)
		if errors.Is(err, model.ErrRecordNotFound) {
			c.Logger().InfoContext(c.Request().Context(), "response not found", "error", err)
			return echo.NewHTTPError(http.StatusNotFound, fmt.Sprintf("response not found:%d", responseID))
		} else if err != nil {
			c.Logger().ErrorContext(c.Request().Context(), "failed to get response read privilege info", "error", err)
			return echo.NewHTTPError(http.StatusInternalServerError, "failed to get response read privilege info").Wrap(err)
		}

		haveReadPrivilege, err := checkResponseReadPrivilege(responseReadPrivilegeInfo)
		if err != nil {
			c.Logger().ErrorContext(c.Request().Context(), "failed to check response read privilege", "error", err)
			return echo.NewHTTPError(http.StatusInternalServerError, "failed to check response read privilege").Wrap(err)
		}
		if !haveReadPrivilege {
			return c.String(http.StatusForbidden, "You do not have permission to view this response.")
		}

		return next(c)
	}
}

// RespondentAuthenticate 回答者かどうかの認証
func (m *Middleware) RespondentAuthenticate(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {

		userID, err := m.GetUserID(c)
		if err != nil {
			c.Logger().ErrorContext(c.Request().Context(), "failed to get userID", "error", err)
			return echo.NewHTTPError(http.StatusInternalServerError, "failed to get userID").Wrap(err)
		}

		strResponseID := c.Param("responseID")
		responseID, err := strconv.Atoi(strResponseID)
		if err != nil {
			c.Logger().InfoContext(c.Request().Context(), "failed to convert responseID to int", "error", err)
			return echo.NewHTTPError(http.StatusBadRequest, fmt.Sprintf("invalid responseID:%s(error: %v)", strResponseID, err))
		}

		respondent, err := m.IRespondent.GetRespondent(c.Request().Context(), responseID)
		if errors.Is(err, model.ErrRecordNotFound) {
			c.Logger().InfoContext(c.Request().Context(), "response not found", "error", err)
			return echo.NewHTTPError(http.StatusNotFound, fmt.Sprintf("response not found:%d", responseID))
		}
		if err != nil {
			c.Logger().ErrorContext(c.Request().Context(), "failed to check if you are a respondent", "error", err)
			return echo.NewHTTPError(http.StatusInternalServerError, "failed to check if you are a respondent").Wrap(err)
		}
		if respondent == nil {
			c.Logger().ErrorContext(c.Request().Context(), "respondent is nil")
			return echo.NewHTTPError(http.StatusInternalServerError, "")
		}
		privilegeInfo, err := m.IQuestionnaire.GetResponseReadPrivilegeInfoByQuestionnaireID(c.Request().Context(), userID, respondent.QuestionnaireID)
		if errors.Is(err, model.ErrRecordNotFound) {
			c.Logger().InfoContext(c.Request().Context(), "questionnaire not found for response", "error", err)
			return echo.NewHTTPError(http.StatusNotFound, fmt.Sprintf("response not found:%d", responseID))
		}
		if err != nil {
			c.Logger().ErrorContext(c.Request().Context(), "failed to get parent questionnaire privilege info", "error", err)
			return echo.NewHTTPError(http.StatusInternalServerError, "failed to get parent questionnaire privilege info").Wrap(err)
		}
		decision := domain.AuthorizeResponseMutation(
			domain.QuestionnaireAccess{IsPublished: privilegeInfo.IsPublished},
			domain.ResponseAccess{IsOwner: respondent.UserTraqid == userID},
			domain.ActorRole{UserID: userID, IsAdmin: privilegeInfo.IsAdministrator},
		)
		switch DecisionStatus(decision) {
		case http.StatusForbidden:
			if respondent.UserTraqid != userID {
				return c.String(http.StatusForbidden, "You are not a respondent of this response.")
			}
			return c.String(http.StatusForbidden, "You do not have permission to access this response.")
		case http.StatusMethodNotAllowed:
			return echo.NewHTTPError(http.StatusMethodNotAllowed, "The questionnaire is not published.")
		}

		c.Set(responseIDKey, responseID)

		return next(c)
	}
}

// ResultAuthenticate アンケートの回答を確認できるかの認証
func (m Middleware) ResultAuthenticate(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		userID, err := m.GetUserID(c)
		if err != nil {
			c.Logger().ErrorContext(c.Request().Context(), "failed to get userID", "error", err)
			return echo.NewHTTPError(http.StatusInternalServerError, "failed to get userID").Wrap(err)
		}

		strQuestionnaireID := c.Param("questionnaireID")
		questionnaireID, err := strconv.Atoi(strQuestionnaireID)
		if err != nil {
			c.Logger().InfoContext(c.Request().Context(), "failed to convert questionnaireID to int", "error", err)
			return echo.NewHTTPError(http.StatusBadRequest, fmt.Sprintf("invalid questionnaireID:%s(error: %v)", strQuestionnaireID, err))
		}

		responseReadPrivilegeInfo, err := m.GetResponseReadPrivilegeInfoByQuestionnaireID(c.Request().Context(), userID, questionnaireID)
		if errors.Is(err, model.ErrRecordNotFound) {
			c.Logger().InfoContext(c.Request().Context(), "questionnaire not found", "error", err)
			return echo.NewHTTPError(http.StatusNotFound, fmt.Sprintf("questionnaire not found: %d", questionnaireID))
		} else if err != nil {
			c.Logger().ErrorContext(c.Request().Context(), "failed to get responseReadPrivilegeInfo", "error", err)
			return echo.NewHTTPError(http.StatusInternalServerError, "failed to get response read privilege info").Wrap(err)
		}

		haveReadPrivilege, err := checkResponseReadPrivilege(responseReadPrivilegeInfo)
		if err != nil {
			c.Logger().ErrorContext(c.Request().Context(), "failed to check response read privilege", "error", err)
			return echo.NewHTTPError(http.StatusInternalServerError, "failed to check response read privilege").Wrap(err)
		}
		if !haveReadPrivilege {
			return c.String(http.StatusForbidden, "You do not have permission to view this response.")
		}

		return next(c)
	}
}

// ResultOrMyResponseAuthenticate 全体結果か自分の回答一覧かに応じて認証を切り替える
func (m Middleware) ResultOrMyResponseAuthenticate(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		onlyMyResponse, err := strconv.ParseBool(c.QueryParam("onlyMyResponse"))
		isDraft, draftErr := strconv.ParseBool(c.QueryParam("isDraft"))
		if (err == nil && onlyMyResponse) || (draftErr == nil && isDraft) {
			return m.QuestionnaireReadAuthenticate(next)(c)
		}

		return m.ResultAuthenticate(next)(c)
	}
}

// GetUserID ユーザーIDを取得する
func (m *Middleware) GetUserID(c *echo.Context) (string, error) {
	rowUserID := c.Get(userIDKey)
	userID, ok := rowUserID.(string)
	if !ok {
		return "", errors.New("invalid context userID")
	}

	return userID, nil
}

func checkResponseReadPrivilege(responseReadPrivilegeInfo *model.ResponseReadPrivilegeInfo) (bool, error) {
	viewableBy, err := domain.ParseDBResSharedTo(responseReadPrivilegeInfo.ResSharedTo)
	if err != nil {
		return false, err
	}
	decision, err := domain.AuthorizeResultRead(
		domain.QuestionnaireAccess{
			IsPublished:        responseReadPrivilegeInfo.IsPublished,
			ResponseViewableBy: viewableBy,
		},
		domain.ActorRole{
			IsAdmin:              responseReadPrivilegeInfo.IsAdministrator,
			HasSubmittedResponse: responseReadPrivilegeInfo.IsRespondent,
		},
	)
	if err != nil {
		return false, err
	}
	return decision == domain.DecisionAllowed, nil
}
