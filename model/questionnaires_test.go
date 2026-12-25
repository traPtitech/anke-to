package model

import (
	"context"
	"errors"
	"math"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/guregu/null/v6"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/traPtitech/anke-to/usecase"
	"gorm.io/gorm"
)

const questionnairesTestUserID = "questionnairesUser"
const questionnairesTestUserID2 = "questionnairesUser2"
const invalidQuestionnairesTestUserID = "invalidQuestionnairesUser"

var questionnairesTestGroupID, _ = uuid.Parse("bc6527d5-740b-4ee9-9e61-0a374ae005b5") // グループメンバーがquestionnairesTestUserIDのみであると仮定

var questionnairesNow = time.Now()

type QuestionnairesTestData struct {
	questionnaire       *Questionnaires
	targets             []string
	targetUsers         []string
	targetGroups        []uuid.UUID
	administrators      []string
	administratorUsers  []string
	administratorGroups []uuid.UUID
	respondents         []*QuestionnairesTestRespondent
}

type QuestionnairesTestRespondent struct {
	respondent  *Respondents
	isSubmitted bool
}

var (
	datas                   = []*QuestionnairesTestData{}
	deletedQuestionnaireIDs = []int{}
	userTargetMap           = map[string][]int{}
	userAdministratorMap    = map[string][]int{}
	userRespondentMap       = map[string][]int{}
)

func TestQuestionnaires(t *testing.T) {
	setupQuestionnairesTest(t)

	t.Run("InsertQuestionnaire", insertQuestionnaireTest)
	t.Run("UpdateQuestionnaire", updateQuestionnaireTest)
	t.Run("UpdateQuestionnaireLimit", updateQuestionnaireLimitTest)
	t.Run("DeleteQuestionnaire", deleteQuestionnaireTest)
	t.Run("GetQuestionnaires", getQuestionnairesTest)
	t.Run("GetAdminQuestionnaires", getAdminQuestionnairesTest)
	t.Run("GetQuestionnaireInfo", getQuestionnaireInfoTest)
	t.Run("GetTargettedQuestionnaires", getTargettedQuestionnairesTest)
	t.Run("GetQuestionnaireLimit", getQuestionnaireLimitTest)
	t.Run("GetQuestionnaireLimitByResponseID", getQuestionnaireLimitByResponseIDTest)
	t.Run("GetResponseReadPrivilegeInfoByResponseID", getResponseReadPrivilegeInfoByResponseIDTest)
	t.Run("GetResponseReadPrivilegeInfoByQuestionnaireID", getResponseReadPrivilegeInfoByQuestionnaireIDTest)
}

func setupQuestionnairesTest(t *testing.T) {
	datas = []*QuestionnairesTestData{
		{
			questionnaire: &Questionnaires{
				Title:        "第1回集会らん☆ぷろ募集アンケートGetQuestionnaireTest",
				Description:  "第1回集会らん☆ぷろ参加者募集",
				ResTimeLimit: null.NewTime(questionnairesNow, true),
				ResSharedTo:  "public",
				IsPublished:  true,
				CreatedAt:    questionnairesNow,
				ModifiedAt:   questionnairesNow,
			},
			targets:             []string{},
			targetUsers:         []string{},
			targetGroups:        []uuid.UUID{},
			administrators:      []string{},
			administratorUsers:  []string{},
			administratorGroups: []uuid.UUID{},
			respondents:         []*QuestionnairesTestRespondent{},
		},
		{
			questionnaire: &Questionnaires{
				Title:        "第1回集会らん☆ぷろ募集アンケートGetQuestionnaireTest",
				Description:  "第1回集会らん☆ぷろ参加者募集",
				ResTimeLimit: null.NewTime(time.Time{}, false),
				ResSharedTo:  "respondents",
				IsPublished:  true,
				CreatedAt:    questionnairesNow,
				ModifiedAt:   questionnairesNow,
			},
			targets:             []string{questionnairesTestUserID},
			targetUsers:         []string{questionnairesTestUserID},
			targetGroups:        []uuid.UUID{questionnairesTestGroupID},
			administrators:      []string{},
			administratorUsers:  []string{},
			administratorGroups: []uuid.UUID{},
			respondents:         []*QuestionnairesTestRespondent{},
		},
		{
			questionnaire: &Questionnaires{
				Title:        "第1回集会らん☆ぷろ募集アンケート",
				Description:  "第1回集会らん☆ぷろ参加者募集",
				ResTimeLimit: null.NewTime(time.Time{}, false),
				ResSharedTo:  "administrators",
				IsPublished:  true,
				CreatedAt:    questionnairesNow.Add(time.Second),
				ModifiedAt:   questionnairesNow.Add(2 * time.Second),
			},
			targets:             []string{},
			targetUsers:         []string{},
			targetGroups:        []uuid.UUID{},
			administrators:      []string{questionnairesTestUserID},
			administratorUsers:  []string{questionnairesTestUserID},
			administratorGroups: []uuid.UUID{},
			respondents:         []*QuestionnairesTestRespondent{},
		},
		{
			questionnaire: &Questionnaires{
				Title:        "第1回集会らん☆ぷろ募集アンケート",
				Description:  "第1回集会らん☆ぷろ参加者募集",
				ResTimeLimit: null.NewTime(time.Time{}, false),
				ResSharedTo:  "public",
				IsPublished:  true,
				CreatedAt:    questionnairesNow,
				ModifiedAt:   questionnairesNow,
			},
			targets:             []string{},
			targetUsers:         []string{},
			targetGroups:        []uuid.UUID{},
			administrators:      []string{},
			administratorUsers:  []string{},
			administratorGroups: []uuid.UUID{},
			respondents: []*QuestionnairesTestRespondent{
				{
					respondent: &Respondents{
						UserTraqid: questionnairesTestUserID,
					},
					isSubmitted: true,
				},
			},
		},
		{
			questionnaire: &Questionnaires{
				Title:        "第1回集会らん☆ぷろ募集アンケート",
				Description:  "第1回集会らん☆ぷろ参加者募集",
				ResTimeLimit: null.NewTime(time.Time{}, false),
				ResSharedTo:  "public",
				IsPublished:  true,
				CreatedAt:    questionnairesNow,
				ModifiedAt:   questionnairesNow,
			},
			targets:             []string{},
			targetUsers:         []string{},
			targetGroups:        []uuid.UUID{},
			administrators:      []string{},
			administratorUsers:  []string{},
			administratorGroups: []uuid.UUID{},
			respondents: []*QuestionnairesTestRespondent{
				{
					respondent: &Respondents{
						UserTraqid: questionnairesTestUserID,
					},
				},
			},
		},
		{
			questionnaire: &Questionnaires{
				Title:        "第1回集会らん☆ぷろ募集アンケートGetQuestionnaireTest",
				Description:  "第1回集会らん☆ぷろ参加者募集",
				ResTimeLimit: null.NewTime(time.Time{}, false),
				ResSharedTo:  "public",
				IsPublished:  true,
				CreatedAt:    questionnairesNow.Add(2 * time.Second),
				ModifiedAt:   questionnairesNow.Add(3 * time.Second),
			},
			targets:             []string{questionnairesTestUserID},
			targetUsers:         []string{},
			targetGroups:        []uuid.UUID{questionnairesTestGroupID},
			administrators:      []string{questionnairesTestUserID},
			administratorUsers:  []string{questionnairesTestUserID},
			administratorGroups: []uuid.UUID{},
			respondents:         []*QuestionnairesTestRespondent{},
		},
		{
			questionnaire: &Questionnaires{
				Title:        "第1回集会らん☆ぷろ募集アンケートGetQuestionnaireTest",
				Description:  "第1回集会らん☆ぷろ参加者募集",
				ResTimeLimit: null.NewTime(time.Time{}, false),
				ResSharedTo:  "public",
				IsPublished:  true,
				CreatedAt:    questionnairesNow,
				ModifiedAt:   questionnairesNow,
				DeletedAt: gorm.DeletedAt{
					Time:  questionnairesNow,
					Valid: true,
				},
			},
			targets:             []string{},
			targetUsers:         []string{},
			targetGroups:        []uuid.UUID{},
			administrators:      []string{},
			administratorUsers:  []string{},
			administratorGroups: []uuid.UUID{},
			respondents:         []*QuestionnairesTestRespondent{},
		},
	}
	for i := 0; i < 20; i++ {
		datas = append(datas, &QuestionnairesTestData{
			questionnaire: &Questionnaires{
				Title:        "第1回集会らん☆ぷろ募集アンケート",
				Description:  "第1回集会らん☆ぷろ参加者募集",
				ResTimeLimit: null.NewTime(time.Time{}, false),
				ResSharedTo:  "public",
				IsPublished:  true,
				CreatedAt:    questionnairesNow.Add(time.Duration(len(datas)) * time.Second),
				ModifiedAt:   questionnairesNow,
			},
			targets:             []string{},
			targetUsers:         []string{},
			targetGroups:        []uuid.UUID{},
			administrators:      []string{},
			administratorUsers:  []string{},
			administratorGroups: []uuid.UUID{},
			respondents:         []*QuestionnairesTestRespondent{},
		})
	}
	datas = append(datas, &QuestionnairesTestData{
		questionnaire: &Questionnaires{
			Title:        "第1回集会らん☆ぷろ募集アンケートGetQuestionnaireTest",
			Description:  "第1回集会らん☆ぷろ参加者募集",
			ResTimeLimit: null.NewTime(time.Time{}, false),
			ResSharedTo:  "public",
			IsPublished:  true,
			CreatedAt:    questionnairesNow.Add(2 * time.Second),
			ModifiedAt:   questionnairesNow.Add(3 * time.Second),
		},
		targets:             []string{questionnairesTestUserID},
		targetUsers:         []string{questionnairesTestUserID},
		targetGroups:        []uuid.UUID{},
		administrators:      []string{questionnairesTestUserID},
		administratorUsers:  []string{questionnairesTestUserID},
		administratorGroups: []uuid.UUID{},
		respondents:         []*QuestionnairesTestRespondent{},
	}, &QuestionnairesTestData{
		questionnaire: &Questionnaires{
			Title:        "第1回集会らん☆ぷろ募集アンケート",
			Description:  "第1回集会らん☆ぷろ参加者募集",
			ResTimeLimit: null.NewTime(time.Time{}, false),
			ResSharedTo:  "public",
			IsPublished:  true,
			CreatedAt:    questionnairesNow,
			ModifiedAt:   questionnairesNow,
		},
		targets:             []string{},
		targetUsers:         []string{},
		targetGroups:        []uuid.UUID{},
		administrators:      []string{questionnairesTestUserID, questionnairesTestUserID2},
		administratorUsers:  []string{questionnairesTestUserID, questionnairesTestUserID2},
		administratorGroups: []uuid.UUID{questionnairesTestGroupID},
		respondents: []*QuestionnairesTestRespondent{
			{
				respondent: &Respondents{
					UserTraqid: questionnairesTestUserID,
				},
				isSubmitted: true,
			},
		},
	}, &QuestionnairesTestData{
		questionnaire: &Questionnaires{
			Title:        "第1回集会らん☆ぷろ募集アンケート",
			Description:  "第1回集会らん☆ぷろ参加者募集",
			ResTimeLimit: null.NewTime(time.Time{}, false),
			ResSharedTo:  "public",
			IsPublished:  true,
			CreatedAt:    questionnairesNow,
			ModifiedAt:   questionnairesNow,
		},
		targets:             []string{},
		targetUsers:         []string{},
		targetGroups:        []uuid.UUID{},
		administrators:      []string{},
		administratorUsers:  []string{},
		administratorGroups: []uuid.UUID{},
		respondents: []*QuestionnairesTestRespondent{
			{
				respondent: &Respondents{
					UserTraqid: questionnairesTestUserID,
				},
			},
		},
	}, &QuestionnairesTestData{
		questionnaire: &Questionnaires{
			Title:        "第1回集会らん☆ぷろ募集アンケート",
			Description:  "第1回集会らん☆ぷろ参加者募集",
			ResTimeLimit: null.NewTime(questionnairesNow, true),
			ResSharedTo:  "public",
			IsPublished:  true,
			CreatedAt:    questionnairesNow,
			ModifiedAt:   questionnairesNow,
		},
		targets:             []string{},
		targetUsers:         []string{},
		targetGroups:        []uuid.UUID{},
		administrators:      []string{questionnairesTestUserID},
		administratorUsers:  []string{questionnairesTestUserID},
		administratorGroups: []uuid.UUID{},
		respondents: []*QuestionnairesTestRespondent{
			{
				respondent: &Respondents{
					UserTraqid: questionnairesTestUserID,
				},
				isSubmitted: true,
			},
		},
	}, &QuestionnairesTestData{
		questionnaire: &Questionnaires{
			Title:        "第1回集会らん☆ぷろ募集アンケート",
			Description:  "第1回集会らん☆ぷろ参加者募集",
			ResTimeLimit: null.NewTime(time.Time{}, false),
			ResSharedTo:  "public",
			IsPublished:  true,
			CreatedAt:    questionnairesNow,
			ModifiedAt:   questionnairesNow,
		},
		targets:             []string{},
		targetUsers:         []string{},
		targetGroups:        []uuid.UUID{},
		administrators:      []string{questionnairesTestUserID},
		administratorUsers:  []string{questionnairesTestUserID},
		administratorGroups: []uuid.UUID{},
		respondents: []*QuestionnairesTestRespondent{
			{
				respondent: &Respondents{
					UserTraqid: questionnairesTestUserID,
				},
				isSubmitted: true,
			},
		},
	})

	for i, data := range datas {
		if data.questionnaire.DeletedAt.Valid {
			deletedQuestionnaireIDs = append(deletedQuestionnaireIDs, data.questionnaire.ID)
		}

		err := db.
			Session(&gorm.Session{NewDB: true}).
			Create(data.questionnaire).Error
		if err != nil {
			t.Errorf("failed to create questionnaire(%+v): %v", data, err)
		}

		for _, target := range data.targets {
			questionnaires, ok := userTargetMap[target]
			if !ok {
				questionnaires = []int{}
			}
			userTargetMap[target] = append(questionnaires, datas[i].questionnaire.ID)

			err := db.
				Session(&gorm.Session{NewDB: true}).
				Create(&Targets{
					QuestionnaireID: datas[i].questionnaire.ID,
					UserTraqid:      target,
				}).Error
			if err != nil {
				t.Errorf("failed to create target: %v", err)
			}
		}

		for _, targetUser := range data.targetUsers {
			err := db.Session(&gorm.Session{NewDB: true}).Create(&TargetUsers{QuestionnaireID: datas[i].questionnaire.ID, UserTraqid: targetUser}).Error
			if err != nil {
				t.Errorf("failed to create target user: %v", err)
			}
		}

		for _, targetGroup := range data.targetGroups {
			err := db.Session(&gorm.Session{NewDB: true}).Create(&TargetGroups{QuestionnaireID: datas[i].questionnaire.ID, GroupID: targetGroup}).Error
			if err != nil {
				t.Errorf("failed to create target user: %v", err)
			}
		}

		for _, administrator := range data.administrators {
			questionnaires, ok := userAdministratorMap[administrator]
			if !ok {
				questionnaires = []int{}
			}
			userAdministratorMap[administrator] = append(questionnaires, datas[i].questionnaire.ID)

			err := db.
				Session(&gorm.Session{NewDB: true}).
				Create(&Administrators{
					QuestionnaireID: datas[i].questionnaire.ID,
					UserTraqid:      administrator,
				}).Error
			if err != nil {
				t.Errorf("failed to create target: %v", err)
			}
		}

		for _, adminUser := range data.administratorUsers {
			err := db.Session(&gorm.Session{NewDB: true}).Create(&AdministratorUsers{QuestionnaireID: datas[i].questionnaire.ID, UserTraqid: adminUser}).Error
			if err != nil {
				t.Errorf("failed to create target user: %v", err)
			}
		}

		for _, adminGroup := range data.administratorGroups {
			err := db.Session(&gorm.Session{NewDB: true}).Create(&AdministratorGroups{QuestionnaireID: datas[i].questionnaire.ID, GroupID: adminGroup}).Error
			if err != nil {
				t.Errorf("failed to create target user: %v", err)
			}
		}

		for _, respondentData := range data.respondents {
			if respondentData.isSubmitted {
				questionnaires, ok := userRespondentMap[respondentData.respondent.UserTraqid]
				if !ok {
					questionnaires = []int{}
				}
				userRespondentMap[respondentData.respondent.UserTraqid] = append(questionnaires, datas[i].questionnaire.ID)
			}

			respondentData.respondent.QuestionnaireID = data.questionnaire.ID
			if respondentData.isSubmitted {
				respondentData.respondent.SubmittedAt = null.NewTime(time.Now(), true)
			}
			err := db.
				Session(&gorm.Session{NewDB: true}).
				Create(respondentData.respondent).Error
			if err != nil {
				t.Errorf("failed to create respondent: %v", err)
			}
		}
	}
}

func insertQuestionnaireTest(t *testing.T) {
	t.Helper()

	assertion := assert.New(t)

	type args struct {
		title                    string
		description              string
		resTimeLimit             null.Time
		resSharedTo              string
		isPublished              bool
		isAnonymous              bool
		isDuplicateAnswerAllowed bool
	}
	type expect struct {
		isErr bool
		err   error
	}

	type test struct {
		description string
		args
		expect
	}

	testCases := []test{
		{
			description: "time limit: no, res shared to: public",
			args: args{
				title:        "第1回集会らん☆ぷろ募集アンケート",
				description:  "第1回集会らん☆ぷろ参加者募集",
				resTimeLimit: null.NewTime(time.Time{}, false),
				resSharedTo:  "public",
				isPublished:  true,
				isAnonymous:  false,
			},
		},
		{
			description: "time limit: yes, res shared to: public",
			args: args{
				title:        "第1回集会らん☆ぷろ募集アンケート",
				description:  "第1回集会らん☆ぷろ参加者募集",
				resTimeLimit: null.NewTime(time.Now(), true),
				resSharedTo:  "public",
				isPublished:  true,
				isAnonymous:  false,
			},
		},
		{
			description: "time limit: no, res shared to: respondents",
			args: args{
				title:        "第1回集会らん☆ぷろ募集アンケート",
				description:  "第1回集会らん☆ぷろ参加者募集",
				resTimeLimit: null.NewTime(time.Time{}, false),
				resSharedTo:  "respondents",
				isPublished:  true,
				isAnonymous:  false,
			},
		},
		{
			description: "time limit: no, res shared to: administrators",
			args: args{
				title:        "第1回集会らん☆ぷろ募集アンケート",
				description:  "第1回集会らん☆ぷろ参加者募集",
				resTimeLimit: null.NewTime(time.Time{}, false),
				resSharedTo:  "administrators",
				isPublished:  true,
				isAnonymous:  false,
			},
		},
		{
			description: "long title",
			args: args{
				title:        strings.Repeat("a", 1024),
				description:  "第1回集会らん☆ぷろ参加者募集",
				resTimeLimit: null.NewTime(time.Time{}, false),
				resSharedTo:  "public",
				isPublished:  true,
				isAnonymous:  false,
			},
		},
		{
			description: "too long title",
			args: args{
				title:        strings.Repeat("a", 2000),
				description:  "第1回集会らん☆ぷろ参加者募集",
				resTimeLimit: null.NewTime(time.Time{}, false),
				resSharedTo:  "public",
				isPublished:  true,
				isAnonymous:  false,
			},
			expect: expect{
				isErr: true,
			},
		},
		{
			description: "long description",
			args: args{
				title:        "第1回集会らん☆ぷろ募集アンケート",
				description:  strings.Repeat("a", 2000),
				resTimeLimit: null.NewTime(time.Time{}, false),
				resSharedTo:  "public",
				isPublished:  true,
				isAnonymous:  false,
			},
		},
		{
			description: "too long description",
			args: args{
				title:        "第1回集会らん☆ぷろ募集アンケート",
				description:  strings.Repeat("a", 200000),
				resTimeLimit: null.NewTime(time.Time{}, false),
				resSharedTo:  "public",
				isPublished:  true,
				isAnonymous:  false,
			},
			expect: expect{
				isErr: true,
			},
		},
		{
			description: "not published",
			args: args{
				title:        "第1回集会らん☆ぷろ募集アンケート",
				description:  "第1回集会らん☆ぷろ参加者募集",
				resTimeLimit: null.NewTime(time.Time{}, false),
				resSharedTo:  "public",
				isPublished:  false,
				isAnonymous:  false,
			},
		},
		{
			description: "anonymous questionnaire",
			args: args{
				title:        "第1回集会らん☆ぷろ募集アンケート",
				description:  "第1回集会らん☆ぷろ参加者募集",
				resTimeLimit: null.NewTime(time.Time{}, false),
				resSharedTo:  "public",
				isPublished:  true,
				isAnonymous:  true,
			},
		},
	}

	for _, testCase := range testCases {
		ctx := context.Background()

		questionnaireID, err := questionnaireImpl.InsertQuestionnaire(ctx, testCase.args.title, testCase.args.description, testCase.args.resTimeLimit, testCase.args.resSharedTo, testCase.args.isPublished, testCase.args.isAnonymous, testCase.args.isDuplicateAnswerAllowed)

		if !testCase.expect.isErr {
			assertion.NoError(err, testCase.description, "no error")
		} else if testCase.expect.err != nil {
			assertion.Equal(testCase.expect.err, err, testCase.description, "error")
		}
		if err != nil {
			continue
		}

		questionnaire := Questionnaires{}
		err = db.
			Session(&gorm.Session{NewDB: true}).
			Where("id = ?", questionnaireID).
			First(&questionnaire).Error
		if err != nil {
			t.Errorf("failed to get questionnaire(%s): %v", testCase.description, err)
		}

		assertion.Equal(testCase.args.title, questionnaire.Title, testCase.description, "title")
		assertion.Equal(testCase.args.description, questionnaire.Description, testCase.description, "description")
		assertion.WithinDuration(testCase.args.resTimeLimit.ValueOrZero(), questionnaire.ResTimeLimit.ValueOrZero(), 2*time.Second, testCase.description, "res_time_limit")
		assertion.Equal(testCase.args.resSharedTo, questionnaire.ResSharedTo, testCase.description, "res_shared_to")
		assertion.Equal(testCase.args.isPublished, questionnaire.IsPublished, testCase.description, "is_published")
		assertion.Equal(testCase.args.isDuplicateAnswerAllowed, questionnaire.IsDuplicateAnswerAllowed, testCase.description, "is_duplicate_answer_allowed")

		assertion.WithinDuration(time.Now(), questionnaire.CreatedAt, 2*time.Second, testCase.description, "created_at")
		assertion.WithinDuration(time.Now(), questionnaire.ModifiedAt, 2*time.Second, testCase.description, "modified_at")
	}
}

func updateQuestionnaireTest(t *testing.T) {
	t.Helper()

	assertion := assert.New(t)

	type args struct {
		title                    string
		description              string
		resTimeLimit             null.Time
		resSharedTo              string
		isPublished              bool
		isAnonymous              bool
		isDuplicateAnswerAllowed bool
	}
	type expect struct {
		isErr bool
		err   error
	}

	type test struct {
		description string
		before      args
		after       args
		expect
	}

	testCases := []test{
		{
			description: "update res_shared_to",
			before: args{
				title:        "第1回集会らん☆ぷろ募集アンケート",
				description:  "第1回集会らん☆ぷろ参加者募集",
				resTimeLimit: null.NewTime(time.Time{}, false),
				resSharedTo:  "public",
				isPublished:  true,
				isAnonymous:  false,
			},
			after: args{
				title:        "第1回集会らん☆ぷろ募集アンケート",
				description:  "第1回集会らん☆ぷろ参加者募集",
				resTimeLimit: null.NewTime(time.Time{}, false),
				resSharedTo:  "respondents",
				isPublished:  true,
				isAnonymous:  false,
			},
		},
		{
			description: "update title",
			before: args{
				title:        "第1回集会らん☆ぷろ募集アンケート",
				description:  "第1回集会らん☆ぷろ参加者募集",
				resTimeLimit: null.NewTime(time.Time{}, false),
				resSharedTo:  "public",
				isPublished:  true,
				isAnonymous:  false,
			},
			after: args{
				title:        "第2回集会らん☆ぷろ募集アンケート",
				description:  "第1回集会らん☆ぷろ参加者募集",
				resTimeLimit: null.NewTime(time.Time{}, false),
				resSharedTo:  "public",
				isPublished:  true,
				isAnonymous:  false,
			},
		},
		{
			description: "update description",
			before: args{
				title:        "第1回集会らん☆ぷろ募集アンケート",
				description:  "第1回集会らん☆ぷろ参加者募集",
				resTimeLimit: null.NewTime(time.Time{}, false),
				resSharedTo:  "public",
				isPublished:  true,
				isAnonymous:  false,
			},
			after: args{
				title:        "第1回集会らん☆ぷろ募集アンケート",
				description:  "第2回集会らん☆ぷろ参加者募集",
				resTimeLimit: null.NewTime(time.Time{}, false),
				resSharedTo:  "public",
				isPublished:  true,
				isAnonymous:  false,
			},
		},
		{
			description: "update res_shared_to(res_time_limit is valid)",
			before: args{
				title:        "第1回集会らん☆ぷろ募集アンケート",
				description:  "第1回集会らん☆ぷろ参加者募集",
				resTimeLimit: null.NewTime(time.Now(), true),
				resSharedTo:  "public",
				isPublished:  true,
				isAnonymous:  false,
			},
			after: args{
				title:        "第1回集会らん☆ぷろ募集アンケート",
				description:  "第1回集会らん☆ぷろ参加者募集",
				resTimeLimit: null.NewTime(time.Now(), true),
				resSharedTo:  "respondents",
				isPublished:  true,
				isAnonymous:  false,
			},
		},
		{
			description: "update title(res_time_limit is valid)",
			before: args{
				title:        "第1回集会らん☆ぷろ募集アンケート",
				description:  "第1回集会らん☆ぷろ参加者募集",
				resTimeLimit: null.NewTime(time.Now(), true),
				resSharedTo:  "public",
				isPublished:  true,
				isAnonymous:  false,
			},
			after: args{
				title:        "第2回集会らん☆ぷろ募集アンケート",
				description:  "第1回集会らん☆ぷろ参加者募集",
				resTimeLimit: null.NewTime(time.Now(), true),
				resSharedTo:  "public",
				isPublished:  true,
				isAnonymous:  false,
			},
		},
		{
			description: "update description(res_time_limit is valid)",
			before: args{
				title:        "第1回集会らん☆ぷろ募集アンケート",
				description:  "第1回集会らん☆ぷろ参加者募集",
				resTimeLimit: null.NewTime(time.Now(), true),
				resSharedTo:  "public",
				isPublished:  true,
				isAnonymous:  false,
			},
			after: args{
				title:        "第1回集会らん☆ぷろ募集アンケート",
				description:  "第2回集会らん☆ぷろ参加者募集",
				resTimeLimit: null.NewTime(time.Now(), true),
				resSharedTo:  "public",
				isPublished:  true,
				isAnonymous:  false,
			},
		},
		{
			description: "update res_time_limit(null->time)",
			before: args{
				title:        "第1回集会らん☆ぷろ募集アンケート",
				description:  "第1回集会らん☆ぷろ参加者募集",
				resTimeLimit: null.NewTime(time.Time{}, false),
				resSharedTo:  "public",
				isPublished:  true,
				isAnonymous:  false,
			},
			after: args{
				title:        "第1回集会らん☆ぷろ募集アンケート",
				description:  "第1回集会らん☆ぷろ参加者募集",
				resTimeLimit: null.NewTime(time.Now(), true),
				resSharedTo:  "public",
				isPublished:  true,
				isAnonymous:  false,
			},
		},
		{
			description: "update res_time_limit(time->time)",
			before: args{
				title:        "第1回集会らん☆ぷろ募集アンケート",
				description:  "第1回集会らん☆ぷろ参加者募集",
				resTimeLimit: null.NewTime(time.Now(), true),
				resSharedTo:  "public",
				isPublished:  true,
				isAnonymous:  false,
			},
			after: args{
				title:        "第1回集会らん☆ぷろ募集アンケート",
				description:  "第1回集会らん☆ぷろ参加者募集",
				resTimeLimit: null.NewTime(time.Now().Add(time.Minute), true),
				resSharedTo:  "public",
				isPublished:  true,
				isAnonymous:  false,
			},
		},
		{
			description: "update res_time_limit(time->null)",
			before: args{
				title:        "第1回集会らん☆ぷろ募集アンケート",
				description:  "第1回集会らん☆ぷろ参加者募集",
				resTimeLimit: null.NewTime(time.Now(), true),
				resSharedTo:  "public",
				isPublished:  true,
				isAnonymous:  false,
			},
			after: args{
				title:        "第1回集会らん☆ぷろ募集アンケート",
				description:  "第1回集会らん☆ぷろ参加者募集",
				resTimeLimit: null.NewTime(time.Time{}, false),
				resSharedTo:  "public",
				isPublished:  true,
				isAnonymous:  false,
			},
		},
		{
			description: "update is_published(false->true)",
			before: args{
				title:        "第1回集会らん☆ぷろ募集アンケート",
				description:  "第1回集会らん☆ぷろ参加者募集",
				resTimeLimit: null.NewTime(time.Time{}, false),
				resSharedTo:  "public",
				isPublished:  false,
				isAnonymous:  false,
			},
			after: args{
				title:        "第1回集会らん☆ぷろ募集アンケート",
				description:  "第1回集会らん☆ぷろ参加者募集",
				resTimeLimit: null.NewTime(time.Time{}, false),
				resSharedTo:  "public",
				isPublished:  true,
				isAnonymous:  false,
			},
		},
		{
			description: "update is_anonymous(false->true)",
			before: args{
				title:        "第1回集会らん☆ぷろ募集アンケート",
				description:  "第1回集会らん☆ぷろ参加者募集",
				resTimeLimit: null.NewTime(time.Time{}, false),
				resSharedTo:  "public",
				isPublished:  true,
				isAnonymous:  false,
			},
			after: args{
				title:        "第1回集会らん☆ぷろ募集アンケート",
				description:  "第1回集会らん☆ぷろ参加者募集",
				resTimeLimit: null.NewTime(time.Time{}, false),
				resSharedTo:  "public",
				isPublished:  true,
				isAnonymous:  true,
			},
		},
		{
			description: "update is_duplicate_answer_allowed(true->false) (res_time_limit is valid)",
			before: args{
				title:                    "第1回集会らん☆ぷろ募集アンケート",
				description:              "第1回集会らん☆ぷろ参加者募集",
				resTimeLimit:             null.NewTime(time.Now(), true),
				resSharedTo:              "public",
				isPublished:              true,
				isAnonymous:              false,
				isDuplicateAnswerAllowed: true,
			},
			after: args{
				title:                    "第1回集会らん☆ぷろ募集アンケート",
				description:              "第1回集会らん☆ぷろ参加者募集",
				resTimeLimit:             null.NewTime(time.Now(), true),
				resSharedTo:              "public",
				isPublished:              true,
				isAnonymous:              false,
				isDuplicateAnswerAllowed: false,
			},
		},
	}

	for _, testCase := range testCases {
		ctx := context.Background()

		before := &testCase.before
		questionnaire := Questionnaires{
			Title:                    before.title,
			Description:              before.description,
			ResTimeLimit:             before.resTimeLimit,
			ResSharedTo:              before.resSharedTo,
			IsPublished:              before.isPublished,
			IsDuplicateAnswerAllowed: before.isDuplicateAnswerAllowed,
		}
		err := db.
			Session(&gorm.Session{NewDB: true}).
			Create(&questionnaire).Error
		if err != nil {
			t.Errorf("failed to create questionnaire(%s): %v", testCase.description, err)
		}

		createdAt := questionnaire.CreatedAt
		questionnaireID := questionnaire.ID
		after := &testCase.after
		err = questionnaireImpl.UpdateQuestionnaire(ctx, after.title, after.description, after.resTimeLimit, after.resSharedTo, questionnaireID, after.isPublished, after.isAnonymous, after.isDuplicateAnswerAllowed)

		if !testCase.expect.isErr {
			assertion.NoError(err, testCase.description, "no error")
		} else if testCase.expect.err != nil {
			assertion.Equal(testCase.expect.err, err, testCase.description, "error")
		}
		if err != nil {
			continue
		}

		questionnaire = Questionnaires{}
		err = db.
			Session(&gorm.Session{NewDB: true}).
			Where("id = ?", questionnaireID).
			First(&questionnaire).Error
		if err != nil {
			t.Errorf("failed to get questionnaire(%s): %v", testCase.description, err)
		}

		assertion.Equal(after.title, questionnaire.Title, testCase.description, "title")
		assertion.Equal(after.description, questionnaire.Description, testCase.description, "description")
		assertion.WithinDuration(after.resTimeLimit.ValueOrZero(), questionnaire.ResTimeLimit.ValueOrZero(), 2*time.Second, testCase.description, "res_time_limit")
		assertion.Equal(after.resSharedTo, questionnaire.ResSharedTo, testCase.description, "res_shared_to")
		assertion.Equal(after.isPublished, questionnaire.IsPublished, testCase.description, "is_published")
		assertion.Equal(after.isDuplicateAnswerAllowed, questionnaire.IsDuplicateAnswerAllowed, testCase.description, "is_duplicate_answer_allowed")

		assertion.WithinDuration(createdAt, questionnaire.CreatedAt, 2*time.Second, testCase.description, "created_at")
		assertion.WithinDuration(time.Now(), questionnaire.ModifiedAt, 2*time.Second, testCase.description, "modified_at")
	}

	invalidQuestionnaireID := 1000
	for {
		err := db.
			Session(&gorm.Session{NewDB: true}).
			Where("id = ?", invalidQuestionnaireID).
			First(&Questionnaires{}).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			break
		}
		if err != nil {
			t.Errorf("failed to get questionnaire(make invalid questionnaireID): %v", err)
			break
		}

		invalidQuestionnaireID *= 10
	}

	invalidTestCases := []args{
		{
			title:        "第1回集会らん☆ぷろ募集アンケート",
			description:  "第1回集会らん☆ぷろ参加者募集",
			resTimeLimit: null.NewTime(time.Time{}, false),
			resSharedTo:  "public",
			isPublished:  true,
			isAnonymous:  false,
		},
		{
			title:        "第1回集会らん☆ぷろ募集アンケート",
			description:  "第1回集会らん☆ぷろ参加者募集",
			resTimeLimit: null.NewTime(time.Now(), true),
			resSharedTo:  "public",
			isPublished:  true,
			isAnonymous:  false,
		},
	}

	for _, arg := range invalidTestCases {
		ctx := context.Background()

		err := questionnaireImpl.UpdateQuestionnaire(ctx, arg.title, arg.description, arg.resTimeLimit, arg.resSharedTo, invalidQuestionnaireID, arg.isPublished, arg.isAnonymous, arg.isDuplicateAnswerAllowed)
		if !errors.Is(err, ErrNoRecordUpdated) {
			if err == nil {
				t.Errorf("Succeeded with invalid questionnaireID")
			} else {
				t.Errorf("failed to update questionnaire(invalid questionnireID): %v", err)
			}
		}
	}
}

func updateQuestionnaireLimitTest(t *testing.T) {
	t.Helper()

	assertion := assert.New(t)

	var createdIDs []int
	t.Cleanup(func() {
		for _, id := range createdIDs {
			db.Session(&gorm.Session{NewDB: true}).Delete(&Questionnaires{}, id)
		}
	})

	type args struct {
		resTimeLimit null.Time
	}
	type expect struct {
		isErr bool
		err   error
	}
	type test struct {
		description string
		args
		expect
	}

	testCases := []test{
		{
			description: "set limit to now",
			args: args{
				resTimeLimit: null.NewTime(time.Now(), true),
			},
		},
		{
			description: "clear limit (null)",
			args: args{
				resTimeLimit: null.NewTime(time.Time{}, false),
			},
		},
	}

	for _, testCase := range testCases {
		ctx := context.Background()

		// seed with a limit in the past so that updating to any new value is a real change
		initialLimit := null.NewTime(time.Now().Add(-24*time.Hour), true)
		questionnaire := Questionnaires{
			Title:        "UpdateQuestionnaireLimitTest",
			Description:  "test",
			ResTimeLimit: initialLimit,
			ResSharedTo:  "public",
			IsPublished:  true,
		}
		err := db.
			Session(&gorm.Session{NewDB: true}).
			Create(&questionnaire).Error
		if err != nil {
			t.Errorf("failed to create questionnaire(%s): %v", testCase.description, err)
			continue
		}
		createdIDs = append(createdIDs, questionnaire.ID)

		err = questionnaireImpl.UpdateQuestionnaireLimit(ctx, questionnaire.ID, testCase.args.resTimeLimit)

		if !testCase.expect.isErr {
			assertion.NoError(err, testCase.description, "no error")
		} else if testCase.expect.err != nil {
			assertion.Equal(true, errors.Is(err, testCase.expect.err), testCase.description, "errorIs")
		} else {
			assertion.Error(err, testCase.description, "any error")
		}
		if err != nil {
			continue
		}

		var updated Questionnaires
		err = db.
			Session(&gorm.Session{NewDB: true}).
			Where("id = ?", questionnaire.ID).
			First(&updated).Error
		if err != nil {
			t.Errorf("failed to fetch updated questionnaire(%s): %v", testCase.description, err)
			continue
		}

		assertion.Equal(testCase.args.resTimeLimit.Valid, updated.ResTimeLimit.Valid, testCase.description, "limit valid")
		if testCase.args.resTimeLimit.Valid {
			assertion.WithinDuration(testCase.args.resTimeLimit.Time, updated.ResTimeLimit.Time, 2*time.Second, testCase.description, "limit time")
		}
	}

	// invalid questionnaire ID
	invalidQuestionnaireID := 1000
	for {
		err := db.
			Session(&gorm.Session{NewDB: true}).
			Where("id = ?", invalidQuestionnaireID).
			First(&Questionnaires{}).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			break
		}
		if err != nil {
			t.Errorf("failed to get questionnaire(make invalid questionnaireID): %v", err)
			break
		}
		invalidQuestionnaireID *= 10
	}

	ctx := context.Background()
	err := questionnaireImpl.UpdateQuestionnaireLimit(ctx, invalidQuestionnaireID, null.NewTime(time.Now(), true))
	if !errors.Is(err, ErrNoRecordUpdated) {
		if err == nil {
			t.Errorf("succeeded with invalid questionnaireID")
		} else {
			t.Errorf("unexpected error with invalid questionnaireID: %v", err)
		}
	}
}

func deleteQuestionnaireTest(t *testing.T) {
	t.Helper()

	assertion := assert.New(t)

	type args struct {
		title                    string
		description              string
		resTimeLimit             null.Time
		resSharedTo              string
		isPublished              bool
		isAnonymous              bool
		isDuplicateAnswerAllowed bool
	}
	type expect struct {
		isErr bool
		err   error
	}
	type test struct {
		args
		expect
	}

	testCases := []test{
		{
			args: args{
				title:        "第1回集会らん☆ぷろ募集アンケート",
				description:  "第1回集会らん☆ぷろ参加者募集",
				resTimeLimit: null.NewTime(time.Time{}, false),
				resSharedTo:  "public",
				isPublished:  true,
				isAnonymous:  false,
			},
		},
	}

	for _, testCase := range testCases {
		ctx := context.Background()

		questionnaire := Questionnaires{
			Title:                    testCase.args.title,
			Description:              testCase.args.description,
			ResTimeLimit:             testCase.args.resTimeLimit,
			ResSharedTo:              testCase.args.resSharedTo,
			IsPublished:              testCase.isPublished,
			IsAnonymous:              testCase.args.isAnonymous,
			IsDuplicateAnswerAllowed: testCase.args.isDuplicateAnswerAllowed,
		}
		err := db.
			Session(&gorm.Session{NewDB: true}).
			Create(&questionnaire).Error
		if err != nil {
			t.Errorf("failed to create questionnaire(%s): %v", testCase.description, err)
		}

		questionnaireID := questionnaire.ID
		err = questionnaireImpl.DeleteQuestionnaire(ctx, questionnaireID)

		if !testCase.expect.isErr {
			assertion.NoError(err, testCase.description, "no error")
		} else if testCase.expect.err != nil {
			assertion.Equal(testCase.expect.err, err, testCase.description, "error")
		}
		if err != nil {
			continue
		}

		questionnaire = Questionnaires{}
		err = db.
			Session(&gorm.Session{NewDB: true}).
			Unscoped().
			Where("id = ?", questionnaireID).
			Find(&questionnaire).Error
		if err != nil {
			t.Errorf("failed to get questionnaire(%s): %v", testCase.description, err)
		}

		assertion.True(questionnaire.DeletedAt.Valid, testCase.description, "id")
		assertion.WithinDuration(time.Now(), questionnaire.DeletedAt.Time, 2*time.Second)
	}

	invalidQuestionnaireID := 1000
	for {
		err := db.
			Session(&gorm.Session{NewDB: true}).
			Where("id = ?", invalidQuestionnaireID).
			First(&Questionnaires{}).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			break
		}
		if err != nil {
			t.Errorf("failed to get questionnaire(make invalid questionnaireID): %v", err)
			break
		}

		invalidQuestionnaireID *= 10
	}

	ctx := context.Background()

	err := questionnaireImpl.DeleteQuestionnaire(ctx, invalidQuestionnaireID)
	if !errors.Is(err, ErrNoRecordDeleted) {
		if err == nil {
			t.Errorf("Succeeded with invalid questionnaireID")
		} else {
			t.Errorf("failed to update questionnaire(invalid questionnireID): %v", err)
		}
	}
}

func getQuestionnairesTest(t *testing.T) {
	t.Helper()

	assertion := assert.New(t)

	sortFuncMap := map[usecase.QuestionnaireSort]func(questionnaires []QuestionnaireInfo) func(i, j int) bool{
		usecase.QuestionnaireCreatedAtAsc: func(questionnaires []QuestionnaireInfo) func(i, j int) bool {
			return func(i, j int) bool {
				return questionnaires[i].CreatedAt.Before(questionnaires[j].CreatedAt) || (questionnaires[i].CreatedAt.Equal(questionnaires[j].CreatedAt) && questionnaires[i].ID > questionnaires[j].ID)
			}
		},
		usecase.QuestionnaireCreatedAtDesc: func(questionnaires []QuestionnaireInfo) func(i, j int) bool {
			return func(i, j int) bool {
				return questionnaires[i].CreatedAt.After(questionnaires[j].CreatedAt) || (questionnaires[i].CreatedAt.Equal(questionnaires[j].CreatedAt) && questionnaires[i].ID > questionnaires[j].ID)
			}
		},
		usecase.QuestionnaireTitleAsc: func(questionnaires []QuestionnaireInfo) func(i, j int) bool {
			return func(i, j int) bool {
				return questionnaires[i].Title < questionnaires[j].Title || (questionnaires[i].Title == questionnaires[j].Title && questionnaires[i].ID > questionnaires[j].ID)
			}
		},
		usecase.QuestionnaireTitleDesc: func(questionnaires []QuestionnaireInfo) func(i, j int) bool {
			return func(i, j int) bool {
				return questionnaires[i].Title > questionnaires[j].Title || (questionnaires[i].Title == questionnaires[j].Title && questionnaires[i].ID > questionnaires[j].ID)
			}
		},
		usecase.QuestionnaireModifiedAtAsc: func(questionnaires []QuestionnaireInfo) func(i, j int) bool {
			return func(i, j int) bool {
				return questionnaires[i].ModifiedAt.Before(questionnaires[j].ModifiedAt) || (questionnaires[i].ModifiedAt.Equal(questionnaires[j].ModifiedAt) && questionnaires[i].ID > questionnaires[j].ID)
			}
		},
		usecase.QuestionnaireModifiedAtDesc: func(questionnaires []QuestionnaireInfo) func(i, j int) bool {
			return func(i, j int) bool {
				return questionnaires[i].ModifiedAt.After(questionnaires[j].ModifiedAt) || (questionnaires[i].ModifiedAt.Equal(questionnaires[j].ModifiedAt) && questionnaires[i].ID > questionnaires[j].ID)
			}
		},
		usecase.QuestionnaireSortDefault: func(questionnaires []QuestionnaireInfo) func(i, j int) bool {
			return func(i, j int) bool {
				return questionnaires[i].ID > questionnaires[j].ID
			}
		},
	}

	type args struct {
		userID                string
		sort                  usecase.QuestionnaireSort
		search                string
		pageNum               int
		onlyTargetingMe       bool
		onlyAdministratedByMe bool
		countOnly             bool
	}
	type expect struct {
		isErr      bool
		err        error
		isCheckLen bool
		length     int
	}
	type test struct {
		description string
		args
		expect
	}

	testCases := []test{
		{
			description: "userID:valid, sort:no, search:no, page:1, onlytargetted",
			args: args{
				userID:                questionnairesTestUserID,
				sort:                  usecase.QuestionnaireSortDefault,
				search:                "",
				pageNum:               1,
				onlyTargetingMe:       false,
				onlyAdministratedByMe: true,
			},
		},
		{
			description: "userID:valid, sort:no, search:no, page:1, onlytargetted, onlyadministrated",
			args: args{
				userID:                questionnairesTestUserID,
				sort:                  usecase.QuestionnaireSortDefault,
				search:                "",
				pageNum:               1,
				onlyTargetingMe:       true,
				onlyAdministratedByMe: true,
			},
		},
		{
			description: "userID:valid, sort:no, search:no, page:1",
			args: args{
				userID:                questionnairesTestUserID,
				sort:                  usecase.QuestionnaireSortDefault,
				search:                "",
				pageNum:               1,
				onlyTargetingMe:       false,
				onlyAdministratedByMe: false,
			},
		},
		{
			description: "userID:valid, sort:no, search:no, page:1, onlytargetted",
			args: args{
				userID:                questionnairesTestUserID,
				sort:                  usecase.QuestionnaireSortDefault,
				search:                "",
				pageNum:               1,
				onlyTargetingMe:       true,
				onlyAdministratedByMe: false,
			},
		},
		{
			description: "userID:valid, sort:created_at, search:no, page:1, onlyadministrated",
			args: args{
				userID:                questionnairesTestUserID,
				sort:                  usecase.QuestionnaireCreatedAtAsc,
				search:                "",
				pageNum:               1,
				onlyTargetingMe:       false,
				onlyAdministratedByMe: true,
			},
		},
		{
			description: "userID:valid, sort:created_at, search:no, page:1",
			args: args{
				userID:                questionnairesTestUserID,
				sort:                  usecase.QuestionnaireCreatedAtAsc,
				search:                "",
				pageNum:               1,
				onlyTargetingMe:       false,
				onlyAdministratedByMe: false,
			},
		},
		{
			description: "userID:valid, sort:-created_at, search:no, page:1",
			args: args{
				userID:                questionnairesTestUserID,
				sort:                  usecase.QuestionnaireCreatedAtDesc,
				search:                "",
				pageNum:               1,
				onlyTargetingMe:       false,
				onlyAdministratedByMe: false,
			},
		},
		{
			description: "userID:valid, sort:title, search:no, page:1",
			args: args{
				userID:                questionnairesTestUserID,
				sort:                  usecase.QuestionnaireTitleAsc,
				search:                "",
				pageNum:               1,
				onlyTargetingMe:       false,
				onlyAdministratedByMe: false,
			},
		},
		{
			description: "userID:valid, sort:-title, search:no, page:1",
			args: args{
				userID:                questionnairesTestUserID,
				sort:                  usecase.QuestionnaireTitleDesc,
				search:                "",
				pageNum:               1,
				onlyTargetingMe:       false,
				onlyAdministratedByMe: false,
			},
		},
		{
			description: "userID:valid, sort:modified_at, search:no, page:1",
			args: args{
				userID:                questionnairesTestUserID,
				sort:                  usecase.QuestionnaireModifiedAtAsc,
				search:                "",
				pageNum:               1,
				onlyTargetingMe:       false,
				onlyAdministratedByMe: false,
			},
		},
		{
			description: "userID:valid, sort:-modified_at, search:no, page:1",
			args: args{
				userID:                questionnairesTestUserID,
				sort:                  usecase.QuestionnaireModifiedAtDesc,
				search:                "",
				pageNum:               1,
				onlyTargetingMe:       false,
				onlyAdministratedByMe: false,
			},
		},
		{
			description: "userID:valid, sort:no, search:GetQuestionnaireTest$, page:1",
			args: args{
				userID:                questionnairesTestUserID,
				sort:                  usecase.QuestionnaireSortDefault,
				search:                "GetQuestionnaireTest$",
				pageNum:               1,
				onlyTargetingMe:       false,
				onlyAdministratedByMe: false,
			},
			expect: expect{
				isCheckLen: true,
				length:     4,
			},
		},
		{
			description: "userID:valid, sort:no, search:GetQuestionnaireTest$, page:1, onlyadministrated",
			args: args{
				userID:                questionnairesTestUserID,
				sort:                  usecase.QuestionnaireSortDefault,
				search:                "GetQuestionnaireTest$",
				pageNum:               1,
				onlyTargetingMe:       false,
				onlyAdministratedByMe: true,
			},
			expect: expect{
				isCheckLen: true,
				length:     2,
			},
		},
		{
			description: "userID:valid, sort:no, search:no, page:2",
			args: args{
				userID:                questionnairesTestUserID,
				sort:                  usecase.QuestionnaireSortDefault,
				search:                "",
				pageNum:               2,
				onlyTargetingMe:       false,
				onlyAdministratedByMe: false,
			},
		},
		{
			description: "too large page",
			args: args{
				userID:                questionnairesTestUserID,
				sort:                  usecase.QuestionnaireSortDefault,
				search:                "",
				pageNum:               100000,
				onlyTargetingMe:       false,
				onlyAdministratedByMe: false,
			},
			expect: expect{
				isErr: true,
				err:   ErrTooLargePageNum,
			},
		},
		{
			description: "count only ignores page",
			args: args{
				userID:                questionnairesTestUserID,
				sort:                  usecase.QuestionnaireSortDefault,
				search:                "",
				pageNum:               100000,
				onlyTargetingMe:       false,
				onlyAdministratedByMe: false,
				countOnly:             true,
			},
		},
		{
			description: "userID:valid, sort:no, search:notFoundQuestionnaire, page:1",
			args: args{
				userID:                questionnairesTestUserID,
				sort:                  usecase.QuestionnaireSortDefault,
				search:                "notFoundQuestionnaire",
				pageNum:               1,
				onlyTargetingMe:       false,
				onlyAdministratedByMe: false,
			},
			expect: expect{
				isCheckLen: true,
				length:     0,
			},
		},
		{
			description: "userID:valid, sort:invalid, search:no, page:1",
			args: args{
				userID:                questionnairesTestUserID,
				sort:                  usecase.QuestionnaireSort(255),
				search:                "",
				pageNum:               1,
				onlyTargetingMe:       false,
				onlyAdministratedByMe: false,
			},
			expect: expect{
				isErr: true,
				err:   ErrInvalidSortParam,
			},
		},
	}

	for _, testCase := range testCases {
		ctx := context.Background()

		page, err := questionnaireImpl.GetQuestionnaires(ctx, usecase.QuestionnaireSearch{ // IsDraft=nil: published only
			UserID:                testCase.args.userID,
			Sort:                  testCase.args.sort,
			Search:                testCase.args.search,
			PageNum:               testCase.args.pageNum,
			OnlyTargetingMe:       testCase.args.onlyTargetingMe,
			OnlyAdministratedByMe: testCase.args.onlyAdministratedByMe,
			CountOnly:             testCase.args.countOnly,
		})
		questionnaires, totalRecords, pageMax := page.Questionnaires, page.TotalRecords, page.PageMax

		if !testCase.expect.isErr {
			assertion.NoError(err, testCase.description, "no error")
		} else if testCase.expect.err != nil {
			if !errors.Is(err, testCase.expect.err) {
				t.Errorf("invalid error(%s): expected: %+v, actual: %+v", testCase.description, testCase.expect.err, err)
			}
		}
		if err != nil {
			continue
		}

		var questionnaireNum int64
		err = db.
			Session(&gorm.Session{NewDB: true}).
			Model(&Questionnaires{}).
			Where("deleted_at IS NULL AND is_published IS TRUE").
			Count(&questionnaireNum).Error
		if err != nil {
			t.Errorf("failed to count questionnaire(%s): %v", testCase.description, err)
		}

		actualQuestionnaireIDs := []int{}
		for _, questionnaire := range questionnaires {
			actualQuestionnaireIDs = append(actualQuestionnaireIDs, questionnaire.ID)
		}
		if testCase.args.onlyTargetingMe {
			for _, actualQuestionnaireID := range actualQuestionnaireIDs {
				assertion.Contains(userTargetMap[questionnairesTestUserID], actualQuestionnaireID, testCase.description, "contain(targetted)")
			}
		}
		if testCase.args.onlyAdministratedByMe {
			for _, actualQuestionnaireID := range actualQuestionnaireIDs {
				assertion.Contains(userAdministratorMap[questionnairesTestUserID], actualQuestionnaireID, testCase.description, "contain(administrated)")
			}
		}
		for _, deletedQuestionnaireID := range deletedQuestionnaireIDs {
			assertion.NotContains(actualQuestionnaireIDs, deletedQuestionnaireID, testCase.description, "not contain(deleted)")
		}

		for _, questionnaire := range questionnaires {
			assertion.Regexp(testCase.args.search, questionnaire.Title, testCase.description, "regexp")
		}

		if len(testCase.args.search) == 0 && !testCase.args.onlyTargetingMe && !testCase.args.onlyAdministratedByMe {
			assertion.Equal(int(questionnaireNum), totalRecords, testCase.description, "totalRecords")
			assertion.Equal((questionnaireNum+19)/20, int64(pageMax), testCase.description, "pageMax")
			if testCase.args.countOnly {
				assertion.Empty(questionnaires, testCase.description, "countOnly")
			} else {
				assertion.Len(questionnaires, int(math.Min(float64(questionnaireNum-20*(int64(testCase.pageNum)-1)), 20.0)), testCase.description, "page")
			}
		}

		if testCase.expect.isCheckLen {
			assertion.Len(questionnaires, testCase.expect.length, testCase.description, "length")
		}

		copyQuestionnaires := make([]QuestionnaireInfo, len(questionnaires))
		copy(copyQuestionnaires, questionnaires)
		sort.Slice(copyQuestionnaires, sortFuncMap[testCase.args.sort](copyQuestionnaires))
		expectQuestionnaireIDs := make([]int, 0, len(copyQuestionnaires))
		for _, questionnaire := range copyQuestionnaires {
			expectQuestionnaireIDs = append(expectQuestionnaireIDs, questionnaire.ID)
		}
		assertion.Equal(expectQuestionnaireIDs, actualQuestionnaireIDs, testCase.description, "sort")
	}
}

func getAdminQuestionnairesTest(t *testing.T) {
	t.Helper()
	t.Parallel()

	assertion := assert.New(t)

	type args struct {
		userID string
	}
	type expect struct {
		isCheckLen bool
		length     int
		isErr      bool
		err        error
	}
	type test struct {
		description string
		args
		expect
	}

	testCases := []test{
		{
			description: "user:valid",
			args: args{
				userID: questionnairesTestUserID,
			},
		},
		{
			description: "empty response",
			args: args{
				userID: invalidQuestionnairesTestUserID,
			},
			expect: expect{
				isCheckLen: true,
				length:     0,
			},
		},
	}

	for _, testCase := range testCases {
		ctx := context.Background()

		questionnaires, err := questionnaireImpl.GetAdminQuestionnaires(ctx, testCase.userID)

		if !testCase.expect.isErr {
			assertion.NoError(err, testCase.description, "no error")
		} else if testCase.expect.err != nil {
			if !errors.Is(err, testCase.expect.err) {
				t.Errorf("invalid error(%s): expected: %+v, actual: %+v", testCase.description, testCase.expect.err, err)
			}
		}
		if err != nil {
			continue
		}

		actualQuestionnaireIDs := make([]int, 0, len(questionnaires))
		actualIDQuestionnaireMap := make(map[int]Questionnaires, len(questionnaires))
		for _, questionnaire := range questionnaires {
			actualQuestionnaireIDs = append(actualQuestionnaireIDs, questionnaire.ID)
			actualIDQuestionnaireMap[questionnaire.ID] = questionnaire
		}

		if testCase.expect.isCheckLen {
			assertion.Len(questionnaires, testCase.expect.length, testCase.description, "length")
		}

		assertion.Subset(userAdministratorMap[testCase.args.userID], actualQuestionnaireIDs, testCase.description, "administrate")

		expectQuestionnaires := []Questionnaires{}
		err = db.
			Session(&gorm.Session{NewDB: true}).
			Where("id IN (?)", actualQuestionnaireIDs).
			Find(&expectQuestionnaires).Error
		if err != nil {
			t.Errorf("failed to get questionnaires(%s): %v", testCase.description, err)
		}

		for _, expectQuestionnaire := range expectQuestionnaires {
			actualQuestionnaire := actualIDQuestionnaireMap[expectQuestionnaire.ID]

			assertion.Equal(expectQuestionnaire, actualQuestionnaire, testCase.description, "questionnaire")
		}
	}
}

func getQuestionnaireInfoTest(t *testing.T) {
	t.Helper()
	t.Parallel()

	assertion := assert.New(t)

	type args struct {
		questionnaireID int
	}
	type expect struct {
		questionnaire       Questionnaires
		targets             []string
		targetUsers         []string
		targetGroups        []uuid.UUID
		administrators      []string
		administratorUsers  []string
		administratorGroups []uuid.UUID
		respondents         []string
		isErr               bool
		err                 error
	}
	type test struct {
		description string
		args
		expect
	}

	invalidQuestionnaireID := 1000
	for {
		err := db.
			Session(&gorm.Session{NewDB: true}).
			Where("id = ?", invalidQuestionnaireID).
			First(&Questionnaires{}).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			break
		}
		if err != nil {
			t.Errorf("failed to get questionnaire(make invalid questionnaireID): %v", err)
			break
		}

		invalidQuestionnaireID *= 10
	}

	testCases := []test{
		{
			description: "respondents: no, targets: no, administrator: no",
			args: args{
				questionnaireID: datas[0].questionnaire.ID,
			},
			expect: expect{
				questionnaire:       *datas[0].questionnaire,
				targets:             []string{},
				targetUsers:         datas[0].targetUsers,
				targetGroups:        datas[0].targetGroups,
				administrators:      []string{},
				administratorUsers:  datas[0].administratorUsers,
				administratorGroups: datas[0].administratorGroups,
				respondents:         []string{},
			},
		},
		{
			description: "respondents: no, targets: valid, administrator: no",
			args: args{
				questionnaireID: datas[1].questionnaire.ID,
			},
			expect: expect{
				questionnaire:       *datas[1].questionnaire,
				targets:             []string{questionnairesTestUserID},
				targetUsers:         datas[1].targetUsers,
				targetGroups:        datas[1].targetGroups,
				administrators:      []string{},
				administratorUsers:  datas[1].administratorUsers,
				administratorGroups: datas[1].administratorGroups,
				respondents:         []string{},
			},
		},
		{
			description: "respondents: no, targets: no, administrator: valid",
			args: args{
				questionnaireID: datas[2].questionnaire.ID,
			},
			expect: expect{
				questionnaire:       *datas[2].questionnaire,
				targets:             []string{},
				targetUsers:         datas[2].targetUsers,
				targetGroups:        datas[2].targetGroups,
				administrators:      []string{questionnairesTestUserID},
				administratorUsers:  datas[2].administratorUsers,
				administratorGroups: datas[2].administratorGroups,
				respondents:         []string{},
			},
		},
		{
			description: "respondents: submitted, targets: no, administrator: no",
			args: args{
				questionnaireID: datas[3].questionnaire.ID,
			},
			expect: expect{
				questionnaire:       *datas[3].questionnaire,
				targets:             []string{},
				targetUsers:         datas[3].targetUsers,
				targetGroups:        datas[3].targetGroups,
				administrators:      []string{},
				administratorUsers:  datas[3].administratorUsers,
				administratorGroups: datas[3].administratorGroups,
				respondents:         []string{questionnairesTestUserID},
			},
		},
		{
			description: "respondents: saved, targets: no, administrator: no",
			args: args{
				questionnaireID: datas[4].questionnaire.ID,
			},
			expect: expect{
				questionnaire:       *datas[4].questionnaire,
				targets:             []string{},
				targetUsers:         datas[4].targetUsers,
				targetGroups:        datas[4].targetGroups,
				administrators:      []string{},
				administratorUsers:  datas[4].administratorUsers,
				administratorGroups: datas[4].administratorGroups,
				respondents:         []string{},
			},
		},
		{
			description: "questionnaireID: invalid",
			args: args{
				questionnaireID: invalidQuestionnaireID,
			},
			expect: expect{
				isErr: true,
				err:   ErrRecordNotFound,
			},
		},
	}

	for _, testCase := range testCases {
		ctx := context.Background()

		actualDetail, err := questionnaireImpl.GetQuestionnaireInfo(ctx, testCase.questionnaireID)

		if !testCase.expect.isErr {
			assertion.NoError(err, testCase.description, "no error")
		} else if testCase.expect.err != nil {
			if !errors.Is(err, testCase.expect.err) {
				t.Errorf("invalid error(%s): expected: %+v, actual: %+v", testCase.description, testCase.expect.err, err)
			}
		}
		if err != nil {
			continue
		}
		actualQuestionnaire := actualDetail.Questionnaire
		actualTargets, actualTargetUsers, actualTargetGroups := actualDetail.Targets.All, actualDetail.Targets.Users, actualDetail.Targets.Groups
		actualAdministrators, actualAdministratorUsers, actualAdministratorGroups := actualDetail.Administrators.All, actualDetail.Administrators.Users, actualDetail.Administrators.Groups
		actualRespondents := actualDetail.Respondents

		assertion.Equal(testCase.expect.questionnaire.ID, actualQuestionnaire.ID, testCase.description, "questionnaire(ID)")
		assertion.Equal(testCase.expect.questionnaire.Title, actualQuestionnaire.Title, testCase.description, "questionnaire(Title)")
		assertion.Equal(testCase.expect.questionnaire.Description, actualQuestionnaire.Description, testCase.description, "questionnaire(Description)")
		assertion.Equal(testCase.expect.questionnaire.ResSharedTo, actualQuestionnaire.ResSharedTo, testCase.description, "questionnaire(ResSharedTo)")
		assertion.Equal(testCase.expect.questionnaire.IsPublished, actualQuestionnaire.IsPublished, testCase.description, "questionnaire(IsPublished)")
		assertion.Equal(testCase.expect.questionnaire.IsDuplicateAnswerAllowed, actualQuestionnaire.IsDuplicateAnswerAllowed, testCase.description, "questionnaire(IsDuplicateAnswerAllowed)")
		assertion.WithinDuration(testCase.expect.questionnaire.ResTimeLimit.ValueOrZero(), actualQuestionnaire.ResTimeLimit.ValueOrZero(), 2*time.Second, testCase.description, "questionnaire(ResTimeLimit)")
		assertion.WithinDuration(testCase.expect.questionnaire.CreatedAt, actualQuestionnaire.CreatedAt, 2*time.Second, testCase.description, "questionnaire(CreatedAt)")
		assertion.WithinDuration(testCase.expect.questionnaire.ModifiedAt, actualQuestionnaire.ModifiedAt, 2*time.Second, testCase.description, "questionnaire(ModifiedAt)")
		assertion.WithinDuration(testCase.expect.questionnaire.DeletedAt.Time, actualQuestionnaire.DeletedAt.Time, 2*time.Second, testCase.description, "questionnaire(DeletedAt)")

		sort.Slice(testCase.targets, func(i, j int) bool { return testCase.targets[i] < testCase.targets[j] })
		sort.Slice(actualTargets, func(i, j int) bool { return actualTargets[i] < actualTargets[j] })
		assertion.Equal(testCase.targets, actualTargets, testCase.description, "targets")

		sort.Slice(testCase.targetUsers, func(i, j int) bool { return testCase.targetUsers[i] < testCase.targetUsers[j] })
		sort.Slice(actualTargetUsers, func(i, j int) bool { return actualTargetUsers[i] < actualTargetUsers[j] })
		assertion.Equal(testCase.targetUsers, actualTargetUsers, testCase.description, "target users")

		sort.Slice(testCase.targetGroups, func(i, j int) bool { return testCase.targetGroups[i].String() < testCase.targetGroups[j].String() })
		sort.Slice(actualTargetGroups, func(i, j int) bool { return actualTargetGroups[i].String() < actualTargetGroups[j].String() })
		assertion.Equal(testCase.targetGroups, actualTargetGroups, testCase.description, "target groups")

		sort.Slice(testCase.administrators, func(i, j int) bool { return testCase.administrators[i] < testCase.administrators[j] })
		sort.Slice(actualAdministrators, func(i, j int) bool { return actualAdministrators[i] < actualAdministrators[j] })
		assertion.Equal(testCase.administrators, actualAdministrators, testCase.description, "administrators")

		sort.Slice(testCase.administratorUsers, func(i, j int) bool { return testCase.administratorUsers[i] < testCase.administratorUsers[j] })
		sort.Slice(actualAdministratorUsers, func(i, j int) bool { return actualAdministratorUsers[i] < actualAdministratorUsers[j] })
		assertion.Equal(testCase.administratorUsers, actualAdministratorUsers, testCase.description, "administrator users")

		sort.Slice(testCase.administratorGroups, func(i, j int) bool {
			return testCase.administratorGroups[i].String() < testCase.administratorGroups[j].String()
		})
		sort.Slice(actualAdministratorGroups, func(i, j int) bool {
			return actualAdministratorGroups[i].String() < actualAdministratorGroups[j].String()
		})
		assertion.Equal(testCase.administratorGroups, actualAdministratorGroups, testCase.description, "administrator groups")

		sort.Slice(testCase.respondents, func(i, j int) bool { return testCase.respondents[i] < testCase.respondents[j] })
		sort.Slice(actualRespondents, func(i, j int) bool { return actualRespondents[i] < actualRespondents[j] })
		assertion.Equal(testCase.respondents, actualRespondents, testCase.description, "respondents")
	}
}

func getTargettedQuestionnairesTest(t *testing.T) {
	t.Helper()
	t.Parallel()

	assertion := assert.New(t)

	sortFuncMap := map[usecase.QuestionnaireSort]func(questionnaires []TargettedQuestionnaire) func(i, j int) bool{
		usecase.QuestionnaireCreatedAtAsc: func(questionnaires []TargettedQuestionnaire) func(i, j int) bool {
			return func(i, j int) bool {
				return questionnaires[i].CreatedAt.Before(questionnaires[j].CreatedAt) || (questionnaires[i].CreatedAt.Equal(questionnaires[j].CreatedAt) && questionnaires[i].ID > questionnaires[j].ID)
			}
		},
		usecase.QuestionnaireCreatedAtDesc: func(questionnaires []TargettedQuestionnaire) func(i, j int) bool {
			return func(i, j int) bool {
				return questionnaires[i].CreatedAt.After(questionnaires[j].CreatedAt) || (questionnaires[i].CreatedAt.Equal(questionnaires[j].CreatedAt) && questionnaires[i].ID > questionnaires[j].ID)
			}
		},
		usecase.QuestionnaireTitleAsc: func(questionnaires []TargettedQuestionnaire) func(i, j int) bool {
			return func(i, j int) bool {
				return questionnaires[i].Title < questionnaires[j].Title || (questionnaires[i].Title == questionnaires[j].Title && questionnaires[i].ID > questionnaires[j].ID)
			}
		},
		usecase.QuestionnaireTitleDesc: func(questionnaires []TargettedQuestionnaire) func(i, j int) bool {
			return func(i, j int) bool {
				return questionnaires[i].Title > questionnaires[j].Title || (questionnaires[i].Title == questionnaires[j].Title && questionnaires[i].ID > questionnaires[j].ID)
			}
		},
		usecase.QuestionnaireModifiedAtAsc: func(questionnaires []TargettedQuestionnaire) func(i, j int) bool {
			return func(i, j int) bool {
				return questionnaires[i].ModifiedAt.Before(questionnaires[j].ModifiedAt) || (questionnaires[i].ModifiedAt.Equal(questionnaires[j].ModifiedAt) && questionnaires[i].ID > questionnaires[j].ID)
			}
		},
		usecase.QuestionnaireModifiedAtDesc: func(questionnaires []TargettedQuestionnaire) func(i, j int) bool {
			return func(i, j int) bool {
				return questionnaires[i].ModifiedAt.After(questionnaires[j].ModifiedAt) || (questionnaires[i].ModifiedAt.Equal(questionnaires[j].ModifiedAt) && questionnaires[i].ID > questionnaires[j].ID)
			}
		},
		usecase.QuestionnaireSortDefault: func(questionnaires []TargettedQuestionnaire) func(i, j int) bool {
			return func(i, j int) bool {
				return questionnaires[i].ID > questionnaires[j].ID
			}
		},
	}

	type args struct {
		userID   string
		answered string
		sort     usecase.QuestionnaireSort
	}
	type expect struct {
		isErr bool
		err   error
	}
	type test struct {
		description string
		args
		expect
	}
	testCases := []test{
		{
			description: "userID: valid, answered: no, sort: no",
			args: args{
				userID: questionnairesTestUserID,
			},
		},
		{
			description: "userID: valid, answered: answered, sort: no",
			args: args{
				userID:   questionnairesTestUserID,
				answered: "answered",
			},
		},
		{
			description: "userID: valid, answered: unanswered, sort: no",
			args: args{
				userID:   questionnairesTestUserID,
				answered: "unanswered",
			},
		},
		{
			description: "userID: valid, answered: no, sort: created_at",
			args: args{
				userID: questionnairesTestUserID,
				sort:   usecase.QuestionnaireCreatedAtAsc,
			},
		},
		{
			description: "userID: valid, answered: no, sort: -created_at",
			args: args{
				userID: questionnairesTestUserID,
				sort:   usecase.QuestionnaireCreatedAtDesc,
			},
		},
		{
			description: "userID: valid, answered: no, sort: title",
			args: args{
				userID: questionnairesTestUserID,
				sort:   usecase.QuestionnaireTitleAsc,
			},
		},
		{
			description: "userID: valid, answered: no, sort: -title",
			args: args{
				userID: questionnairesTestUserID,
				sort:   usecase.QuestionnaireTitleDesc,
			},
		},
		{
			description: "userID: valid, answered: no, sort: modified_at",
			args: args{
				userID: questionnairesTestUserID,
				sort:   usecase.QuestionnaireModifiedAtAsc,
			},
		},
		{
			description: "userID: valid, answered: no, sort: -modified_at",
			args: args{
				userID: questionnairesTestUserID,
				sort:   usecase.QuestionnaireModifiedAtDesc,
			},
		},
		{
			description: "userID: valid, answered: invalid, sort: no",
			args: args{
				userID:   questionnairesTestUserID,
				answered: "invalidAnswered",
			},
			expect: expect{
				isErr: true,
				err:   ErrInvalidAnsweredParam,
			},
		},
		{
			description: "userID: valid, answered: no, sort: invalid",
			args: args{
				userID: questionnairesTestUserID,
				sort:   usecase.QuestionnaireSort(255),
			},
			expect: expect{
				isErr: true,
				err:   ErrInvalidSortParam,
			},
		},
	}

	for _, testCase := range testCases {
		ctx := context.Background()

		questionnaires, err := questionnaireImpl.GetTargettedQuestionnaires(ctx, testCase.args.userID, testCase.args.answered, testCase.args.sort)

		if !testCase.expect.isErr {
			assertion.NoError(err, testCase.description, "no error")
		} else if testCase.expect.err != nil {
			if !errors.Is(err, testCase.expect.err) {
				t.Errorf("invalid error(%s): expected: %+v, actual: %+v", testCase.description, testCase.expect.err, err)
			}
		}
		if err != nil {
			continue
		}

		actualQuestionnaireIDs := []int{}
		for _, questionnaire := range questionnaires {
			actualQuestionnaireIDs = append(actualQuestionnaireIDs, questionnaire.ID)
		}
		assertion.Subset(userTargetMap[questionnairesTestUserID], actualQuestionnaireIDs, testCase.description, "contain(targetted)")
		for _, deletedQuestionnaireID := range deletedQuestionnaireIDs {
			assertion.NotContains(actualQuestionnaireIDs, deletedQuestionnaireID, testCase.description, "not contain(deleted)")
		}
		for _, deletedQuestionnaireID := range deletedQuestionnaireIDs {
			assertion.NotContains(actualQuestionnaireIDs, deletedQuestionnaireID, testCase.description, "not contain(deleted)")
		}

		switch testCase.args.answered {
		case "answered":
			for _, questionnaire := range questionnaires {
				assertion.True(questionnaire.RespondedAt.Valid, testCase.description, "answered")
			}
			assertion.Subset(userRespondentMap[questionnairesTestUserID], actualQuestionnaireIDs, testCase.description, "contain(responded)")
		case "unanswered":
			for _, questionnaire := range questionnaires {
				assertion.True(!questionnaire.RespondedAt.Valid, testCase.description, "unanswered")
			}
			for _, respondedQuestionnaireID := range userRespondentMap[questionnairesTestUserID] {
				assertion.NotContains(actualQuestionnaireIDs, respondedQuestionnaireID, testCase.description, "not contain(deleted)")
			}
		}

		copyQuestionnaires := make([]TargettedQuestionnaire, len(questionnaires))
		copy(copyQuestionnaires, questionnaires)
		sort.Slice(copyQuestionnaires, sortFuncMap[testCase.args.sort](copyQuestionnaires))
		expectQuestionnaireIDs := []int{}
		for _, questionnaire := range copyQuestionnaires {
			expectQuestionnaireIDs = append(expectQuestionnaireIDs, questionnaire.ID)
		}
		assertion.Equal(expectQuestionnaireIDs, actualQuestionnaireIDs, testCase.description, "sort")
	}
}

func getQuestionnaireLimitTest(t *testing.T) {
	t.Helper()
	t.Parallel()

	assertion := assert.New(t)

	invalidQuestionnaireID := 1000
	for {
		err := db.
			Session(&gorm.Session{NewDB: true}).
			Where("id = ?", invalidQuestionnaireID).
			First(&Questionnaires{}).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			break
		}
		if err != nil {
			t.Errorf("failed to get questionnaire(make invalid questionnaireID): %v", err)
			break
		}

		invalidQuestionnaireID *= 10
	}

	type args struct {
		questionnaireID int
	}
	type expect struct {
		limit null.Time
		isErr bool
		err   error
	}
	type test struct {
		description string
		args
		expect
	}
	testCases := []test{
		{
			description: "limit: not null",
			args: args{
				questionnaireID: datas[0].questionnaire.ID,
			},
			expect: expect{
				limit: datas[0].questionnaire.ResTimeLimit,
			},
		},
		{
			description: "limit: null",
			args: args{
				questionnaireID: datas[1].questionnaire.ID,
			},
			expect: expect{
				limit: datas[1].questionnaire.ResTimeLimit,
			},
		},
		{
			description: "questionnaireID: invalid",
			args: args{
				questionnaireID: invalidQuestionnaireID,
			},
			expect: expect{
				isErr: true,
				err:   ErrRecordNotFound,
			},
		},
	}

	for _, testCase := range testCases {
		ctx := context.Background()

		actualLimit, err := questionnaireImpl.GetQuestionnaireLimit(ctx, testCase.args.questionnaireID)

		if !testCase.expect.isErr {
			assertion.NoError(err, testCase.description, "no error")
		} else if testCase.expect.err != nil {
			if !errors.Is(err, testCase.expect.err) {
				t.Errorf("invalid error(%s): expected: %+v, actual: %+v", testCase.description, testCase.expect.err, err)
			}
		}
		if err != nil {
			continue
		}

		assertion.WithinDuration(testCase.limit.ValueOrZero(), actualLimit.ValueOrZero(), 2*time.Second, testCase.description, "limit")
	}
}

func getQuestionnaireLimitByResponseIDTest(t *testing.T) {
	t.Helper()
	t.Parallel()

	assertion := assert.New(t)

	invalidResponseID := 1000
	for {
		err := db.
			Session(&gorm.Session{NewDB: true}).
			Where("response_id = ?", invalidResponseID).
			First(&Respondents{}).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			break
		}
		if err != nil {
			t.Errorf("failed to get response(make invalid responseID): %v", err)
			break
		}

		invalidResponseID *= 10
	}

	type args struct {
		responseID int
	}
	type expect struct {
		limit null.Time
		isErr bool
		err   error
	}
	type test struct {
		description string
		args
		expect
	}
	testCases := []test{
		{
			description: "回答が存在しないのでエラー",
			args: args{
				responseID: invalidResponseID,
			},
			expect: expect{
				isErr: true,
				err:   ErrRecordNotFound,
			},
		},
		{
			description: "limit: not null",
			args: args{
				responseID: datas[30].respondents[0].respondent.ResponseID,
			},
			expect: expect{
				limit: datas[30].questionnaire.ResTimeLimit,
			},
		},
		{
			description: "limit: null",
			args: args{
				responseID: datas[31].respondents[0].respondent.ResponseID,
			},
			expect: expect{
				limit: datas[31].questionnaire.ResTimeLimit,
			},
		},
	}

	for _, testCase := range testCases {
		ctx := context.Background()

		actualLimit, err := questionnaireImpl.GetQuestionnaireLimitByResponseID(ctx, testCase.args.responseID)

		if !testCase.expect.isErr {
			assertion.NoError(err, testCase.description, "no error")
		} else if testCase.expect.err != nil {
			if !errors.Is(err, testCase.expect.err) {
				t.Errorf("invalid error(%s): expected: %+v, actual: %+v", testCase.description, testCase.expect.err, err)
			}
		}
		if err != nil {
			continue
		}

		if testCase.expect.limit.Valid {
			assertion.WithinDuration(testCase.limit.ValueOrZero(), actualLimit.ValueOrZero(), 2*time.Second, testCase.description, "limit")
		} else {
			assertion.False(actualLimit.Valid, testCase.description, "limit null")
		}
	}
}

func getResponseReadPrivilegeInfoByResponseIDTest(t *testing.T) {
	t.Helper()
	t.Parallel()

	assertion := assert.New(t)

	invalidQuestionnaireID := 1000
	for {
		err := db.
			Session(&gorm.Session{NewDB: true}).
			Where("id = ?", invalidQuestionnaireID).
			First(&Questionnaires{}).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			break
		}
		if err != nil {
			t.Errorf("failed to get questionnaire(make invalid questionnaireID): %v", err)
			break
		}

		invalidQuestionnaireID *= 10
	}

	invalidResponseID := 1000
	for {
		err := db.
			Session(&gorm.Session{NewDB: true}).
			Where("response_id = ?", invalidResponseID).
			First(&Respondents{}).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			break
		}
		if err != nil {
			t.Errorf("failed to get response(make invalid responseID): %v", err)
			break
		}

		invalidResponseID *= 10
	}

	type args struct {
		userID     string
		responseID int
	}
	type expect struct {
		responseReadPrivilegeInfo *ResponseReadPrivilegeInfo
		isErr                     bool
		err                       error
	}
	type test struct {
		description string
		args
		expect
	}
	testCases := []test{
		{
			description: "回答が存在しないのでエラー",
			args: args{
				responseID: invalidResponseID,
				userID:     questionnairesTestUserID,
			},
			expect: expect{
				isErr: true,
				err:   ErrRecordNotFound,
			},
		},
		{
			description: "下書きの回答なのでエラー",
			args: args{
				responseID: datas[4].respondents[0].respondent.ResponseID,
				userID:     questionnairesTestUserID,
			},
			expect: expect{
				isErr: true,
				err:   ErrRecordNotFound,
			},
		},
		{
			description: "回答はあるが、管理者でも回答者でもない",
			args: args{
				responseID: datas[3].respondents[0].respondent.ResponseID,
				userID:     invalidQuestionnairesTestUserID,
			},
			expect: expect{
				responseReadPrivilegeInfo: &ResponseReadPrivilegeInfo{
					ResSharedTo:     datas[3].questionnaire.ResSharedTo,
					IsPublished:     datas[3].questionnaire.IsPublished,
					IsAdministrator: false,
					IsRespondent:    false,
				},
			},
		},
		{
			description: "回答はあり、管理者ではないが回答者ではある",
			args: args{
				responseID: datas[3].respondents[0].respondent.ResponseID,
				userID:     questionnairesTestUserID,
			},
			expect: expect{
				responseReadPrivilegeInfo: &ResponseReadPrivilegeInfo{
					ResSharedTo:     datas[3].questionnaire.ResSharedTo,
					IsPublished:     datas[3].questionnaire.IsPublished,
					IsAdministrator: false,
					IsRespondent:    true,
				},
			},
		},
		{
			description: "回答はあり、管理者ではあるが回答者ではない",
			args: args{
				responseID: datas[28].respondents[0].respondent.ResponseID,
				userID:     questionnairesTestUserID2,
			},
			expect: expect{
				responseReadPrivilegeInfo: &ResponseReadPrivilegeInfo{
					ResSharedTo:     datas[28].questionnaire.ResSharedTo,
					IsPublished:     datas[28].questionnaire.IsPublished,
					IsAdministrator: true,
					IsRespondent:    false,
				},
			},
		},
		{
			description: "回答はあり、管理者かつ回答者ではある",
			args: args{
				responseID: datas[28].respondents[0].respondent.ResponseID,
				userID:     questionnairesTestUserID,
			},
			expect: expect{
				responseReadPrivilegeInfo: &ResponseReadPrivilegeInfo{
					ResSharedTo:     datas[28].questionnaire.ResSharedTo,
					IsPublished:     datas[28].questionnaire.IsPublished,
					IsAdministrator: true,
					IsRespondent:    true,
				},
			},
		},
		{
			description: "回答はあり、管理者でなく下書きの回答しかないため回答者ではない",
			args: args{
				responseID: datas[29].respondents[0].respondent.ResponseID,
				userID:     questionnairesTestUserID,
			},
			expect: expect{
				responseReadPrivilegeInfo: &ResponseReadPrivilegeInfo{
					ResSharedTo:     datas[29].questionnaire.ResSharedTo,
					IsPublished:     datas[29].questionnaire.IsPublished,
					IsAdministrator: false,
					IsRespondent:    false,
				},
			},
		},
	}

	for _, testCase := range testCases {
		ctx := context.Background()

		responseReadPrivilegeInfo, err := questionnaireImpl.GetResponseReadPrivilegeInfoByResponseID(ctx, testCase.args.userID, testCase.args.responseID)

		if testCase.expect.isErr {
			if testCase.expect.err == nil {
				assertion.Errorf(err, testCase.description, "no error")
			} else {
				if !errors.Is(err, testCase.expect.err) {
					t.Errorf("invalid error(%s): expected: %+v, actual: %+v", testCase.description, testCase.expect.err, err)
				}
			}
		}
		if err != nil {
			continue
		}

		assertion.Equal(testCase.expect.responseReadPrivilegeInfo, responseReadPrivilegeInfo, testCase.description, "responseReadPrivilegeInfo")
	}
}

func getResponseReadPrivilegeInfoByQuestionnaireIDTest(t *testing.T) {
	t.Helper()
	t.Parallel()

	assertion := assert.New(t)

	invalidQuestionnaireID := 1000
	for {
		err := db.
			Session(&gorm.Session{NewDB: true}).
			Where("id = ?", invalidQuestionnaireID).
			First(&Questionnaires{}).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			break
		}
		if err != nil {
			t.Errorf("failed to get questionnaire(make invalid questionnaireID): %v", err)
			break
		}

		invalidQuestionnaireID *= 10
	}

	type args struct {
		userID          string
		questionnaireID int
	}
	type expect struct {
		responseReadPrivilegeInfo *ResponseReadPrivilegeInfo
		isErr                     bool
		err                       error
	}
	type test struct {
		description string
		args
		expect
	}
	testCases := []test{
		{
			description: "存在しないquestionnaireID",
			args: args{
				questionnaireID: invalidQuestionnaireID,
				userID:          questionnairesTestUserID,
			},
			expect: expect{
				isErr: true,
				err:   ErrRecordNotFound,
			},
		},
		{
			description: "管理者でも回答者でもない",
			args: args{
				questionnaireID: datas[0].questionnaire.ID,
				userID:          questionnairesTestUserID,
			},
			expect: expect{
				responseReadPrivilegeInfo: &ResponseReadPrivilegeInfo{
					ResSharedTo:     datas[0].questionnaire.ResSharedTo,
					IsPublished:     datas[0].questionnaire.IsPublished,
					IsAdministrator: false,
					IsRespondent:    false,
				},
			},
		},
		{
			description: "管理者ではあるが回答者ではない",
			args: args{
				questionnaireID: datas[2].questionnaire.ID,
				userID:          questionnairesTestUserID,
			},
			expect: expect{
				responseReadPrivilegeInfo: &ResponseReadPrivilegeInfo{
					ResSharedTo:     datas[2].questionnaire.ResSharedTo,
					IsPublished:     datas[2].questionnaire.IsPublished,
					IsAdministrator: true,
					IsRespondent:    false,
				},
			},
		},
		{
			description: "管理者ではないが回答者ではある",
			args: args{
				questionnaireID: datas[3].questionnaire.ID,
				userID:          questionnairesTestUserID,
			},
			expect: expect{
				responseReadPrivilegeInfo: &ResponseReadPrivilegeInfo{
					ResSharedTo:     datas[3].questionnaire.ResSharedTo,
					IsPublished:     datas[3].questionnaire.IsPublished,
					IsAdministrator: false,
					IsRespondent:    true,
				},
			},
		},
		{
			description: "管理者でなく下書きの回答しかないため回答者ではない",
			args: args{
				questionnaireID: datas[4].questionnaire.ID,
				userID:          questionnairesTestUserID,
			},
			expect: expect{
				responseReadPrivilegeInfo: &ResponseReadPrivilegeInfo{
					ResSharedTo:     datas[4].questionnaire.ResSharedTo,
					IsPublished:     datas[4].questionnaire.IsPublished,
					IsAdministrator: false,
					IsRespondent:    false,
				},
			},
		},
		{
			description: "管理者かつ回答者ではある",
			args: args{
				questionnaireID: datas[28].questionnaire.ID,
				userID:          questionnairesTestUserID,
			},
			expect: expect{
				responseReadPrivilegeInfo: &ResponseReadPrivilegeInfo{
					ResSharedTo:     datas[28].questionnaire.ResSharedTo,
					IsPublished:     datas[28].questionnaire.IsPublished,
					IsAdministrator: true,
					IsRespondent:    true,
				},
			},
		},
	}

	for _, testCase := range testCases {
		ctx := context.Background()

		responseReadPrivilegeInfo, err := questionnaireImpl.GetResponseReadPrivilegeInfoByQuestionnaireID(ctx, testCase.args.userID, testCase.args.questionnaireID)

		if testCase.expect.isErr {
			if testCase.expect.err == nil {
				assertion.Errorf(err, testCase.description, "no error")
			} else {
				if !errors.Is(err, testCase.expect.err) {
					t.Errorf("invalid error(%s): expected: %+v, actual: %+v", testCase.description, testCase.expect.err, err)
				}
			}
		}
		if err != nil {
			continue
		}

		assertion.Equal(testCase.expect.responseReadPrivilegeInfo, responseReadPrivilegeInfo, testCase.description, "responseReadPrivilegeInfo")
	}
}

func TestSoftDeletedQuestionnairesExcludedFromRawQueries(t *testing.T) {
	ctx := context.Background()
	targetUser := "softDeleteRawQueryTargetUser"
	futureLimit := null.NewTime(time.Now().Add(24*time.Hour), true)

	questionnaireID, err := questionnaireImpl.InsertQuestionnaire(ctx, "soft-delete raw query test", "desc", futureLimit, "administrators", true, true, false)
	require.NoError(t, err)
	require.NoError(t, targetImpl.InsertTargets(ctx, questionnaireID, []string{targetUser}))

	targeted, err := questionnaireImpl.GetTargettedQuestionnaires(ctx, targetUser, "", usecase.QuestionnaireSortDefault)
	require.NoError(t, err)
	require.Len(t, targeted, 1)
	assert.Equal(t, questionnaireID, targeted[0].ID)

	isAnonymous, err := questionnaireImpl.GetResponseIsAnonymousByQuestionnaireID(ctx, questionnaireID)
	require.NoError(t, err)
	assert.True(t, isAnonymous)

	require.NoError(t, questionnaireImpl.DeleteQuestionnaire(ctx, questionnaireID))

	targetedAfterDelete, err := questionnaireImpl.GetTargettedQuestionnaires(ctx, targetUser, "", usecase.QuestionnaireSortDefault)
	require.NoError(t, err)
	assert.Empty(t, targetedAfterDelete)

	_, err = questionnaireImpl.GetResponseIsAnonymousByQuestionnaireID(ctx, questionnaireID)
	assert.ErrorIs(t, err, ErrRecordNotFound)

	draftTargetUser := "unpublishedTargetUser"
	draftID, err := questionnaireImpl.InsertQuestionnaire(ctx, "unpublished targeted test", "desc", futureLimit, "public", false, false, false)
	require.NoError(t, err)
	require.NoError(t, targetImpl.InsertTargets(ctx, draftID, []string{draftTargetUser}))
	targetedDrafts, err := questionnaireImpl.GetTargettedQuestionnaires(ctx, draftTargetUser, "", usecase.QuestionnaireSortDefault)
	require.NoError(t, err)
	assert.Empty(t, targetedDrafts)

	pubID, err := questionnaireImpl.InsertQuestionnaire(ctx, "deleted respondent privilege test", "desc", futureLimit, "respondents", true, false, false)
	require.NoError(t, err)
	respUser := "privDeletedRespUser"
	otherUser := "privOtherSubmittedUser"
	deletedRespID, err := respondentImpl.InsertRespondent(ctx, respUser, pubID, null.NewTime(time.Now(), true))
	require.NoError(t, err)
	otherRespID, err := respondentImpl.InsertRespondent(ctx, otherUser, pubID, null.NewTime(time.Now(), true))
	require.NoError(t, err)

	privBeforeDelete, err := questionnaireImpl.GetResponseReadPrivilegeInfoByQuestionnaireID(ctx, respUser, pubID)
	require.NoError(t, err)
	assert.True(t, privBeforeDelete.IsRespondent)

	require.NoError(t, respondentImpl.DeleteRespondent(ctx, deletedRespID))

	privAfterDeleteByQID, err := questionnaireImpl.GetResponseReadPrivilegeInfoByQuestionnaireID(ctx, respUser, pubID)
	require.NoError(t, err)
	assert.False(t, privAfterDeleteByQID.IsRespondent)

	privOtherByRespID, err := questionnaireImpl.GetResponseReadPrivilegeInfoByResponseID(ctx, respUser, otherRespID)
	require.NoError(t, err)
	assert.False(t, privOtherByRespID.IsRespondent)

	_, err = questionnaireImpl.GetResponseReadPrivilegeInfoByResponseID(ctx, respUser, deletedRespID)
	assert.ErrorIs(t, err, ErrRecordNotFound)
}

func TestGetQuestionnaireIsPublished(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	limit := null.NewTime(time.Now().Add(24*time.Hour), true)

	publishedID, err := questionnaireImpl.InsertQuestionnaire(ctx, "is published test", "desc", limit, "public", true, false, false)
	require.NoError(t, err)
	draftID, err := questionnaireImpl.InsertQuestionnaire(ctx, "is not published test", "desc", limit, "public", false, false, false)
	require.NoError(t, err)

	isPublished, err := questionnaireImpl.GetQuestionnaireIsPublished(ctx, publishedID)
	require.NoError(t, err)
	assert.True(t, isPublished)

	isPublished, err = questionnaireImpl.GetQuestionnaireIsPublished(ctx, draftID)
	require.NoError(t, err)
	assert.False(t, isPublished)

	_, err = questionnaireImpl.GetQuestionnaireIsPublished(ctx, -1)
	assert.ErrorIs(t, err, ErrRecordNotFound)

	// 削除済みのアンケートは GetQuestionnaireInfo と同じく存在しない扱いにする
	require.NoError(t, questionnaireImpl.DeleteQuestionnaire(ctx, publishedID))
	_, err = questionnaireImpl.GetQuestionnaireIsPublished(ctx, publishedID)
	assert.ErrorIs(t, err, ErrRecordNotFound)
	_, err = questionnaireImpl.GetQuestionnaireInfo(ctx, publishedID)
	assert.ErrorIs(t, err, ErrRecordNotFound)
}

func TestGetQuestionnairesAllMentionIsNotAdministrator(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	futureLimit := null.NewTime(time.Now().Add(24*time.Hour), true)
	title := "all-mention admin isolation check"

	qID, err := questionnaireImpl.InsertQuestionnaire(ctx, title, "desc", futureLimit, "public", true, false, false)
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = questionnaireImpl.DeleteQuestionnaire(ctx, qID)
	})
	require.NoError(t, administratorImpl.InsertAdministrators(ctx, qID, []string{"traP"}))

	page, err := questionnaireImpl.GetQuestionnaires(ctx, usecase.QuestionnaireSearch{UserID: "ordinaryUser", Search: title, PageNum: 1})
	infos := page.Questionnaires
	require.NoError(t, err)
	require.Len(t, infos, 1)
	assert.False(t, infos[0].IsAdministratedByMe)
}
