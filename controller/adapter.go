package controller

import (
	"time"

	"github.com/google/uuid"
	"github.com/traPtitech/anke-to/model"
	"github.com/traPtitech/anke-to/openapi"
)

// myResponseSummary 一覧を見ている人自身の、そのアンケートへの回答の状況
type myResponseSummary struct {
	hasDraft      bool
	hasResponse   bool
	firstResponse *time.Time
}

// summarizeMyResponses 回答を提出済みと下書きに分け、最初に見つかった提出日時を持つ
func summarizeMyResponses(respondents []model.RespondentInfo) myResponseSummary {
	var s myResponseSummary
	for _, r := range respondents {
		if !r.SubmittedAt.Valid {
			s.hasDraft = true
			continue
		}
		if s.firstResponse == nil {
			submittedAt := r.SubmittedAt.Time
			s.firstResponse = &submittedAt
		}
		s.hasResponse = true
	}
	return s
}

func questionnaireSummaryToAPI(info model.QuestionnaireInfo, allResponded bool, mine myResponseSummary) openapi.QuestionnaireSummary {
	res := openapi.QuestionnaireSummary{
		AllResponded:             allResponded,
		CreatedAt:                info.CreatedAt,
		Description:              info.Description,
		HasMyDraft:               mine.hasDraft,
		HasMyResponse:            mine.hasResponse,
		IsAdministratedByMe:      info.IsAdministratedByMe,
		IsDuplicateAnswerAllowed: info.IsDuplicateAnswerAllowed,
		IsAnonymous:              info.IsAnonymous,
		IsPublished:              info.IsPublished,
		IsTargetingMe:            info.IsTargeted,
		ModifiedAt:               info.ModifiedAt,
		QuestionnaireId:          info.ID,
		RespondedDateTimeByMe:    mine.firstResponse,
		ResponseViewableBy:       convertResSharedTo(info.ResSharedTo),
		Title:                    info.Title,
	}
	if info.ResTimeLimit.Valid {
		res.ResponseDueDateTime = &info.ResTimeLimit.Time
	}
	return res
}

func convertResponseViewableBy(resShareType openapi.ResShareType) string {
	switch resShareType {
	case "admins":
		return "administrators"
	case "respondents":
		return "respondents"
	case "anyone":
		return "public"
	default:
		return "administrators"
	}
}

func convertResSharedTo(resSharedTo string) openapi.ResShareType {
	switch resSharedTo {
	case "administrators":
		return "admins"
	case "respondents":
		return "respondents"
	case "public":
		return "anyone"
	default:
		return "admins"
	}
}

func createUsersAndGroups(users []string, groups uuid.UUIDs) openapi.UsersAndGroups {
	return openapi.UsersAndGroups{Users: users, Groups: groups}
}

func questionsToAPI(questions []storedQuestion) ([]openapi.Question, error) {
	res := make([]openapi.Question, 0, len(questions))
	for _, sq := range questions {
		q, err := questionToAPI(sq)
		if err != nil {
			return nil, err
		}
		res = append(res, q)
	}
	return res, nil
}

// questionnaireDetailToAPI 回答数は延べ数、回答者数は重複を除いた人数。匿名なら回答者を伏せる
func questionnaireDetailToAPI(detail model.QuestionnaireDetail, questions []storedQuestion) (openapi.QuestionnaireDetail, error) {
	questionsConverted, err := questionsToAPI(questions)
	if err != nil {
		return openapi.QuestionnaireDetail{}, err
	}
	q := detail.Questionnaire
	var responseDueDateTime *time.Time
	if q.ResTimeLimit.Valid {
		responseDueDateTime = &q.ResTimeLimit.Time
	}
	respondents := detail.Respondents
	responseCount := len(respondents)
	uniqueRespondents := make(map[string]struct{}, len(respondents))
	for _, r := range respondents {
		uniqueRespondents[r] = struct{}{}
	}
	respondentCount := len(uniqueRespondents)
	if q.IsAnonymous {
		respondents = []string{}
	}

	return openapi.QuestionnaireDetail{
		Admin:                    createUsersAndGroups(detail.Administrators.Users, detail.Administrators.Groups),
		Admins:                   detail.Administrators.All,
		CreatedAt:                q.CreatedAt,
		Description:              q.Description,
		IsDuplicateAnswerAllowed: q.IsDuplicateAnswerAllowed,
		IsAnonymous:              q.IsAnonymous,
		IsPublished:              q.IsPublished,
		ModifiedAt:               q.ModifiedAt,
		QuestionnaireId:          q.ID,
		Questions:                questionsConverted,
		Respondents:              respondents,
		RespondentCount:          &respondentCount,
		ResponseCount:            &responseCount,
		ResponseDueDateTime:      responseDueDateTime,
		ResponseViewableBy:       convertResSharedTo(q.ResSharedTo),
		Target:                   createUsersAndGroups(detail.Targets.Users, detail.Targets.Groups),
		Targets:                  detail.Targets.All,
		Title:                    q.Title,
	}, nil
}

// respondentDetailToAPI 匿名のアンケートなら回答者を伏せる
func respondentDetailToAPI(detail model.RespondentDetail, respondent *string, isAnonymous bool) (openapi.Response, error) {
	bodies := []openapi.ResponseBody{}
	for _, r := range detail.Responses {
		body, ok, err := responseBodyToAPI(r)
		if err != nil {
			return openapi.Response{}, err
		}
		if ok {
			bodies = append(bodies, body)
		}
	}
	if isAnonymous {
		respondent = nil
	}
	return openapi.Response{
		Body:            bodies,
		IsAnonymous:     isAnonymous,
		IsDraft:         !detail.SubmittedAt.Valid,
		ModifiedAt:      detail.ModifiedAt,
		QuestionnaireId: detail.QuestionnaireID,
		Respondent:      respondent,
		ResponseId:      detail.ResponseID,
		SubmittedAt:     detail.SubmittedAt.Time,
	}, nil
}
