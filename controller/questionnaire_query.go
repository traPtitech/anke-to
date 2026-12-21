package controller

import (
	"context"
	"errors"
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/traPtitech/anke-to/model"
	"github.com/traPtitech/anke-to/openapi"
	"github.com/traPtitech/anke-to/usecase"
)

// QuestionnaireQuery アンケートの一覧と詳細を読む
type QuestionnaireQuery struct {
	questionnaires model.IQuestionnaire
	respondents    model.IRespondent
	questions      *QuestionStore
}

func NewQuestionnaireQuery(questionnaire model.IQuestionnaire, respondent model.IRespondent, questions *QuestionStore) *QuestionnaireQuery {
	return &QuestionnaireQuery{questionnaires: questionnaire, respondents: respondent, questions: questions}
}

var questionnaireSortFromAPI = map[openapi.SortInQuery]usecase.QuestionnaireSort{
	openapi.SortTypeCreatedAtASC:   usecase.QuestionnaireCreatedAtAsc,
	openapi.SortTypeCreatedAtDESC:  usecase.QuestionnaireCreatedAtDesc,
	openapi.SortTypeModifiedAtASC:  usecase.QuestionnaireModifiedAtAsc,
	openapi.SortTypeModifiedAtDESC: usecase.QuestionnaireModifiedAtDesc,
	openapi.SortTypeTitleASC:       usecase.QuestionnaireTitleAsc,
	openapi.SortTypeTitleDESC:      usecase.QuestionnaireTitleDesc,
}

func questionnaireSearchFromAPI(userID string, params openapi.GetQuestionnairesParams) (usecase.QuestionnaireSearch, error) {
	s := usecase.QuestionnaireSearch{
		UserID:        userID,
		HasMyResponse: params.HasMyResponse,
		HasMyDraft:    params.HasMyDraft,
		IsDraft:       params.IsDraft,
	}
	if params.Sort != nil && *params.Sort != "" {
		order, ok := questionnaireSortFromAPI[*params.Sort]
		if !ok {
			return usecase.QuestionnaireSearch{}, echo.NewHTTPError(http.StatusBadRequest, "invalid sort type")
		}
		s.Sort = order
	}
	if params.Search != nil {
		s.Search = string(*params.Search)
	}
	if params.Page != nil {
		s.PageNum = int(*params.Page)
	}
	s.OnlyTargetingMe = params.OnlyTargetingMe != nil && *params.OnlyTargetingMe
	s.OnlyAdministratedByMe = params.OnlyAdministratedByMe != nil && *params.OnlyAdministratedByMe
	s.NotOverDue = params.NotOverDue != nil && *params.NotOverDue
	s.CountOnly = params.CountOnly != nil && *params.CountOnly
	return usecase.NormalizeQuestionnaireSearch(s), nil
}

func (s *QuestionnaireQuery) GetQuestionnaires(c *echo.Context, userID string, params openapi.GetQuestionnairesParams) (openapi.QuestionnaireList, error) {
	ctx := c.Request().Context()
	res := openapi.QuestionnaireList{Questionnaires: []openapi.QuestionnaireSummary{}}

	search, err := questionnaireSearchFromAPI(userID, params)
	if err != nil {
		return res, err
	}
	page, err := s.questionnaires.GetQuestionnaires(ctx, search)
	if err != nil {
		return res, err
	}
	res.PageMax = page.PageMax
	res.TotalRecords = page.TotalRecords
	if search.CountOnly || len(page.Questionnaires) == 0 {
		return res, nil
	}

	questionnaireIDs := make([]int, 0, len(page.Questionnaires))
	for _, questionnaire := range page.Questionnaires {
		questionnaireIDs = append(questionnaireIDs, questionnaire.ID)
	}
	notAllResponded, err := s.respondents.GetNotAllRespondedQuestionnaireIDs(ctx, questionnaireIDs)
	if err != nil {
		return res, err
	}
	myRespondents, err := s.respondents.GetRespondentInfos(ctx, userID, questionnaireIDs...)
	if err != nil {
		return res, err
	}
	myRespondentsByID := make(map[int][]model.RespondentInfo, len(page.Questionnaires))
	for _, respondent := range myRespondents {
		myRespondentsByID[respondent.QuestionnaireID] = append(myRespondentsByID[respondent.QuestionnaireID], respondent)
	}

	for _, questionnaire := range page.Questionnaires {
		mine := summarizeMyResponses(myRespondentsByID[questionnaire.ID])
		res.Questionnaires = append(res.Questionnaires, questionnaireSummaryToAPI(questionnaire, !notAllResponded[questionnaire.ID], mine))
	}
	return res, nil
}

// GetQuestionnaire 見つからなければ model.ErrRecordNotFound を返す
func (s *QuestionnaireQuery) GetQuestionnaire(c *echo.Context, questionnaireID int) (openapi.QuestionnaireDetail, error) {
	detail, err := s.questionnaires.GetQuestionnaireInfo(c.Request().Context(), questionnaireID)
	if err != nil {
		return openapi.QuestionnaireDetail{}, err
	}
	res, err := s.toAPI(c.Request().Context(), *detail)
	if err != nil {
		c.Logger().ErrorContext(c.Request().Context(), "failed to convert questionnaire to questionnaire detail", "error", err)
		return openapi.QuestionnaireDetail{}, echo.NewHTTPError(http.StatusInternalServerError, "failed to convert questionnaire to questionnaire detail")
	}
	return res, nil
}

func (s *QuestionnaireQuery) toAPI(ctx context.Context, detail model.QuestionnaireDetail) (openapi.QuestionnaireDetail, error) {
	questions, err := s.questions.load(ctx, detail.Questionnaire.ID)
	if err != nil {
		return openapi.QuestionnaireDetail{}, err
	}
	return questionnaireDetailToAPI(detail, questions)
}

// getCreated 作成直後 (または同じキーでの再送時) のアンケートを読む。消えていれば 404 にする
func (s *QuestionnaireQuery) getCreated(c *echo.Context, questionnaireID int) (openapi.QuestionnaireDetail, error) {
	detail, err := s.questionnaires.GetQuestionnaireInfo(c.Request().Context(), questionnaireID)
	if errors.Is(err, model.ErrRecordNotFound) {
		return openapi.QuestionnaireDetail{}, echo.NewHTTPError(http.StatusNotFound, "questionnaire not found")
	}
	if err != nil {
		c.Logger().ErrorContext(c.Request().Context(), "failed to get questionnaire info", "error", err)
		return openapi.QuestionnaireDetail{}, echo.NewHTTPError(http.StatusInternalServerError, "failed to get questionnaire info")
	}
	res, err := s.toAPI(c.Request().Context(), *detail)
	if err != nil {
		c.Logger().ErrorContext(c.Request().Context(), "failed to convert questionnaire to questionnaire detail", "error", err)
		return openapi.QuestionnaireDetail{}, echo.NewHTTPError(http.StatusInternalServerError, "failed to convert questionnaire to questionnaire detail")
	}
	return res, nil
}
