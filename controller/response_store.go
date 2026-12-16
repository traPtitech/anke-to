package controller

import (
	"context"

	"github.com/traPtitech/anke-to/model"
)

// ResponseStore アンケートへの回答をまとめて扱う
type ResponseStore struct {
	respondents model.IRespondent
	responses   model.IResponse
}

func NewResponseStore(respondent model.IRespondent, response model.IResponse) *ResponseStore {
	return &ResponseStore{respondents: respondent, responses: response}
}

// deleteAll アンケートへの回答と各設問への回答をすべて消す
func (s *ResponseStore) deleteAll(ctx context.Context, questionnaireID int) error {
	responseIDs, err := s.respondents.DeleteRespondentsByQuestionnaireID(ctx, questionnaireID)
	if err != nil {
		return err
	}
	return s.responses.DeleteResponsesByResponseIDs(ctx, responseIDs)
}
