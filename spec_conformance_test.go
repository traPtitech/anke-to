package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/traPtitech/anke-to/controller"
	"github.com/traPtitech/anke-to/domain"
	"github.com/traPtitech/anke-to/handler"
	"github.com/traPtitech/anke-to/model"
	"github.com/traPtitech/anke-to/openapi"
	"github.com/traPtitech/anke-to/traq"
)

type itfInt int

func (v *itfInt) UnmarshalJSON(data []byte) error {
	var rawNum int
	if err := json.Unmarshal(data, &rawNum); err == nil {
		*v = itfInt(rawNum)
		return nil
	}
	var obj struct {
		BigInt string `json:"#bigint"`
	}
	if err := json.Unmarshal(data, &obj); err != nil {
		return err
	}
	n, err := strconv.Atoi(obj.BigInt)
	if err != nil {
		return err
	}
	*v = itfInt(n)
	return nil
}

type itfSet[T comparable] struct {
	Items []T `json:"#set"`
}

type itfVariant struct {
	Tag string `json:"tag"`
}

type itfMap[K comparable, V any] struct {
	Entries []struct {
		Key K
		Val V
	}
}

func (m *itfMap[K, V]) UnmarshalJSON(data []byte) error {
	var wrapper struct {
		Pairs [][2]json.RawMessage `json:"#map"`
	}
	if err := json.Unmarshal(data, &wrapper); err != nil {
		return err
	}
	m.Entries = make([]struct {
		Key K
		Val V
	}, 0, len(wrapper.Pairs))
	for _, pair := range wrapper.Pairs {
		var k K
		var v V
		if err := json.Unmarshal(pair[0], &k); err != nil {
			return err
		}
		if err := json.Unmarshal(pair[1], &v); err != nil {
			return err
		}
		m.Entries = append(m.Entries, struct {
			Key K
			Val V
		}{Key: k, Val: v})
	}
	return nil
}

type itfQuestionnaireState struct {
	IsDeleted                bool           `json:"isDeleted"`
	IsPublished              bool           `json:"isPublished"`
	IsAnonymous              bool           `json:"isAnonymous"`
	HasDueDate               bool           `json:"hasDueDate"`
	IsDueOver                bool           `json:"isDueOver"`
	IsDuplicateAnswerAllowed bool           `json:"isDuplicateAnswerAllowed"`
	ResponseViewableBy       itfVariant     `json:"responseViewableBy"`
	Admins                   itfSet[string] `json:"admins"`
	Targets                  itfSet[string] `json:"targets"`
	RemindEnabledUsers       itfSet[string] `json:"remindEnabledUsers"`
	RemindDisabledUsers      itfSet[string] `json:"remindDisabledUsers"`
}

type itfResponseState struct {
	QuestionnaireID itfInt `json:"questionnaireId"`
	Respondent      string `json:"respondent"`
	IsDraft         bool   `json:"isDraft"`
	IsDeleted       bool   `json:"isDeleted"`
}

type itfEvent struct {
	Operation                itfVariant     `json:"operation"`
	Actor                    string         `json:"actor"`
	QuestionnaireID          itfInt         `json:"questionnaireId"`
	ResponseID               itfInt         `json:"responseId"`
	IsDraft                  bool           `json:"isDraft"`
	NextPublished            bool           `json:"nextPublished"`
	NextAnonymous            bool           `json:"nextAnonymous"`
	NextDuplicateAllowed     bool           `json:"nextDuplicateAllowed"`
	NextHasDueDate           bool           `json:"nextHasDueDate"`
	NextViewableBy           itfVariant     `json:"nextViewableBy"`
	NextTargetSelection      itfVariant     `json:"nextTargetSelection"`
	NextRemindEnabled        bool           `json:"nextRemindEnabled"`
	RequestedAllMentionAdmin bool           `json:"requestedAllMentionAdmin"`
	Decision                 itfVariant     `json:"decision"`
	Notified                 bool           `json:"notified"`
	RespondentHidden         bool           `json:"respondentHidden"`
	ExpectedRemindEnabled    bool           `json:"expectedRemindEnabled"`
	ReminderRecipients       itfSet[string] `json:"reminderRecipients"`
}

type itfState struct {
	LastEvent      itfEvent                              `json:"lastEvent"`
	Questionnaires itfMap[itfInt, itfQuestionnaireState] `json:"questionnaires"`
	Responses      itfMap[itfInt, itfResponseState]      `json:"responses"`
}

type itfTraceFile struct {
	States []itfState `json:"states"`
}

type specRecordingWebhook struct {
	mu       sync.Mutex
	messages []string
}

func (w *specRecordingWebhook) PostMessage(msg string) error {
	w.mu.Lock()
	w.messages = append(w.messages, msg)
	w.mu.Unlock()
	return nil
}

func (w *specRecordingWebhook) Reset() {
	w.mu.Lock()
	w.messages = nil
	w.mu.Unlock()
}

func (w *specRecordingWebhook) Messages() []string {
	w.mu.Lock()
	defer w.mu.Unlock()
	out := make([]string, len(w.messages))
	copy(out, w.messages)
	return out
}

func mapViewableToDomain(v itfVariant) domain.ResponseViewableBy {
	switch v.Tag {
	case "Respondents":
		return domain.ViewableByRespondents
	case "Anyone":
		return domain.ViewableByAnyone
	default:
		return domain.ViewableByAdmins
	}
}

func mapViewableToOpenAPI(v itfVariant) openapi.ResShareType {
	switch v.Tag {
	case "Respondents":
		return openapi.Respondents
	case "Anyone":
		return openapi.Anyone
	default:
		return openapi.Admins
	}
}

func mapDecisionToHTTPStatus(t *testing.T, v itfVariant) int {
	t.Helper()
	switch v.Tag {
	case "Allowed":
		return http.StatusOK
	case "Created":
		return http.StatusCreated
	case "NotFound":
		return http.StatusNotFound
	case "Forbidden":
		return http.StatusForbidden
	case "RejectUnpublishedOrOverdue":
		return http.StatusUnprocessableEntity
	case "DisallowMutation":
		return http.StatusMethodNotAllowed
	case "DuplicateResponse":
		return http.StatusConflict
	case "CannotRevertSubmittedToDraft", "InvalidAdministrator":
		return http.StatusBadRequest
	default:
		t.Fatalf("unknown Quint Decision tag %q", v.Tag)
		return 0
	}
}

func mapTargetSelection(sel itfVariant, mapActor func(string) string) []string {
	switch sel.Tag {
	case "NoTarget":
		return []string{}
	case "AllMembersTarget":
		return []string{domain.AllMentionUser}
	default:
		return []string{mapActor("target")}
	}
}

var prepareTestDB = sync.OnceValue(func() error {
	if err := model.EstablishConnection("test"); err != nil {
		return err
	}
	_, err := model.Migrate()
	return err
})

type apiRequest func(method, path, user string, body any) *httptest.ResponseRecorder

// newTestServer 本番と同じミドルウェア構成で実DBにつないだ API サーバーを作る
func newTestServer(t *testing.T) (*echo.Echo, *specRecordingWebhook) {
	t.Helper()
	if strings.TrimSpace(os.Getenv("MARIADB_HOSTNAME")) == "" {
		t.Skip("MARIADB_HOSTNAME is not set")
	}
	require.NoError(t, prepareTestDB())
	webhook := &specRecordingWebhook{}
	qRepo := model.NewQuestionnaire()
	rRepo := model.NewRespondent()
	respRepo := model.NewResponse()
	targetRepo := model.NewTarget()
	targetGroupRepo := model.NewTargetGroup()
	targetUserRepo := model.NewTargetUser()
	adminRepo := model.NewAdministrator()
	adminGroupRepo := model.NewAdministratorGroup()
	adminUserRepo := model.NewAdministratorUser()
	questionRepo := model.NewQuestion()
	optionRepo := model.NewOption()
	scaleLabelRepo := model.NewScaleLabel()
	validationRepo := model.NewValidation()
	txRepo := model.NewTransaction()
	reminderTargetRepo := model.NewReminderTarget()
	idempotencyKeyRepo := model.NewIdempotencyKey()

	traqClient := traq.NewTraqAPIClientWithCacheTTL("", 0)
	remCtrl := controller.NewReminder(traqClient)
	questions := controller.NewQuestionStore(questionRepo, optionRepo, scaleLabelRepo, validationRepo)
	members := controller.NewMemberStore(targetRepo, targetUserRepo, targetGroupRepo, adminRepo, adminUserRepo, adminGroupRepo, reminderTargetRepo)
	query := controller.NewQuestionnaireQuery(qRepo, rRepo, questions)
	command := controller.NewQuestionnaireCommand(qRepo, members, questions, controller.NewResponseStore(rRepo, respRepo), txRepo, webhook, traqClient, remCtrl, query, idempotencyKeyRepo)
	respCtrl := controller.NewResponse(qRepo, rRepo, respRepo, questions, txRepo, idempotencyKeyRepo)
	mw := controller.NewMiddleware(adminRepo, rRepo, questionRepo, qRepo)
	api := handler.NewHandler(query, command, controller.NewRemindStatus(qRepo, targetRepo, reminderTargetRepo), respCtrl, remCtrl, mw, traqClient)

	e := echo.New()
	configureBaseMiddlewares(e, "test")
	e.Use(mw.SetUserIDMiddleware)
	e.Use(newMiddlewareSwitcher(mw).ApplyMiddlewares)
	openapi.RegisterHandlersWithBaseURL(e, api, "/api")

	return e, webhook
}

func newTestAPI(t *testing.T) (apiRequest, *specRecordingWebhook) {
	t.Helper()
	e, webhook := newTestServer(t)

	doReq := func(method, path, user string, body any) *httptest.ResponseRecorder {
		var bodyReader *bytes.Reader
		if body != nil {
			b, marshalErr := json.Marshal(body)
			require.NoError(t, marshalErr)
			bodyReader = bytes.NewReader(b)
		} else {
			bodyReader = bytes.NewReader(nil)
		}
		req := httptest.NewRequest(method, "http://localhost:1323"+path, bodyReader)
		if body != nil {
			req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		}
		req.Header.Set("X-Forwarded-User", user)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)
		return rec
	}

	return doReq, webhook
}

func TestSpecConformanceITFTraces(t *testing.T) {
	doReq, webhook := newTestAPI(t)
	qRepo := model.NewQuestionnaire()
	traceFiles, err := filepath.Glob("spec/traces/*.itf.json")
	require.NoError(t, err)
	require.NotEmpty(t, traceFiles, "expected generated ITF trace files under spec/traces/")
	sort.Strings(traceFiles)

	knownActors := []string{"admin", "target", "other"}

	for traceIdx, tracePath := range traceFiles {
		t.Run(filepath.Base(tracePath), func(t *testing.T) {
			raw, readErr := os.ReadFile(tracePath)
			require.NoError(t, readErr)

			var trace itfTraceFile
			require.NoError(t, json.Unmarshal(raw, &trace))
			require.NotEmpty(t, trace.States)

			// 並列実行や連続実行でも別トレースのアンケートと名前・対象者が衝突しないようプレフィックスを分ける。
			prefix := fmt.Sprintf("i%d_%x_", traceIdx, time.Now().UnixNano()&0xffffff)
			mapActor := func(actor string) string {
				if actor == domain.AllMentionUser {
					return domain.AllMentionUser
				}
				return prefix + actor
			}
			missingQBase := 800_000_000 + traceIdx*1000
			missingRBase := 850_000_000 + traceIdx*1000

			qidMap := make(map[int]int)
			ridMap := make(map[int]int)
			qQuestionID := make(map[int]int)
			rToSpecQID := make(map[int]int)
			t.Cleanup(func() {
				cleanupSpecQuestionnaires(t, qidMap)
			})

			realQID := func(specQID int) int {
				if id, ok := qidMap[specQID]; ok {
					return id
				}
				return missingQBase + specQID
			}
			realRID := func(specRID int) int {
				if id, ok := ridMap[specRID]; ok {
					return id
				}
				return missingRBase + specRID
			}

			for stepIdx, st := range trace.States {
				ev := st.LastEvent
				if ev.Operation.Tag == "Init" {
					continue
				}
				actor := mapActor(ev.Actor)
				expectedStatus := mapDecisionToHTTPStatus(t, ev.Decision)
				webhook.Reset()

				switch ev.Operation.Tag {
				case "CreateQuestionnaire":
					var due *time.Time
					if ev.NextHasDueDate {
						d := time.Now().Add(24 * time.Hour).UTC()
						due = &d
					}
					adminUsers := []string{actor}
					if ev.RequestedAllMentionAdmin {
						adminUsers = append(adminUsers, domain.AllMentionUser)
					}
					newQ := openapi.NewQuestion{Title: "Spec Q1", IsRequired: false}
					require.NoError(t, newQ.FromQuestionSettingsText(openapi.QuestionSettingsText{
						QuestionType: openapi.QuestionSettingsTextQuestionTypeText,
					}))
					reqBody := openapi.PostQuestionnaireJSONRequestBody{
						Title:                    fmt.Sprintf("Spec_%s_q%d", prefix, ev.QuestionnaireID),
						Description:              "conformance",
						ResponseDueDateTime:      due,
						ResponseViewableBy:       mapViewableToOpenAPI(ev.NextViewableBy),
						IsPublished:              ev.NextPublished,
						IsAnonymous:              ev.NextAnonymous,
						IsDuplicateAnswerAllowed: ev.NextDuplicateAllowed,
						Target:                   openapi.UsersAndGroups{Users: mapTargetSelection(ev.NextTargetSelection, mapActor), Groups: []uuid.UUID{}},
						Admin:                    openapi.UsersAndGroups{Users: adminUsers, Groups: []uuid.UUID{}},
						Questions:                []openapi.NewQuestion{newQ},
					}
					rec := doReq(http.MethodPost, "/api/questionnaires", actor, reqBody)
					require.Equal(t, expectedStatus, rec.Code, "step %d CreateQuestionnaire", stepIdx)
					if rec.Code == http.StatusCreated {
						var detail openapi.QuestionnaireDetail
						require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &detail))
						qidMap[int(ev.QuestionnaireID)] = detail.QuestionnaireId
						if len(detail.Questions) > 0 && detail.Questions[0].QuestionId != nil {
							qQuestionID[int(ev.QuestionnaireID)] = *detail.Questions[0].QuestionId
						}
					}
					assert.Equal(t, ev.Notified, len(webhook.Messages()) > 0, "step %d CreateQuestionnaire webhook", stepIdx)

				case "EditQuestionnaire":
					var due *time.Time
					if ev.NextHasDueDate {
						d := time.Now().Add(24 * time.Hour).UTC()
						due = &d
					}
					var editQ openapi.Question
					if qid, ok := qQuestionID[int(ev.QuestionnaireID)]; ok {
						editQ = openapi.Question{QuestionId: &qid, Title: "Spec Q1", IsRequired: false}
					} else {
						editQ = openapi.Question{Title: "Spec Q1", IsRequired: false}
					}
					require.NoError(t, editQ.FromQuestionSettingsText(openapi.QuestionSettingsText{
						QuestionType: openapi.QuestionSettingsTextQuestionTypeText,
					}))
					targetUsers := mapTargetSelection(ev.NextTargetSelection, mapActor)
					reqBody := openapi.EditQuestionnaireJSONRequestBody{
						Title:                    fmt.Sprintf("Spec_%s_q%d_edit", prefix, ev.QuestionnaireID),
						Description:              "conformance",
						ResponseDueDateTime:      due,
						ResponseViewableBy:       mapViewableToOpenAPI(ev.NextViewableBy),
						IsPublished:              ev.NextPublished,
						IsAnonymous:              ev.NextAnonymous,
						IsDuplicateAnswerAllowed: ev.NextDuplicateAllowed,
						Target:                   &openapi.UsersAndGroups{Users: targetUsers, Groups: []uuid.UUID{}},
						Questions:                []openapi.Question{editQ},
					}
					if ev.RequestedAllMentionAdmin {
						reqBody.Admin = &openapi.UsersAndGroups{
							Users:  []string{actor, domain.AllMentionUser},
							Groups: []uuid.UUID{},
						}
					}
					rec := doReq(http.MethodPatch, fmt.Sprintf("/api/questionnaires/%d", realQID(int(ev.QuestionnaireID))), actor, reqBody)
					require.Equal(t, expectedStatus, rec.Code, "step %d EditQuestionnaire", stepIdx)
					assert.Equal(t, ev.Notified, len(webhook.Messages()) > 0, "step %d EditQuestionnaire webhook", stepIdx)

				case "CloseQuestionnaire":
					rec := doReq(http.MethodPost, fmt.Sprintf("/api/questionnaires/%d/close", realQID(int(ev.QuestionnaireID))), actor, nil)
					require.Equal(t, expectedStatus, rec.Code, "step %d CloseQuestionnaire", stepIdx)

				case "DeleteQuestionnaire":
					rec := doReq(http.MethodDelete, fmt.Sprintf("/api/questionnaires/%d", realQID(int(ev.QuestionnaireID))), actor, nil)
					require.Equal(t, expectedStatus, rec.Code, "step %d DeleteQuestionnaire", stepIdx)

				case "ReadQuestionnaire":
					rec := doReq(http.MethodGet, fmt.Sprintf("/api/questionnaires/%d", realQID(int(ev.QuestionnaireID))), actor, nil)
					require.Equal(t, expectedStatus, rec.Code, "step %d ReadQuestionnaire", stepIdx)

				case "ReadResults":
					rec := doReq(http.MethodGet, fmt.Sprintf("/api/questionnaires/%d/responses", realQID(int(ev.QuestionnaireID))), actor, nil)
					require.Equal(t, expectedStatus, rec.Code, "step %d ReadResults", stepIdx)
					if rec.Code == http.StatusOK {
						var list []openapi.Response
						require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &list))
						for _, item := range list {
							if ev.RespondentHidden {
								assert.Nil(t, item.Respondent, "step %d anonymous response leaked respondent", stepIdx)
							} else {
								assert.NotNil(t, item.Respondent, "step %d non-anonymous response missing respondent", stepIdx)
							}
						}
					}

				case "ReadMyResponses":
					rec := doReq(http.MethodGet, "/api/responses/myResponses", actor, nil)
					require.Equal(t, expectedStatus, rec.Code, "step %d ReadMyResponses", stepIdx)

					var myResp openapi.ResponsesWithQuestionnaireInfo
					require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &myResp))

					actualIDs := make([]int, 0)
					for _, grp := range myResp.ResponseGroups {
						for _, rItem := range grp.Responses {
							actualIDs = append(actualIDs, rItem.ResponseId)
						}
					}
					sort.Ints(actualIDs)

					qStateByID := make(map[int]itfQuestionnaireState, len(st.Questionnaires.Entries))
					for _, qe := range st.Questionnaires.Entries {
						qStateByID[int(qe.Key)] = qe.Val
					}
					expectedIDs := make([]int, 0)
					for _, re := range st.Responses.Entries {
						qs, ok := qStateByID[int(re.Val.QuestionnaireID)]
						if !ok {
							continue
						}
						qAccess := domain.QuestionnaireAccess{
							IsDeleted:          qs.IsDeleted,
							IsPublished:        qs.IsPublished,
							ResponseViewableBy: mapViewableToDomain(qs.ResponseViewableBy),
						}
						rAccess := domain.ResponseAccess{
							IsDeleted:   re.Val.IsDeleted,
							IsSubmitted: !re.Val.IsDraft,
							IsOwner:     re.Val.Respondent == ev.Actor,
						}
						actorRole := domain.ActorRole{
							UserID:  ev.Actor,
							IsAdmin: slices.Contains(qs.Admins.Items, ev.Actor),
						}
						if domain.IsVisibleInMyResponses(qAccess, rAccess, actorRole) {
							expectedIDs = append(expectedIDs, realRID(int(re.Key)))
						}
					}
					sort.Ints(expectedIDs)
					assert.Equal(t, expectedIDs, actualIDs, "step %d ReadMyResponses mismatch", stepIdx)

				case "ReadRemindStatus":
					rec := doReq(http.MethodGet, fmt.Sprintf("/api/questionnaires/%d/myRemindStatus", realQID(int(ev.QuestionnaireID))), actor, nil)
					require.Equal(t, expectedStatus, rec.Code, "step %d ReadRemindStatus", stepIdx)
					if rec.Code == http.StatusOK {
						var res openapi.QuestionnaireIsRemindEnabled
						require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &res))
						assert.Equal(t, ev.ExpectedRemindEnabled, res.IsRemindEnabled, "step %d ReadRemindStatus value", stepIdx)
					}

				case "EditRemindStatus":
					rec := doReq(
						http.MethodPatch,
						fmt.Sprintf("/api/questionnaires/%d/myRemindStatus", realQID(int(ev.QuestionnaireID))),
						actor,
						openapi.EditQuestionnaireMyRemindStatusJSONRequestBody{IsRemindEnabled: ev.NextRemindEnabled},
					)
					require.Equal(t, expectedStatus, rec.Code, "step %d EditRemindStatus", stepIdx)

				case "CreateResponse":
					questionID := 999999
					if id, ok := qQuestionID[int(ev.QuestionnaireID)]; ok {
						questionID = id
					}
					nb := openapi.NewResponseBody{QuestionId: questionID}
					require.NoError(t, nb.FromResponseBodyText(openapi.ResponseBodyText{
						QuestionType: "Text",
						Answer:       "ok",
					}))
					bodyItems := []openapi.NewResponseBody{nb}
					rec := doReq(
						http.MethodPost,
						fmt.Sprintf("/api/questionnaires/%d/responses", realQID(int(ev.QuestionnaireID))),
						actor,
						openapi.PostQuestionnaireResponseJSONRequestBody{IsDraft: ev.IsDraft, Body: bodyItems},
					)
					require.Equal(t, expectedStatus, rec.Code, "step %d CreateResponse", stepIdx)
					if rec.Code == http.StatusCreated {
						var resp openapi.Response
						require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
						ridMap[int(ev.ResponseID)] = resp.ResponseId
						rToSpecQID[int(ev.ResponseID)] = int(ev.QuestionnaireID)
						if ev.RespondentHidden {
							assert.Nil(t, resp.Respondent, "step %d anonymous post leaked respondent", stepIdx)
						} else {
							assert.NotNil(t, resp.Respondent, "step %d non-anonymous post missing respondent", stepIdx)
						}
					}

				case "ReadResponse":
					rec := doReq(http.MethodGet, fmt.Sprintf("/api/responses/%d", realRID(int(ev.ResponseID))), actor, nil)
					require.Equal(t, expectedStatus, rec.Code, "step %d ReadResponse", stepIdx)
					if rec.Code == http.StatusOK {
						var resp openapi.Response
						require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
						if ev.RespondentHidden {
							assert.Nil(t, resp.Respondent, "step %d anonymous read_response leaked respondent", stepIdx)
						} else {
							assert.NotNil(t, resp.Respondent, "step %d non-anonymous read_response missing respondent", stepIdx)
						}
					}

				case "EditResponse":
					questionID := 999999
					if sqid, ok := rToSpecQID[int(ev.ResponseID)]; ok {
						if id, ok := qQuestionID[sqid]; ok {
							questionID = id
						}
					}
					nb := openapi.NewResponseBody{QuestionId: questionID}
					require.NoError(t, nb.FromResponseBodyText(openapi.ResponseBodyText{
						QuestionType: "Text",
						Answer:       "edited",
					}))
					bodyItems := []openapi.NewResponseBody{nb}
					rec := doReq(
						http.MethodPatch,
						fmt.Sprintf("/api/responses/%d", realRID(int(ev.ResponseID))),
						actor,
						openapi.EditResponseJSONRequestBody{IsDraft: ev.IsDraft, Body: bodyItems},
					)
					require.Equal(t, expectedStatus, rec.Code, "step %d EditResponse", stepIdx)

				case "DeleteResponse":
					rec := doReq(http.MethodDelete, fmt.Sprintf("/api/responses/%d", realRID(int(ev.ResponseID))), actor, nil)
					require.Equal(t, expectedStatus, rec.Code, "step %d DeleteResponse", stepIdx)

				case "SendReminder":
					getAllMembers := func(context.Context) ([]string, error) {
						members := make([]string, 0, len(knownActors))
						for _, a := range knownActors {
							members = append(members, mapActor(a))
						}
						return members, nil
					}
					remErr := controller.ExecuteReminderOnce(
						context.Background(),
						qRepo,
						model.NewReminderTarget().GetReminderTargets,
						getAllMembers,
						webhook,
						time.Now(),
						realQID(int(ev.QuestionnaireID)),
						"1日",
					)
					if !ev.Notified {
						if remErr != nil {
							assert.ErrorIs(t, remErr, model.ErrRecordNotFound, "step %d SendReminder unexpected error", stepIdx)
						}
						assert.Empty(t, webhook.Messages(), "step %d SendReminder should not notify", stepIdx)
					} else {
						require.NoError(t, remErr, "step %d SendReminder", stepIdx)
						msgs := webhook.Messages()
						require.NotEmpty(t, msgs, "step %d SendReminder expected webhook", stepIdx)
						joined := strings.Join(msgs, "\n")
						assert.NotContains(t, joined, "@"+domain.AllMentionUser, "step %d reminder must not mention @traP directly", stepIdx)

						actualRecipients := make([]string, 0, len(knownActors))
						for _, a := range knownActors {
							if strings.Contains(joined, "@"+mapActor(a)) {
								actualRecipients = append(actualRecipients, a)
							}
						}
						expectedRecipients := append([]string(nil), ev.ReminderRecipients.Items...)
						sort.Strings(actualRecipients)
						sort.Strings(expectedRecipients)
						assert.Equal(t, expectedRecipients, actualRecipients, "step %d reminder recipients mismatch", stepIdx)
					}

				default:
					t.Fatalf("unknown op %q in step %d", ev.Operation.Tag, stepIdx)
				}
			}
		})
	}
}

func cleanupSpecQuestionnaires(t *testing.T, qidMap map[int]int) {
	t.Helper()
	if len(qidMap) == 0 {
		return
	}
	user := os.Getenv("MARIADB_USERNAME")
	pass := os.Getenv("MARIADB_PASSWORD")
	host := os.Getenv("MARIADB_HOSTNAME")
	port := os.Getenv("MARIADB_PORT")
	dbname := os.Getenv("MARIADB_DATABASE")
	if dbname == "" {
		return
	}
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true&loc=Asia%%2FTokyo&charset=utf8mb4", user, pass, host, port, dbname)
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Logf("cleanupSpecQuestionnaires open db: %v", err)
		return
	}
	defer db.Close()

	stmts := []string{
		"DELETE FROM responses WHERE response_id IN (SELECT response_id FROM respondents WHERE questionnaire_id = ?)",
		"DELETE FROM respondents WHERE questionnaire_id = ?",
		"DELETE FROM options WHERE question_id IN (SELECT id FROM question WHERE questionnaire_id = ?)",
		"DELETE FROM scale_labels WHERE question_id IN (SELECT id FROM question WHERE questionnaire_id = ?)",
		"DELETE FROM validations WHERE question_id IN (SELECT id FROM question WHERE questionnaire_id = ?)",
		"DELETE FROM question WHERE questionnaire_id = ?",
		"DELETE FROM reminder_targets WHERE questionnaire_id = ?",
		"DELETE FROM targets WHERE questionnaire_id = ?",
		"DELETE FROM target_users WHERE questionnaire_id = ?",
		"DELETE FROM target_groups WHERE questionnaire_id = ?",
		"DELETE FROM administrators WHERE questionnaire_id = ?",
		"DELETE FROM administrator_users WHERE questionnaire_id = ?",
		"DELETE FROM administrator_groups WHERE questionnaire_id = ?",
		"DELETE FROM questionnaires WHERE id = ?",
	}
	for _, qid := range qidMap {
		for _, q := range stmts {
			if _, execErr := db.Exec(q, qid); execErr != nil {
				t.Logf("cleanupSpecQuestionnaires %q qid=%d: %v", q, qid, execErr)
			}
		}
	}
}
