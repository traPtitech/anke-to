package model

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/guregu/null.v4"
	"gorm.io/gorm"
)

func TestInsertRespondent(t *testing.T) {
	t.Parallel()

	assertion := assert.New(t)
	ctx := context.Background()

	questionnaireID, err := questionnaireImpl.InsertQuestionnaire(ctx, "第1回集会らん☆ぷろ募集アンケート", "第1回メンバー集会でのらん☆ぷろで発表したい人を募集します らん☆ぷろで発表したい人あつまれー！", null.NewTime(time.Now(), false), "private", true, false, true)
	require.NoError(t, err)

	err = administratorImpl.InsertAdministrators(ctx, questionnaireID, []string{userOne})
	require.NoError(t, err)

	type args struct {
		validQuestionnaireID bool
		userID               string
		submittedAt          null.Time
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
			description: "valid submittedAt not null",
			args: args{
				validQuestionnaireID: true,
				userID:               userTwo,
				submittedAt:          null.NewTime(time.Now(), true),
			},
		},
		{
			description: "valid submittedAt null",
			args: args{
				validQuestionnaireID: true,
				userID:               userTwo,
				submittedAt:          null.NewTime(time.Time{}, false),
			},
		},
		{
			description: "long userID",
			args: args{
				validQuestionnaireID: true,
				userID:               strings.Repeat("a", 30),
				submittedAt:          null.NewTime(time.Time{}, false),
			},
		},
		{
			description: "too long userID",
			args: args{
				validQuestionnaireID: true,
				userID:               strings.Repeat("a", 100),
				submittedAt:          null.NewTime(time.Time{}, false),
			},
			expect: expect{
				isErr: true,
			},
		},
		{
			description: "questionnaireID does not exist",
			args: args{
				validQuestionnaireID: false,
				userID:               userTwo,
				submittedAt:          null.NewTime(time.Time{}, false),
			},
			expect: expect{
				isErr: true,
			},
		},
	}

	for _, testCase := range testCases {
		if !testCase.args.validQuestionnaireID {
			questionnaireID = -1
		}

		responseID, err := respondentImpl.InsertRespondent(ctx, testCase.args.userID, questionnaireID, testCase.args.submittedAt)
		if !testCase.expect.isErr {
			assertion.NoError(err, testCase.description, "no error")
		} else if testCase.expect.err != nil {
			assertion.Equal(true, errors.Is(err, testCase.expect.err), testCase.description, "errorIs")
		} else if testCase.expect.isErr {
			assertion.Error(err, testCase.description, "any error")
		}
		if err != nil {
			continue
		}

		respondent := Respondents{}
		err = db.
			Session(&gorm.Session{NewDB: true}).
			Where("response_id = ?", responseID).
			First(&respondent).Error
		assertion.NoError(err, testCase.description, "get respondent")

		assertion.Equal(responseID, respondent.ResponseID, testCase.description, "responseID")
		assertion.Equal(questionnaireID, respondent.QuestionnaireID, testCase.description, "questionnaireID")
		assertion.Equal(testCase.args.userID, respondent.UserTraqid, testCase.description, "userID")
		assertion.WithinDuration(testCase.args.submittedAt.ValueOrZero(), respondent.SubmittedAt.ValueOrZero(), 2*time.Second, testCase.description, "submittedAt")
		assertion.WithinDuration(time.Now(), respondent.ModifiedAt, 2*time.Second, testCase.description, "modified_at")
		assertion.WithinDuration(null.NewTime(time.Time{}, false).ValueOrZero(), respondent.DeletedAt.Time, 2*time.Second, testCase.description, "deleted_at")
	}
}

func TestUpdateSubmittedAt(t *testing.T) {
	t.Parallel()

	assertion := assert.New(t)
	ctx := context.Background()

	questionnaireID, err := questionnaireImpl.InsertQuestionnaire(ctx, "第1回集会らん☆ぷろ募集アンケート", "第1回メンバー集会でのらん☆ぷろで発表したい人を募集します らん☆ぷろで発表したい人あつまれー！", null.NewTime(time.Now(), false), "private", true, false, true)
	require.NoError(t, err)

	err = administratorImpl.InsertAdministrators(ctx, questionnaireID, []string{userOne})
	require.NoError(t, err)

	type args struct {
		validresponseID bool
		userID          string
		submittedAt     null.Time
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
			description: "valid submitted not null",
			args: args{
				validresponseID: true,
				userID:          userTwo,
				submittedAt:     null.NewTime(time.Now(), true),
			},
		},
	}

	for _, testCase := range testCases {
		responseID, err := respondentImpl.InsertRespondent(ctx, userTwo, questionnaireID, null.NewTime(time.Now(), false))
		require.NoError(t, err)
		if !testCase.args.validresponseID {
			responseID = -1
		}

		err = respondentImpl.UpdateSubmittedAt(ctx, responseID)
		if !testCase.expect.isErr {
			assertion.NoError(err, testCase.description, "no error")
		} else if testCase.expect.err != nil {
			assertion.Equal(true, errors.Is(err, testCase.expect.err), testCase.description, "errorIs")
		} else if testCase.expect.isErr {
			assertion.Error(err, testCase.description, "any error")
		}
		if err != nil {
			continue
		}

		respondent := Respondents{}
		err = db.
			Session(&gorm.Session{NewDB: true}).
			Where("response_id = ?", responseID).
			First(&respondent).Error
		assertion.NoError(err, testCase.description, "get respondent")

		assertion.Equal(responseID, respondent.ResponseID, testCase.description, "responseID")
		assertion.Equal(questionnaireID, respondent.QuestionnaireID, testCase.description, "questionnaireID")
		assertion.Equal(testCase.args.userID, respondent.UserTraqid, testCase.description, "userID")
		assertion.WithinDuration(testCase.args.submittedAt.ValueOrZero(), respondent.SubmittedAt.ValueOrZero(), 2*time.Second, testCase.description, "submittedAt")
		assertion.WithinDuration(time.Now(), respondent.ModifiedAt, 2*time.Second, testCase.description, "modified_at")
		assertion.WithinDuration(null.NewTime(time.Time{}, false).ValueOrZero(), respondent.DeletedAt.Time, 2*time.Second, testCase.description, "deleted_at")
	}
}

func TestUpdateModifiedAt(t *testing.T) {
	t.Parallel()

	assertion := assert.New(t)
	ctx := context.Background()

	questionnaireID, err := questionnaireImpl.InsertQuestionnaire(ctx, "第1回集会らん☆ぷろ募集アンケート", "第1回メンバー集会でのらん☆ぷろで発表したい人を募集します らん☆ぷろで発表したい人あつまれー！", null.NewTime(time.Now(), false), "private", true, false, true)
	require.NoError(t, err)

	err = administratorImpl.InsertAdministrators(ctx, questionnaireID, []string{userOne})
	require.NoError(t, err)

	type args struct {
		validresponseID bool
		userID          string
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
			description: "valid",
			args: args{
				validresponseID: true,
				userID:          userTwo,
			},
		},
	}

	for _, testCase := range testCases {
		responseID, err := respondentImpl.InsertRespondent(ctx, userTwo, questionnaireID, null.NewTime(time.Now(), false))
		require.NoError(t, err)
		if !testCase.args.validresponseID {
			responseID = -1
		}

		err = respondentImpl.UpdateModifiedAt(ctx, responseID)
		if !testCase.expect.isErr {
			assertion.NoError(err, testCase.description, "no error")
		} else if testCase.expect.err != nil {
			assertion.Equal(true, errors.Is(err, testCase.expect.err), testCase.description, "errorIs")
		} else if testCase.expect.isErr {
			assertion.Error(err, testCase.description, "any error")
		}
		if err != nil {
			continue
		}

		respondent := Respondents{}
		err = db.
			Session(&gorm.Session{NewDB: true}).
			Where("response_id = ?", responseID).
			First(&respondent).Error
		assertion.NoError(err, testCase.description, "get respondent")

		assertion.Equal(responseID, respondent.ResponseID, testCase.description, "responseID")
		assertion.Equal(questionnaireID, respondent.QuestionnaireID, testCase.description, "questionnaireID")
		assertion.Equal(testCase.args.userID, respondent.UserTraqid, testCase.description, "userID")
		assertion.WithinDuration(null.NewTime(time.Now(), false).ValueOrZero(), respondent.SubmittedAt.ValueOrZero(), 2*time.Second, testCase.description, "submittedAt")
		assertion.WithinDuration(time.Now(), respondent.ModifiedAt, 2*time.Second, testCase.description, "modified_at")
		assertion.WithinDuration(null.NewTime(time.Time{}, false).ValueOrZero(), respondent.DeletedAt.Time, 2*time.Second, testCase.description, "deleted_at")
	}
}

func TestDeleteRespondent(t *testing.T) {
	t.Parallel()

	assertion := assert.New(t)
	ctx := context.Background()

	questionnaireID, err := questionnaireImpl.InsertQuestionnaire(ctx, "第1回集会らん☆ぷろ募集アンケート", "第1回メンバー集会でのらん☆ぷろで発表したい人を募集します らん☆ぷろで発表したい人あつまれー！", null.NewTime(time.Now(), false), "private", true, false, true)
	require.NoError(t, err)

	err = administratorImpl.InsertAdministrators(ctx, questionnaireID, []string{userOne})
	require.NoError(t, err)

	type args struct {
		validresponseID bool
		insertUserID    string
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
			description: "delete by respondents",
			args: args{
				validresponseID: true,
				insertUserID:    userTwo,
			},
		},
		{
			description: "responseID does not exist",
			args: args{
				validresponseID: false,
				insertUserID:    userTwo,
			},
			expect: expect{
				isErr: true,
				err:   ErrNoRecordDeleted,
			},
		},
	}

	for _, testCase := range testCases {
		responseID, err := respondentImpl.InsertRespondent(ctx, testCase.args.insertUserID, questionnaireID, null.NewTime(time.Now(), true))
		require.NoError(t, err)
		if !testCase.args.validresponseID {
			responseID = -1
		}

		err = respondentImpl.DeleteRespondent(ctx, responseID)

		if !testCase.expect.isErr {
			assertion.NoError(err, testCase.description, "no error")
		} else if testCase.expect.err != nil {
			assertion.Equal(true, errors.Is(err, testCase.expect.err), testCase.description, "errorIs")
		} else if testCase.expect.isErr {
			assertion.Error(err, testCase.description, "any error")
		}
		if err != nil {
			continue
		}

		respondent := Respondents{}
		err = db.
			Session(&gorm.Session{NewDB: true}).
			Unscoped().
			Where("response_id = ?", responseID).
			First(&respondent).Error
		if err != nil {
			t.Errorf("failed to get respondent: %v", err)
		}

		assertion.WithinDuration(time.Now(), respondent.DeletedAt.Time, 2*time.Second, testCase.description, "deleted_at")
	}
}

func TestGetRespondent(t *testing.T) {
	t.Parallel()

	assertion := assert.New(t)
	ctx := context.Background()

	questionnaire := Questionnaires{
		Title:        "第1回集会らん☆ぷろ募集アンケート",
		Description:  "第1回メンバー集会でのらん☆ぷろで発表したい人を募集します らん☆ぷろで発表したい人あつまれー！",
		ResTimeLimit: null.NewTime(time.Now(), false),
		ResSharedTo:  "private",
		IsPublished:  true,
	}
	err := db.
		Session(&gorm.Session{NewDB: true}).
		Create(&questionnaire).Error
	require.NoError(t, err)

	respondent := Respondents{
		UserTraqid:      userOne,
		QuestionnaireID: questionnaire.ID,
		SubmittedAt:     null.NewTime(time.Now(), true),
	}
	err = db.
		Session(&gorm.Session{NewDB: true}).
		Create(&respondent).Error
	require.NoError(t, err)

	type args struct {
		responseID int
	}
	type expect struct {
		respondent Respondents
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
			description: "valid",
			args: args{
				responseID: respondent.ResponseID,
			},
			expect: expect{
				respondent: respondent,
			},
		},
		{
			description: "questionnaireID does not exist",
			args: args{
				responseID: -1,
			},
			expect: expect{
				isErr: true,
				err:   ErrRecordNotFound,
			},
		},
	}

	for _, testCase := range testCases {
		actualRespondent, err := respondentImpl.GetRespondent(ctx, testCase.args.responseID)
		if !testCase.expect.isErr {
			assertion.NoError(err, testCase.description, "no error")
		} else if testCase.expect.err != nil {
			assertion.Equal(true, errors.Is(err, testCase.expect.err), testCase.description, "errorIs")
		} else if testCase.expect.isErr {
			assertion.Error(err, testCase.description, "any error")
		}
		if err != nil {
			continue
		}

		assertion.Equal(testCase.expect.respondent.ResponseID, actualRespondent.ResponseID, testCase.description, "responseID")
		assertion.Equal(testCase.expect.respondent.QuestionnaireID, actualRespondent.QuestionnaireID, testCase.description, "questionnaireID")
		assertion.Equal(testCase.expect.respondent.UserTraqid, actualRespondent.UserTraqid, testCase.description, "traQ ID")
		assertion.Equal(testCase.expect.respondent.SubmittedAt.Valid, actualRespondent.SubmittedAt.Valid, testCase.description, "submittedAt valid")
		if testCase.expect.respondent.SubmittedAt.Valid {
			assertion.WithinDuration(testCase.expect.respondent.SubmittedAt.Time, actualRespondent.SubmittedAt.Time, 2*time.Second, testCase.description, "submittedAt")
		}
		assertion.WithinDuration(testCase.expect.respondent.ModifiedAt, actualRespondent.ModifiedAt, 2*time.Second, testCase.description, "modifiedAt")
		assertion.Equal(testCase.expect.respondent.DeletedAt.Valid, actualRespondent.DeletedAt.Valid, testCase.description, "deletedAt valid")
		if testCase.expect.respondent.DeletedAt.Valid {
			assertion.WithinDuration(testCase.expect.respondent.DeletedAt.Time, actualRespondent.DeletedAt.Time, 2*time.Second, testCase.description, "deletedAt")
		}
	}
}

func TestGetRespondentInfos(t *testing.T) {
	t.Parallel()
	assertion := assert.New(t)
	ctx := context.Background()

	type args struct {
		questionnaireIDs []int
		userID           string
	}
	type expect struct {
		isErr  bool
		err    error
		length int
	}
	type test struct {
		description string
		args
		expect
	}
	questionnaireID, err := questionnaireImpl.InsertQuestionnaire(ctx, "第1回集会らん☆ぷろ募集アンケート", "第2回メンバー集会でのらん☆ぷろで発表したい人を募集します らん☆ぷろで発表したい人あつまれー！", null.NewTime(time.Now(), false), "public", true, false, true)
	require.NoError(t, err)
	questionnaireID2, err := questionnaireImpl.InsertQuestionnaire(ctx, "第1回集会らん☆ぷろ募集アンケート", "第2回メンバー集会でのらん☆ぷろで発表したい人を募集します らん☆ぷろで発表したい人あつまれー！", null.NewTime(time.Now(), false), "public", true, false, true)
	require.NoError(t, err)

	questionnaire := Questionnaires{}
	err = db.
		Session(&gorm.Session{NewDB: true}).
		Unscoped().
		Where("id = ?", questionnaireID).
		Find(&questionnaire).Error
	require.NoError(t, err)

	respondents := []Respondents{
		{
			QuestionnaireID: questionnaireID,
			UserTraqid:      userOne,
			SubmittedAt:     null.NewTime(time.Now(), true),
		},
		{
			QuestionnaireID: questionnaireID,
			UserTraqid:      userTwo,
			SubmittedAt:     null.NewTime(time.Now(), true),
		},
		{
			QuestionnaireID: questionnaireID,
			UserTraqid:      userTwo,
			SubmittedAt:     null.NewTime(time.Now(), true),
		},
		{
			QuestionnaireID: questionnaireID2,
			UserTraqid:      "TestGetRespondentInfos",
			SubmittedAt:     null.NewTime(time.Now(), true),
		},
	}

	respondentMap := make(map[int]Respondents)
	for _, respondent := range respondents {
		responseID, err := respondentImpl.InsertRespondent(ctx, respondent.UserTraqid, respondent.QuestionnaireID, respondent.SubmittedAt)
		require.NoError(t, err)
		respondent.ResponseID = responseID
		respondentMap[responseID] = respondent
	}

	testCases := []test{
		{
			description: "valid",
			args: args{
				userID:           userTwo,
				questionnaireIDs: []int{questionnaireID},
			},
			expect: expect{
				length: 2,
			},
		},
		{
			// downしてから
			description: "empty questionnaireIDs",
			args: args{
				userID:           "TestGetRespondentInfos",
				questionnaireIDs: []int{},
			},
			expect: expect{
				length: 1,
			},
		},
		{
			description: "no user",
			args: args{
				userID:           "test_user",
				questionnaireIDs: []int{questionnaireID},
			},
			expect: expect{
				length: 0,
			},
		},
		{
			description: "invalid questionnaireID",
			args: args{
				userID:           userTwo,
				questionnaireIDs: []int{-1},
			},
			expect: expect{
				length: 0,
			},
		},
	}

	for _, testCase := range testCases {

		respondentInfos, err := respondentImpl.GetRespondentInfos(ctx, testCase.args.userID, testCase.args.questionnaireIDs...)

		if !testCase.expect.isErr {
			assertion.NoError(err, testCase.description, "no error")
		} else if testCase.expect.err != nil {
			assertion.Equal(true, errors.Is(err, testCase.expect.err), testCase.description, "errorIs")
		} else if testCase.expect.isErr {
			assertion.Error(err, testCase.description, "any error")
		}
		if err != nil {
			continue
		}
		assertion.Equal(testCase.expect.length, len(respondentInfos), testCase.description, "length")
		if len(respondentInfos) < 1 {
			continue
		}

		for _, respondentInfo := range respondentInfos {
			expectRespondent, ok := respondentMap[respondentInfo.ResponseID]
			require.Equal(t, true, ok)
			if len(testCase.args.questionnaireIDs) > 0 {
				assertion.Equal(testCase.args.questionnaireIDs[0], respondentInfo.QuestionnaireID, testCase.description, "questionnaireID")
			} else {
				assertion.Equal(questionnaireID2, respondentInfo.QuestionnaireID, testCase.description, "questionnaireID")
			}
			assertion.Equal(expectRespondent.ResponseID, respondentInfo.ResponseID, testCase.description, "responseID")
			assertion.Equal(questionnaire.Title, respondentInfo.Title, testCase.description, "title")
			assertion.Equal(questionnaire.Description, respondentInfo.Description, testCase.description, "description")
			assertion.WithinDuration(questionnaire.ResTimeLimit.ValueOrZero(), respondentInfo.ResTimeLimit.ValueOrZero(), 2*time.Second, testCase.description, "ResTimeLimit")
			assertion.WithinDuration(expectRespondent.SubmittedAt.ValueOrZero(), respondentInfo.SubmittedAt.ValueOrZero(), 2*time.Second, testCase.description, "submittedAt")
			assertion.WithinDuration(time.Now(), respondentInfo.ModifiedAt, 2*time.Second, testCase.description, "modified_at")
			assertion.WithinDuration(null.NewTime(time.Time{}, false).ValueOrZero(), respondentInfo.DeletedAt.Time, 2*time.Second, testCase.description, "deleted_at")
		}
	}
}

func TestGetRespondentDetail(t *testing.T) {
	t.Parallel()

	assertion := assert.New(t)
	ctx := context.Background()

	questionnaireID, err := questionnaireImpl.InsertQuestionnaire(ctx, "第1回集会らん☆ぷろ募集アンケート", "第1回メンバー集会でのらん☆ぷろで発表したい人を募集します らん☆ぷろで発表したい人あつまれー！", null.NewTime(time.Now(), false), "private", true, false, true)
	require.NoError(t, err)

	questionnaire := Questionnaires{}
	err = db.
		Session(&gorm.Session{NewDB: true}).
		Unscoped().
		Where("id = ?", questionnaireID).
		Find(&questionnaire).Error
	require.NoError(t, err)

	err = administratorImpl.InsertAdministrators(ctx, questionnaireID, []string{userOne})
	require.NoError(t, err)

	type args struct {
		validresponseID bool
		responseMetas   []*ResponseMeta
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

	questionIDs := make([]int, 0, 2)

	questionID, err := questionImpl.InsertQuestion(ctx, questionnaireID, 1, 1, "Text", "質問文", "", true)
	require.NoError(t, err)
	questionIDs = append(questionIDs, questionID)

	questionID, err = questionImpl.InsertQuestion(ctx, questionnaireID, 1, 3, "MultipleChoice", "radio", "", true)
	require.NoError(t, err)
	questionIDs = append(questionIDs, questionID)

	testCases := []test{
		{
			description: "valid",
			args: args{
				validresponseID: true,
				responseMetas: []*ResponseMeta{
					{QuestionID: questionIDs[0], Data: "リマインダーBOTを作った話"},
					{QuestionID: questionIDs[1], Data: "選択肢1"},
				},
			},
		},
	}

	for _, testCase := range testCases {
		responseID, err := respondentImpl.InsertRespondent(ctx, userTwo, questionnaireID, null.NewTime(time.Now(), false))
		require.NoError(t, err)
		if !testCase.args.validresponseID {
			responseID = -1
		} else {
			err := responseImpl.InsertResponses(ctx, responseID, testCase.args.responseMetas)
			require.NoError(t, err)
		}

		respondentDetail, err := respondentImpl.GetRespondentDetail(ctx, responseID)
		if !testCase.expect.isErr {
			assertion.NoError(err, testCase.description, "no error")
		} else if testCase.expect.err != nil {
			assertion.Equal(true, errors.Is(err, testCase.expect.err), testCase.description, "errorIs")
		} else if testCase.expect.isErr {
			assertion.Error(err, testCase.description, "any error")
		}
		if err != nil {
			continue
		}

		assertion.Equal(questionnaireID, respondentDetail.QuestionnaireID, testCase.description, "questionnaireID")

		questionID := questionIDs[0]
		responseBody := respondentDetail.Responses[0]
		assertion.Equal(questionID, responseBody.QuestionID, testCase.description, "questionID1")
		assertion.Equal("Text", responseBody.QuestionType, testCase.description, "QuestionType1")
		assertion.Equal("リマインダーBOTを作った話", responseBody.Body.String, testCase.description, "description1")

		questionID = questionIDs[1]
		responseBody = respondentDetail.Responses[1]
		assertion.Equal(1, len(responseBody.OptionResponse), testCase.description, "OptionResponse len")
		optionResponse := responseBody.OptionResponse[0]
		assertion.Equal(questionID, responseBody.QuestionID, testCase.description, "questionID2")
		assertion.Equal("MultipleChoice", responseBody.QuestionType, testCase.description, "QuestionType2")
		assertion.Equal("選択肢1", optionResponse, testCase.description, "description2")
	}
}

func TestGetRespondentDetails(t *testing.T) {
	t.Parallel()

	assertion := assert.New(t)
	ctx := context.Background()

	questionnaireID, err := questionnaireImpl.InsertQuestionnaire(ctx, "第1回集会らん☆ぷろ募集アンケート", "第1回メンバー集会でのらん☆ぷろで発表したい人を募集します らん☆ぷろで発表したい人あつまれー！", null.NewTime(time.Now(), false), "private", true, false, true)
	require.NoError(t, err)

	questionnaire := Questionnaires{}
	err = db.
		Session(&gorm.Session{NewDB: true}).
		Unscoped().
		Where("id = ?", questionnaireID).
		Find(&questionnaire).Error
	require.NoError(t, err)

	err = administratorImpl.InsertAdministrators(ctx, questionnaireID, []string{userOne})
	require.NoError(t, err)

	type args struct {
		questionnaireID int
		sort            string
		onlyMyResponse  bool
		userID          string
	}
	type expect struct {
		isErr   bool
		err     error
		length  int
		sortIdx []int
	}
	type test struct {
		description string
		args
		expect
	}
	questions := []Questions{
		{
			QuestionnaireID: questionnaireID,
			PageNum:         1,
			QuestionNum:     1,
			Type:            "Text",
			Body:            "質問文",
			IsRequired:      true,
		},
		{
			QuestionnaireID: questionnaireID,
			PageNum:         1,
			QuestionNum:     2,
			Type:            "MultipleChoice",
			Body:            "radio",
			IsRequired:      true,
		},
		{
			QuestionnaireID: questionnaireID,
			PageNum:         1,
			QuestionNum:     3,
			Type:            "Number",
			Body:            "number",
			IsRequired:      true,
		},
	}

	questionLength := len(questions)
	questionIDs := make([]int, 0, questionLength)

	for _, question := range questions {
		questionID, err := questionImpl.InsertQuestion(ctx, question.QuestionnaireID, question.PageNum, question.QuestionNum, question.Type, question.Body, "", question.IsRequired)
		require.NoError(t, err)
		questionIDs = append(questionIDs, questionID)
	}

	respondents := []Respondents{
		{
			QuestionnaireID: questionnaireID,
			UserTraqid:      userOne,
			SubmittedAt:     null.NewTime(time.Now(), true),
		},
		{
			QuestionnaireID: questionnaireID,
			UserTraqid:      userTwo,
			SubmittedAt:     null.NewTime(time.Now().Add(time.Second*3), true),
		},
		{
			QuestionnaireID: questionnaireID,
			UserTraqid:      userThree,
			SubmittedAt:     null.NewTime(time.Now().Add(time.Second*2), true),
		},
		{
			QuestionnaireID: questionnaireID,
			UserTraqid:      userOne,
			SubmittedAt:     null.NewTime(time.Now(), false),
		},
	}

	responseMetasList := [][]*ResponseMeta{
		{
			{QuestionID: questionIDs[0], Data: "リマインダーBOTを作った話1"},
			{QuestionID: questionIDs[1], Data: "選択肢1"},
			{QuestionID: questionIDs[2], Data: "10"},
		},
		{
			{QuestionID: questionIDs[0], Data: "リマインダーBOTを作った話2"},
			{QuestionID: questionIDs[1], Data: "選択肢2"},
			{QuestionID: questionIDs[2], Data: "5"},
		},
		{
			{QuestionID: questionIDs[0], Data: "リマインダーBOTを作った話3"},
			{QuestionID: questionIDs[1], Data: "選択肢3"},
			{QuestionID: questionIDs[2], Data: "0"},
		},
		{
			{QuestionID: questionIDs[0], Data: "リマインダーBOTを作った話1"},
			{QuestionID: questionIDs[1], Data: "選択肢1"},
			{QuestionID: questionIDs[2], Data: "10"},
		},
	}

	responseLength := len(respondents)
	responseIDs := make([]int, 0, responseLength)
	for i, respondent := range respondents {
		responseID, err := respondentImpl.InsertRespondent(ctx, respondent.UserTraqid, respondent.QuestionnaireID, respondent.SubmittedAt)
		require.NoError(t, err)
		responseIDs = append(responseIDs, responseID)

		err = responseImpl.InsertResponses(ctx, responseIDs[i], responseMetasList[i])
		require.NoError(t, err)

	}

	testCases := []test{
		{
			description: "traqid",
			args: args{
				questionnaireID: questionnaireID,
				sort:            "traqid",
				onlyMyResponse:  false,
				userID:          userOne,
			},
			expect: expect{
				length:  4,
				sortIdx: []int{0, 3, 1, 2},
			},
		},
		{
			description: "-traqid",
			args: args{
				questionnaireID: questionnaireID,
				sort:            "-traqid",
				onlyMyResponse:  false,
				userID:          userOne,
			},
			expect: expect{
				length:  4,
				sortIdx: []int{2, 1, 0, 3},
			},
		},
		{
			description: "submitted_at",
			args: args{
				questionnaireID: questionnaireID,
				sort:            "submitted_at",
				onlyMyResponse:  false,
				userID:          userOne,
			},
			expect: expect{
				length:  4,
				sortIdx: []int{3, 0, 2, 1},
			},
		},
		{
			description: "-submitted_at",
			args: args{
				questionnaireID: questionnaireID,
				sort:            "-submitted_at",
				onlyMyResponse:  false,
				userID:          userOne,
			},
			expect: expect{
				length:  4,
				sortIdx: []int{1, 2, 0, 3},
			},
		},
		{
			description: "questionnaire does not exist",
			args: args{
				questionnaireID: -1,
				sort:            "1",
				onlyMyResponse:  false,
				userID:          userOne,
			},
			expect: expect{
				length:  0,
				sortIdx: []int{},
			},
		},
		{
			description: "sortNum Number",
			args: args{
				questionnaireID: questionnaireID,
				sort:            "3",
				onlyMyResponse:  false,
				userID:          userOne,
			},
			expect: expect{
				length:  4,
				sortIdx: []int{2, 1, 0, 3},
			},
		},
		{
			description: "sortNum Number",
			args: args{
				questionnaireID: questionnaireID,
				sort:            "-3",
				onlyMyResponse:  false,
				userID:          userOne,
			},
			expect: expect{
				length:  4,
				sortIdx: []int{0, 3, 1, 2},
			},
		},
		{
			description: "sortNum Text",
			args: args{
				questionnaireID: questionnaireID,
				sort:            "1",
				onlyMyResponse:  false,
				userID:          userOne,
			},
			expect: expect{
				length:  4,
				sortIdx: []int{0, 3, 1, 2},
			},
		},
		{
			description: "sortNum Text desc",
			args: args{
				questionnaireID: questionnaireID,
				sort:            "-1",
				onlyMyResponse:  false,
				userID:          userOne,
			},
			expect: expect{
				length:  4,
				sortIdx: []int{2, 1, 0, 3},
			},
		},
		{
			description: "invalid sortnum",
			args: args{
				questionnaireID: questionnaireID,
				sort:            "a",
				onlyMyResponse:  false,
				userID:          userOne,
			},
			expect: expect{
				isErr: true,
			},
		},
		{
			description: "empty sortnum",
			args: args{
				questionnaireID: questionnaireID,
				sort:            "",
				onlyMyResponse:  false,
				userID:          userOne,
			},
			expect: expect{
				length:  4,
				sortIdx: []int{0, 1, 2, 3},
			},
		},
		{
			description: "traqid",
			args: args{
				questionnaireID: questionnaireID,
				sort:            "traqid",
				onlyMyResponse:  true,
				userID:          userOne,
			},
			expect: expect{
				length:  2,
				sortIdx: []int{0, 3},
			},
		},
		{
			description: "-traqid",
			args: args{
				questionnaireID: questionnaireID,
				sort:            "-traqid",
				onlyMyResponse:  true,
				userID:          userOne,
			},
			expect: expect{
				length:  2,
				sortIdx: []int{0, 3},
			},
		},
		{
			description: "submitted_at",
			args: args{
				questionnaireID: questionnaireID,
				sort:            "submitted_at",
				onlyMyResponse:  true,
				userID:          userOne,
			},
			expect: expect{
				length:  2,
				sortIdx: []int{3, 0},
			},
		},
		{
			description: "-submitted_at",
			args: args{
				questionnaireID: questionnaireID,
				sort:            "-submitted_at",
				onlyMyResponse:  true,
				userID:          userOne,
			},
			expect: expect{
				length:  2,
				sortIdx: []int{0, 3},
			},
		},
		{
			description: "questionnaire does not exist",
			args: args{
				questionnaireID: -1,
				sort:            "1",
				onlyMyResponse:  true,
				userID:          userOne,
			},
			expect: expect{
				length:  0,
				sortIdx: []int{},
			},
		},
		{
			description: "sortNum Number",
			args: args{
				questionnaireID: questionnaireID,
				sort:            "3",
				onlyMyResponse:  true,
				userID:          userOne,
			},
			expect: expect{
				length:  2,
				sortIdx: []int{0, 3},
			},
		},
		{
			description: "sortNum Number",
			args: args{
				questionnaireID: questionnaireID,
				sort:            "-3",
				onlyMyResponse:  true,
				userID:          userOne,
			},
			expect: expect{
				length:  2,
				sortIdx: []int{0, 3},
			},
		},
		{
			description: "sortNum Text",
			args: args{
				questionnaireID: questionnaireID,
				sort:            "1",
				onlyMyResponse:  true,
				userID:          userOne,
			},
			expect: expect{
				length:  2,
				sortIdx: []int{0, 3},
			},
		},
		{
			description: "sortNum Text desc",
			args: args{
				questionnaireID: questionnaireID,
				sort:            "-1",
				onlyMyResponse:  true,
				userID:          userOne,
			},
			expect: expect{
				length:  2,
				sortIdx: []int{0, 3},
			},
		},
		{
			description: "invalid sortnum",
			args: args{
				questionnaireID: questionnaireID,
				sort:            "a",
				onlyMyResponse:  true,
				userID:          userOne,
			},
			expect: expect{
				isErr: true,
			},
		},
		{
			description: "empty sortnum",
			args: args{
				questionnaireID: questionnaireID,
				sort:            "",
				onlyMyResponse:  true,
				userID:          userOne,
			},
			expect: expect{
				length:  2,
				sortIdx: []int{0, 3},
			},
		},
	}

	for _, testCase := range testCases {
		respondentDetails, err := respondentImpl.GetRespondentDetails(ctx, testCase.args.questionnaireID, testCase.args.sort, testCase.args.onlyMyResponse, testCase.args.userID, nil)
		if !testCase.expect.isErr {
			assertion.NoError(err, testCase.description, "no error")
		} else if testCase.expect.err != nil {
			assertion.Equal(true, errors.Is(err, testCase.expect.err), testCase.description, "errorIs")
		} else if testCase.expect.isErr {
			assertion.Error(err, testCase.description, "any error")
		}
		if err != nil {
			continue
		}

		assertion.Equal(testCase.expect.length, len(respondentDetails), testCase.description, "respondentDetails length")
		for i, respondentDetail := range respondentDetails {
			responseID := responseIDs[testCase.expect.sortIdx[i]]
			assertion.Equal(responseID, respondentDetail.ResponseID, testCase.description, "sort ID")
		}
	}
}

func TestGetRespondentsUserIDs(t *testing.T) {
	t.Parallel()
	assertion := assert.New(t)
	ctx := context.Background()

	type args struct {
		questionnaireIDs []int
	}
	type expect struct {
		isErr   bool
		err     error
		length  int
		userIDs []string
	}
	type test struct {
		description string
		args
		expect
	}
	questionnaireIDs := make([]int, 0, 3)
	for i := 0; i < 3; i++ {
		questionnaireID, err := questionnaireImpl.InsertQuestionnaire(ctx, "第1回集会らん☆ぷろ募集アンケート", "第1回メンバー集会でのらん☆ぷろで発表したい人を募集します らん☆ぷろで発表したい人あつまれー！", null.NewTime(time.Now(), false), "public", true, false, true)
		require.NoError(t, err)
		questionnaireIDs = append(questionnaireIDs, questionnaireID)
	}

	respondents := []Respondents{
		{
			QuestionnaireID: questionnaireIDs[0],
			UserTraqid:      userOne,
			SubmittedAt:     null.NewTime(time.Now(), true),
		},
		{
			QuestionnaireID: questionnaireIDs[1],
			UserTraqid:      userTwo,
			SubmittedAt:     null.NewTime(time.Now(), true),
		},
	}

	respondentMap := make(map[int]Respondents)
	for _, respondent := range respondents {
		responseID, err := respondentImpl.InsertRespondent(ctx, respondent.UserTraqid, respondent.QuestionnaireID, respondent.SubmittedAt)
		require.NoError(t, err)
		respondent.ResponseID = responseID
		respondentMap[responseID] = respondent
	}

	testCases := []test{
		{
			description: "valid",
			args: args{
				questionnaireIDs: questionnaireIDs,
			},
			expect: expect{
				length:  2,
				userIDs: []string{userOne, userTwo},
			},
		},
		{
			description: "invalid questionnaireID",
			args: args{
				questionnaireIDs: []int{-1},
			},
			expect: expect{
				length: 0,
			},
		},
		{
			description: "nothing respondent questionnaireID",
			args: args{
				questionnaireIDs: []int{questionnaireIDs[2]},
			},
			expect: expect{
				length: 0,
			},
		},
	}

	for _, testCase := range testCases {

		respondents, err := respondentImpl.GetRespondentsUserIDs(ctx, testCase.args.questionnaireIDs)

		if !testCase.expect.isErr {
			assertion.NoError(err, testCase.description, "no error")
		} else if testCase.expect.err != nil {
			assertion.Equal(true, errors.Is(err, testCase.expect.err), testCase.description, "errorIs")
		} else if testCase.expect.isErr {
			assertion.Error(err, testCase.description, "any error")
		}
		if err != nil {
			continue
		}
		assertion.Equal(testCase.expect.length, len(respondents), testCase.description, "length")
		if len(respondents) < 1 {
			continue
		}

		for i, respondent := range respondents {
			assertion.Equal(testCase.expect.userIDs[i], respondent.UserTraqid, testCase.description, "userID")
		}
	}
}

func TestGetMyResponseIDs(t *testing.T) {
	t.Parallel()

	assertion := assert.New(t)
	ctx := context.Background()

	questionnaireID, err := questionnaireImpl.InsertQuestionnaire(ctx, "第1回集会らん☆ぷろ募集アンケート", "第1回メンバー集会でのらん☆ぷろで発表したい人を募集します らん☆ぷろで発表したい人あつまれー！", null.NewTime(time.Now(), false), "private", true, false, true)
	require.NoError(t, err)

	respondents := []Respondents{
		{
			QuestionnaireID: questionnaireID,
			UserTraqid:      "TestGetMyResponseIDsuserOne",
			SubmittedAt:     null.NewTime(time.Now(), true),
		},
		{
			QuestionnaireID: questionnaireID,
			UserTraqid:      "TestGetMyResponseIDsuserTwo",
			SubmittedAt:     null.NewTime(time.Now(), true),
		},
		{
			QuestionnaireID: questionnaireID,
			UserTraqid:      "TestGetMyResponseIDsuserTwo",
			SubmittedAt:     null.NewTime(time.Now(), true),
		},
	}
	responseIDs := []int{}
	for _, respondent := range respondents {
		responseID, err := respondentImpl.InsertRespondent(ctx, respondent.UserTraqid, questionnaireID, respondent.SubmittedAt)
		require.NoError(t, err)
		responseIDs = append(responseIDs, responseID)
	}

	type args struct {
		sort   string
		userID string
	}
	type expect struct {
		isErr       bool
		err         error
		responseIDs []int
	}
	type test struct {
		description string
		args
		expect
	}

	testCases := []test{
		{
			description: "valid user with one resonse",
			args: args{
				sort:   "submitted_at",
				userID: "TestGetMyResponseIDsuserOne",
			},
			expect: expect{
				responseIDs: []int{responseIDs[0]},
			},
		},
		{
			description: "valid user with multiple responses",
			args: args{
				sort:   "submitted_at",
				userID: "TestGetMyResponseIDsuserTwo",
			},
			expect: expect{
				responseIDs: []int{responseIDs[1], responseIDs[2]},
			},
		},
		{
			description: "valid user with no response",
			args: args{
				sort:   "submitted_at",
				userID: "TestGetMyResponseIDsuserThree",
			},
			expect: expect{
				responseIDs: []int{},
			},
		},
	}

	for _, testCase := range testCases {
		MyResponseIDs, err := respondentImpl.GetMyResponseIDs(ctx, testCase.args.sort, testCase.args.userID, nil, nil)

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

		assertion.Equal(testCase.expect.responseIDs, MyResponseIDs, testCase.description, "responseIDs")
	}
}

func TestTestCheckRespondent(t *testing.T) {
	t.Parallel()

	assertion := assert.New(t)
	ctx := context.Background()

	questionnaireID, err := questionnaireImpl.InsertQuestionnaire(ctx, "第1回集会らん☆ぷろ募集アンケート", "第1回メンバー集会でのらん☆ぷろで発表したい人を募集します らん☆ぷろで発表したい人あつまれー！", null.NewTime(time.Now(), false), "private", true, false, true)
	require.NoError(t, err)

	err = administratorImpl.InsertAdministrators(ctx, questionnaireID, []string{userOne})
	require.NoError(t, err)

	_, err = respondentImpl.InsertRespondent(ctx, userTwo, questionnaireID, null.NewTime(time.Now(), true))
	require.NoError(t, err)

	type args struct {
		userID          string
		questionnaireID int
	}
	type expect struct {
		isErr        bool
		err          error
		isRespondent bool
	}

	type test struct {
		description string
		args
		expect
	}

	testCases := []test{
		{
			description: "valid",
			args: args{
				userID:          userTwo,
				questionnaireID: questionnaireID,
			},
			expect: expect{
				isRespondent: true,
			},
		},
		{
			description: "not respondents",
			args: args{
				userID:          userThree,
				questionnaireID: questionnaireID,
			},
			expect: expect{
				isRespondent: false,
			},
		},
		{
			description: "questionnaireID does not exist",
			args: args{
				userID:          userTwo,
				questionnaireID: -1,
			},
			expect: expect{
				isRespondent: false,
			},
		},
	}

	for _, testCase := range testCases {
		isRespondent, err := respondentImpl.CheckRespondent(ctx, testCase.args.userID, testCase.args.questionnaireID)
		if !testCase.expect.isErr {
			assertion.NoError(err, testCase.description, "no error")
		} else if testCase.expect.err != nil {
			assertion.Equal(true, errors.Is(err, testCase.expect.err), testCase.description, "errorIs")
		} else if testCase.expect.isErr {
			assertion.Error(err, testCase.description, "any error")
		}
		if err != nil {
			continue
		}

		assertion.Equal(testCase.expect.isRespondent, isRespondent, testCase.description, "isRespondent")
	}
}

func TestGetNotAllRespondedQuestionnaireIDs(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	emptyRes, err := respondentImpl.GetNotAllRespondedQuestionnaireIDs(ctx, []int{})
	require.NoError(t, err)
	assert.Empty(t, emptyRes)

	qNoTargets, err := questionnaireImpl.InsertQuestionnaire(ctx, "no targets", "", null.NewTime(time.Now(), false), "public", true, false, true)
	require.NoError(t, err)

	qAllSubmitted, err := questionnaireImpl.InsertQuestionnaire(ctx, "all submitted", "", null.NewTime(time.Now(), false), "public", true, false, true)
	require.NoError(t, err)
	require.NoError(t, targetImpl.InsertTargets(ctx, qAllSubmitted, []string{userOne, userTwo}))
	_, err = respondentImpl.InsertRespondent(ctx, userOne, qAllSubmitted, null.NewTime(time.Now(), true))
	require.NoError(t, err)
	_, err = respondentImpl.InsertRespondent(ctx, userTwo, qAllSubmitted, null.NewTime(time.Now(), true))
	require.NoError(t, err)

	qDraftOnly, err := questionnaireImpl.InsertQuestionnaire(ctx, "draft only", "", null.NewTime(time.Now(), false), "public", true, false, true)
	require.NoError(t, err)
	require.NoError(t, targetImpl.InsertTargets(ctx, qDraftOnly, []string{userOne}))
	_, err = respondentImpl.InsertRespondent(ctx, userOne, qDraftOnly, null.Time{})
	require.NoError(t, err)

	qDeletedResponse, err := questionnaireImpl.InsertQuestionnaire(ctx, "deleted response", "", null.NewTime(time.Now(), false), "public", true, false, true)
	require.NoError(t, err)
	require.NoError(t, targetImpl.InsertTargets(ctx, qDeletedResponse, []string{userOne}))
	deletedRespID, err := respondentImpl.InsertRespondent(ctx, userOne, qDeletedResponse, null.NewTime(time.Now(), true))
	require.NoError(t, err)
	require.NoError(t, respondentImpl.DeleteRespondent(ctx, deletedRespID))

	qPartial, err := questionnaireImpl.InsertQuestionnaire(ctx, "partial", "", null.NewTime(time.Now(), false), "public", true, false, true)
	require.NoError(t, err)
	require.NoError(t, targetImpl.InsertTargets(ctx, qPartial, []string{userOne, userTwo}))
	_, err = respondentImpl.InsertRespondent(ctx, userOne, qPartial, null.NewTime(time.Now(), true))
	require.NoError(t, err)

	qMultiSubmitted, err := questionnaireImpl.InsertQuestionnaire(ctx, "multi submitted", "", null.NewTime(time.Now(), false), "public", true, false, true)
	require.NoError(t, err)
	require.NoError(t, targetImpl.InsertTargets(ctx, qMultiSubmitted, []string{userOne}))
	_, err = respondentImpl.InsertRespondent(ctx, userOne, qMultiSubmitted, null.NewTime(time.Now(), true))
	require.NoError(t, err)
	_, err = respondentImpl.InsertRespondent(ctx, userOne, qMultiSubmitted, null.NewTime(time.Now(), true))
	require.NoError(t, err)

	qMixedDraftAndSubmitted, err := questionnaireImpl.InsertQuestionnaire(ctx, "mixed draft and submitted", "", null.NewTime(time.Now(), false), "public", true, false, true)
	require.NoError(t, err)
	require.NoError(t, targetImpl.InsertTargets(ctx, qMixedDraftAndSubmitted, []string{userOne}))
	_, err = respondentImpl.InsertRespondent(ctx, userOne, qMixedDraftAndSubmitted, null.Time{})
	require.NoError(t, err)
	_, err = respondentImpl.InsertRespondent(ctx, userOne, qMixedDraftAndSubmitted, null.NewTime(time.Now(), true))
	require.NoError(t, err)

	qNonTargetSubmitted, err := questionnaireImpl.InsertQuestionnaire(ctx, "non-target submitted", "", null.NewTime(time.Now(), false), "public", true, false, true)
	require.NoError(t, err)
	require.NoError(t, targetImpl.InsertTargets(ctx, qNonTargetSubmitted, []string{userOne}))
	_, err = respondentImpl.InsertRespondent(ctx, userTwo, qNonTargetSubmitted, null.NewTime(time.Now(), true))
	require.NoError(t, err)

	notAll, err := respondentImpl.GetNotAllRespondedQuestionnaireIDs(ctx, []int{
		qNoTargets,
		qAllSubmitted,
		qDraftOnly,
		qDeletedResponse,
		qPartial,
		qMultiSubmitted,
		qMixedDraftAndSubmitted,
		qNonTargetSubmitted,
	})
	require.NoError(t, err)

	assert.False(t, notAll[qNoTargets])
	assert.False(t, notAll[qAllSubmitted])
	assert.True(t, notAll[qDraftOnly])
	assert.True(t, notAll[qDeletedResponse])
	assert.True(t, notAll[qPartial])
	assert.False(t, notAll[qMultiSubmitted])
	assert.False(t, notAll[qMixedDraftAndSubmitted])
	assert.True(t, notAll[qNonTargetSubmitted])
}

func TestGetMyResponseGroupsTargetsAllMention(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	qAll, err := questionnaireImpl.InsertQuestionnaire(ctx, "all mention target", "", null.NewTime(time.Now(), false), "administrators", true, false, true)
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = targetImpl.DeleteTargets(context.Background(), qAll)
		_ = questionnaireImpl.DeleteQuestionnaire(context.Background(), qAll)
	})
	require.NoError(t, administratorImpl.InsertAdministrators(ctx, qAll, []string{userOne}))
	require.NoError(t, targetImpl.InsertTargets(ctx, qAll, []string{"traP"}))

	qOther, err := questionnaireImpl.InsertQuestionnaire(ctx, "other target", "", null.NewTime(time.Now(), false), "administrators", true, false, true)
	require.NoError(t, err)
	require.NoError(t, administratorImpl.InsertAdministrators(ctx, qOther, []string{userOne}))
	require.NoError(t, targetImpl.InsertTargets(ctx, qOther, []string{userThree}))

	_, err = respondentImpl.InsertRespondent(ctx, userTwo, qAll, null.NewTime(time.Now(), true))
	require.NoError(t, err)
	_, err = respondentImpl.InsertRespondent(ctx, userTwo, qOther, null.NewTime(time.Now(), true))
	require.NoError(t, err)

	groups, pageMax, err := respondentImpl.GetMyResponseGroups(ctx, userTwo, []int{qAll, qOther}, nil, 1)
	require.NoError(t, err)
	assert.Equal(t, 1, pageMax)
	require.Len(t, groups, 2)

	byQID := make(map[int]MyResponseQuestionnaireInfo, len(groups))
	for _, g := range groups {
		byQID[g.QuestionnaireInfo.QuestionnaireID] = g.QuestionnaireInfo
	}
	assert.True(t, byQID[qAll].IsTargetingMe)
	assert.False(t, byQID[qOther].IsTargetingMe)
}

func TestGetMyResponseGroupsMultipleResponsesPreserveBodies(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	qMulti, err := questionnaireImpl.InsertQuestionnaire(ctx, "multi response slice realloc", "", null.NewTime(time.Now(), false), "administrators", true, false, true)
	require.NoError(t, err)
	require.NoError(t, administratorImpl.InsertAdministrators(ctx, qMulti, []string{userOne}))
	require.NoError(t, targetImpl.InsertTargets(ctx, qMulti, []string{userTwo}))

	questionTextID, err := questionImpl.InsertQuestion(ctx, qMulti, 1, 1, "Text", "Q1", "", true)
	require.NoError(t, err)
	questionCheckID, err := questionImpl.InsertQuestion(ctx, qMulti, 1, 2, "Checkbox", "Q2", "", false)
	require.NoError(t, err)

	expectedTexts := []string{"first", "second", "third", "fourth", "fifth"}
	expectedRespIDs := make([]int, 0, len(expectedTexts))
	for _, ans := range expectedTexts {
		respID, err := respondentImpl.InsertRespondent(ctx, userTwo, qMulti, null.NewTime(time.Now(), true))
		require.NoError(t, err)
		expectedRespIDs = append(expectedRespIDs, respID)
		require.NoError(t, responseImpl.InsertResponses(ctx, respID, []*ResponseMeta{
			{QuestionID: questionTextID, Data: ans},
			{QuestionID: questionCheckID, Data: "optA"},
		}))
	}

	groups, pageMax, err := respondentImpl.GetMyResponseGroups(ctx, userTwo, []int{qMulti}, nil, 1)
	require.NoError(t, err)
	assert.Equal(t, 1, pageMax)
	require.Len(t, groups, 1)
	require.Len(t, groups[0].Responses, len(expectedTexts))

	for i, detail := range groups[0].Responses {
		assert.Equal(t, expectedRespIDs[i], detail.ResponseID)
		require.Len(t, detail.Responses, 2, "response %d lost bodies due to slice reallocation", detail.ResponseID)
		assert.Equal(t, questionTextID, detail.Responses[0].QuestionID)
		assert.Equal(t, expectedTexts[i], detail.Responses[0].Body.String)
		assert.True(t, detail.Responses[0].Body.Valid)
		assert.Equal(t, questionCheckID, detail.Responses[1].QuestionID)
		assert.Equal(t, []string{"optA"}, detail.Responses[1].OptionResponse)
	}
}

func TestStreamRespondentDetails(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	questionnaireID, err := questionnaireImpl.InsertQuestionnaire(ctx, "stream batch test", "", null.NewTime(time.Now(), false), "administrators", true, false, true)
	require.NoError(t, err)
	require.NoError(t, administratorImpl.InsertAdministrators(ctx, questionnaireID, []string{userOne}))

	qTextID, err := questionImpl.InsertQuestion(ctx, questionnaireID, 1, 1, "Text", "q1", "", true)
	require.NoError(t, err)
	qCheckID, err := questionImpl.InsertQuestion(ctx, questionnaireID, 1, 2, "Checkbox", "q2", "", false)
	require.NoError(t, err)

	const total = 120
	for i := range total {
		user := fmt.Sprintf("stream_user_%03d", i)
		respID, err := respondentImpl.InsertRespondent(ctx, user, questionnaireID, null.NewTime(time.Now(), true))
		require.NoError(t, err)
		require.NoError(t, responseImpl.InsertResponses(ctx, respID, []*ResponseMeta{
			{QuestionID: qTextID, Data: fmt.Sprintf("answer-%03d", i)},
			{QuestionID: qCheckID, Data: "optA"},
		}))
	}

	var streamed []RespondentDetail
	err = respondentImpl.StreamRespondentDetails(ctx, questionnaireID, "", false, "", nil, func(detail RespondentDetail, isAnon bool) error {
		assert.False(t, isAnon)
		streamed = append(streamed, detail)
		return nil
	})
	require.NoError(t, err)
	require.Len(t, streamed, total)
	for i, d := range streamed {
		assert.Equal(t, fmt.Sprintf("stream_user_%03d", i), d.TraqID)
		require.Len(t, d.Responses, 2)
		assert.Equal(t, fmt.Sprintf("answer-%03d", i), d.Responses[0].Body.String)
		assert.Equal(t, []string{"optA"}, d.Responses[1].OptionResponse)
	}

	all, err := respondentImpl.GetRespondentDetails(ctx, questionnaireID, "", false, "", nil)
	require.NoError(t, err)
	assert.Equal(t, all, streamed)

	var dbRespCount int64
	require.NoError(t, db.Session(&gorm.Session{NewDB: true}).Model(&Respondents{}).Where("questionnaire_id = ?", questionnaireID).Count(&dbRespCount).Error)
	assert.Equal(t, int64(total), dbRespCount)

	deletedRespIDs, err := respondentImpl.DeleteRespondentsByQuestionnaireID(ctx, questionnaireID)
	require.NoError(t, err)
	assert.Len(t, deletedRespIDs, total)
	require.NoError(t, responseImpl.DeleteResponsesByResponseIDs(ctx, deletedRespIDs))

	var remainingRespondents, remainingResponses int64
	require.NoError(t, db.Session(&gorm.Session{NewDB: true}).Model(&Respondents{}).Where("questionnaire_id = ?", questionnaireID).Count(&remainingRespondents).Error)
	require.NoError(t, db.Session(&gorm.Session{NewDB: true}).Model(&Responses{}).Where("response_id IN (?)", deletedRespIDs).Count(&remainingResponses).Error)
	assert.Zero(t, remainingRespondents)
	assert.Zero(t, remainingResponses)
}

func TestStreamRespondentDetailsSnapshotIsolation(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	questionnaireID, err := questionnaireImpl.InsertQuestionnaire(ctx, "stream snapshot test", "", null.NewTime(time.Now(), false), "administrators", true, false, true)
	require.NoError(t, err)
	qTextID, err := questionImpl.InsertQuestion(ctx, questionnaireID, 1, 1, "Text", "q1", "", false)
	require.NoError(t, err)

	for i := range 60 {
		respID, err := respondentImpl.InsertRespondent(ctx, fmt.Sprintf("snap_user_%02d", i), questionnaireID, null.NewTime(time.Now(), true))
		require.NoError(t, err)
		require.NoError(t, responseImpl.InsertResponses(ctx, respID, []*ResponseMeta{
			{QuestionID: qTextID, Data: fmt.Sprintf("v-%02d", i)},
		}))
	}

	seenCount := 0
	mutated := false
	err = respondentImpl.StreamRespondentDetails(ctx, questionnaireID, "", false, "", nil, func(detail RespondentDetail, isAnon bool) error {
		seenCount++
		assert.False(t, isAnon)
		assert.NotEmpty(t, detail.TraqID)
		if !mutated {
			mutated = true
			_, addErr := respondentImpl.InsertRespondent(context.Background(), "late_comer", questionnaireID, null.NewTime(time.Now(), true))
			if addErr != nil {
				return addErr
			}
			return db.Session(&gorm.Session{NewDB: true}).Model(&Questionnaires{}).Where("id = ?", questionnaireID).Update("is_anonymous", true).Error
		}
		return nil
	})
	require.NoError(t, err)
	assert.Equal(t, 60, seenCount, "stream should reflect consistent initial snapshot without late_comer")
}

func TestGetMyResponseGroupsExcludesUnpublishedUnlessAdmin(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	nonAdminUser := "myresp_unpub_nonadmin"
	adminUser := "myresp_unpub_admin"

	qUnpub, err := questionnaireImpl.InsertQuestionnaire(ctx, "unpublished myResponses test", "", null.NewTime(time.Now(), false), "administrators", false, false, true)
	require.NoError(t, err)
	require.NoError(t, administratorImpl.InsertAdministrators(ctx, qUnpub, []string{adminUser}))

	_, err = respondentImpl.InsertRespondent(ctx, nonAdminUser, qUnpub, null.NewTime(time.Now(), true))
	require.NoError(t, err)
	adminRespID, err := respondentImpl.InsertRespondent(ctx, adminUser, qUnpub, null.NewTime(time.Now(), true))
	require.NoError(t, err)

	nonAdminGroups, nonAdminPages, err := respondentImpl.GetMyResponseGroups(ctx, nonAdminUser, []int{qUnpub}, nil, 1)
	require.NoError(t, err)
	assert.Equal(t, 0, nonAdminPages)
	assert.Empty(t, nonAdminGroups)

	adminGroups, adminPages, err := respondentImpl.GetMyResponseGroups(ctx, adminUser, []int{qUnpub}, nil, 1)
	require.NoError(t, err)
	assert.Equal(t, 1, adminPages)
	require.Len(t, adminGroups, 1)
	assert.Equal(t, adminRespID, adminGroups[0].Responses[0].ResponseID)
}

func TestSortRespondentDetailRejectsOutOfRangeQuestionEvenWithoutResponses(t *testing.T) {
	for _, column := range []int{2, -2, math.MaxInt, math.MinInt} {
		_, err := sortRespondentDetail(column, 1, nil)
		require.Error(t, err, "column %d", column)
	}
}

func TestSortRespondentDetailNumbersKeepMissingAnswersLast(t *testing.T) {
	for _, tc := range []struct {
		name   string
		column int
		want   []int
	}{
		{"ascending", 1, []int{4, 6, 2, 5, 1, 3}},
		{"descending", -1, []int{2, 5, 6, 4, 1, 3}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			answers := []null.String{
				{}, null.StringFrom("10"), null.StringFrom(""),
				null.StringFrom("-1.5"), null.StringFrom("10.0"), null.StringFrom("0"),
			}
			var respondents []RespondentDetail
			for i, answer := range answers {
				respondents = append(respondents, RespondentDetail{
					ResponseID: i + 1,
					Responses:  []ResponseBody{{QuestionType: "Number", Body: answer}},
				})
			}

			sorted, err := sortRespondentDetail(tc.column, 1, respondents)
			require.NoError(t, err)
			var ids []int
			for _, respondent := range sorted {
				ids = append(ids, respondent.ResponseID)
			}
			require.Equal(t, tc.want, ids)
		})
	}
}

func TestInsertRespondentTransactionBoundary(t *testing.T) {
	ctx := context.Background()
	qid, err := questionnaireImpl.InsertQuestionnaire(ctx, "回答登録", "", null.Time{}, "private", true, false, false)
	require.NoError(t, err)

	rollback := errors.New("rollback test transaction")
	err = NewTransaction().Do(ctx, nil, func(txCtx context.Context) error {
		if _, err := respondentImpl.InsertRespondent(txCtx, userOne, qid, null.Time{}); err != nil {
			return err
		}
		return rollback
	})
	require.ErrorIs(t, err, rollback)

	_, err = respondentImpl.InsertRespondent(ctx, userOne, qid, null.Time{})
	require.NoError(t, err)
	_, err = respondentImpl.InsertRespondent(ctx, userOne, qid, null.TimeFrom(time.Now()))
	require.ErrorIs(t, err, ErrDuplicatedAnswered)
}

func TestInsertRespondentConcurrentCreation(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	qid, err := questionnaireImpl.InsertQuestionnaire(ctx, "同時登録", "", null.Time{}, "private", true, false, false)
	require.NoError(t, err)

	start := make(chan struct{})
	results := make(chan error, 2)
	for range 2 {
		go func() {
			<-start
			_, err := respondentImpl.InsertRespondent(ctx, userOne, qid, null.TimeFrom(time.Now()))
			results <- err
		}()
	}
	close(start)
	first, second := <-results, <-results
	if first != nil {
		first, second = second, first
	}
	require.NoError(t, first)
	require.ErrorIs(t, second, ErrDuplicatedAnswered)

	var count int64
	require.NoError(t, db.WithContext(ctx).Model(&Respondents{}).Where("questionnaire_id = ?", qid).Count(&count).Error)
	require.Equal(t, int64(1), count)
}

func TestAllowedResponsesCanCommitIndependently(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	qid, err := questionnaireImpl.InsertQuestionnaire(ctx, "複数回答", "", null.Time{}, "private", true, false, true)
	require.NoError(t, err)

	err = NewTransaction().Do(ctx, nil, func(txCtx context.Context) error {
		if _, err := respondentImpl.InsertRespondent(txCtx, userOne, qid, null.Time{}); err != nil {
			return err
		}
		// 別の接続での登録が完了するまで、先のトランザクションを開いたままにする。
		_, err := respondentImpl.InsertRespondent(ctx, userTwo, qid, null.Time{})
		return err
	})
	require.NoError(t, err)
}

func TestInsertRespondentChecksCurrentSettingsAndAnswers(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	qid, err := questionnaireImpl.InsertQuestionnaire(ctx, "設定変更", "", null.Time{}, "private", true, false, true)
	require.NoError(t, err)

	err = NewTransaction().Do(ctx, nil, func(txCtx context.Context) error {
		tx, err := getTx(txCtx)
		if err != nil {
			return err
		}
		var snapshot Questionnaires
		if err := tx.First(&snapshot, qid).Error; err != nil {
			return err
		}
		if err := questionnaireImpl.UpdateQuestionnaire(ctx, "設定変更", "", null.Time{}, "private", qid, true, false, false); err != nil {
			return err
		}
		if _, err := respondentImpl.InsertRespondent(ctx, userOne, qid, null.Time{}); err != nil {
			return err
		}
		_, err = respondentImpl.InsertRespondent(txCtx, userOne, qid, null.Time{})
		return err
	})
	require.ErrorIs(t, err, ErrDuplicatedAnswered)
}

func TestStandaloneInsertRespondentRollsBackCreationLock(t *testing.T) {
	ctx := context.Background()
	qid, err := questionnaireImpl.InsertQuestionnaire(ctx, "登録失敗", "", null.Time{}, "private", true, false, false)
	require.NoError(t, err)

	// user_traqid は VARCHAR(32)。登録用の行を作った後の INSERT を失敗させる。
	_, err = respondentImpl.InsertRespondent(ctx, strings.Repeat("x", 33), qid, null.Time{})
	require.Error(t, err)
	var count int64
	require.NoError(t, db.Model(&respondentCreationLock{}).Where("questionnaire_id = ?", qid).Count(&count).Error)
	require.Zero(t, count)
	require.NoError(t, db.Model(&Respondents{}).Where("questionnaire_id = ?", qid).Count(&count).Error)
	require.Zero(t, count)
}
