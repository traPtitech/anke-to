package handler

import (
	"github.com/traPtitech/anke-to/controller"
	traqAPI "github.com/traPtitech/anke-to/traq"
)

type Handler struct {
	QuestionnaireQuery   *controller.QuestionnaireQuery
	QuestionnaireCommand *controller.QuestionnaireCommand
	RemindStatus         *controller.RemindStatus
	Response             *controller.Response
	Reminder             *controller.Reminder
	Middleware           *controller.Middleware
	TraqClient           *traqAPI.APIClient
	traqCache            *traqResponseCache
	publicChannels       *publicChannels
}

func NewHandler(
	questionnaireQuery *controller.QuestionnaireQuery,
	questionnaireCommand *controller.QuestionnaireCommand,
	remindStatus *controller.RemindStatus,
	response *controller.Response,
	reminder *controller.Reminder,
	middleware *controller.Middleware,
	traqClient *traqAPI.APIClient,
) *Handler {
	reminder.ReminderInit()
	return &Handler{
		QuestionnaireQuery:   questionnaireQuery,
		QuestionnaireCommand: questionnaireCommand,
		RemindStatus:         remindStatus,
		Response:             response,
		Reminder:             reminder,
		Middleware:           middleware,
		TraqClient:           traqClient,
		traqCache:            newTraqResponseCache(),
		publicChannels:       &publicChannels{},
	}
}
