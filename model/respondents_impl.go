package model

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"gopkg.in/guregu/null.v4"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Respondent RespondentRepositoryの実装
type Respondent struct{}

// NewRespondent Respondentのコンストラクター
func NewRespondent() *Respondent {
	return new(Respondent)
}

// Respondents respondentsテーブルの構造体
type Respondents struct {
	ResponseID      int            `json:"responseID" gorm:"column:response_id;type:int(11) AUTO_INCREMENT;not null;primaryKey"`
	QuestionnaireID int            `json:"questionnaireID" gorm:"type:int(11);not null;index:idx_respondents_user_deleted_qid,priority:3;index:idx_respondents_qid_user_deleted_submitted,priority:1"`
	UserTraqid      string         `json:"user_traq_id,omitempty" gorm:"type:varchar(32);size:32;default:NULL;index:idx_respondents_user_deleted_qid,priority:1;index:idx_respondents_qid_user_deleted_submitted,priority:2"`
	ModifiedAt      time.Time      `json:"modified_at,omitempty" gorm:"type:timestamp;not null;default:CURRENT_TIMESTAMP"`
	SubmittedAt     null.Time      `json:"submitted_at,omitempty" gorm:"type:TIMESTAMP NULL;default:NULL;index:idx_respondents_qid_user_deleted_submitted,priority:4"`
	DeletedAt       gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"type:TIMESTAMP NULL;default:NULL;index:idx_respondents_deleted_at;index:idx_respondents_user_deleted_qid,priority:2;index:idx_respondents_qid_user_deleted_submitted,priority:3"`
	Responses       []Responses    `json:"-"  gorm:"foreignKey:ResponseID;references:ResponseID"`
}

// BeforeCreate insert時に自動でmodifiedAt更新
func (r *Respondents) BeforeCreate(_ *gorm.DB) error {
	r.ModifiedAt = time.Now()

	return nil
}

// BeforeUpdate Update時に自動でmodified_atを現在時刻に
func (r *Respondents) BeforeUpdate(_ *gorm.DB) error {
	r.ModifiedAt = time.Now()

	return nil
}

// RespondentInfo 回答とその周辺情報の構造体
type RespondentInfo struct {
	Title        string    `json:"questionnaire_title"`
	Description  string    `json:"description"`
	ResTimeLimit null.Time `json:"res_time_limit"`
	Respondents
}

// RespondentDetail 回答の詳細情報の構造体
type RespondentDetail struct {
	ResponseID      int            `json:"responseID,omitempty"`
	TraqID          string         `json:"traqID,omitempty"`
	QuestionnaireID int            `json:"questionnaireID,omitempty"`
	SubmittedAt     null.Time      `json:"submitted_at,omitempty"`
	ModifiedAt      time.Time      `json:"modified_at,omitempty"`
	Responses       []ResponseBody `json:"body"`
}

// InsertRespondent 回答の追加
func (*Respondent) InsertRespondent(ctx context.Context, userID string, questionnaireID int, submittedAt null.Time) (int, error) {
	if hasActiveTx(ctx) {
		return insertRespondentTx(ctx, userID, questionnaireID, submittedAt)
	}

	var id int
	// 未回答時のギャップロックは不要。同じアンケートへの登録は専用の行で調停する。
	err := NewTransaction().Do(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted}, func(txCtx context.Context) error {
		var err error
		id, err = insertRespondentTx(txCtx, userID, questionnaireID, submittedAt)
		return err
	})
	if err != nil {
		return 0, err
	}
	return id, nil
}

func insertRespondentTx(ctx context.Context, userID string, questionnaireID int, submittedAt null.Time) (int, error) {
	// 設定の変更と回答の登録で同じ親行を先にロックする。
	questionnaire, err := NewQuestionnaire().LockQuestionnaireForResponse(ctx, questionnaireID)
	if err != nil {
		return 0, err
	}
	db, err := getTx(ctx)
	if err != nil {
		return 0, fmt.Errorf("failed to get tx: %w", err)
	}

	var respondent Respondents
	if submittedAt.Valid {
		respondent = Respondents{
			QuestionnaireID: questionnaireID,
			UserTraqid:      userID,
			SubmittedAt:     submittedAt,
		}
	} else {
		respondent = Respondents{
			QuestionnaireID: questionnaireID,
			UserTraqid:      userID,
		}
	}

	if !questionnaire.IsDuplicateAnswerAllowed {
		// 初回は行を作成し、以降は同じ主キーへの更新で先行する登録の完了を待つ。
		err = db.Exec(currentReadStatement+"INSERT INTO respondent_creation_locks (questionnaire_id) VALUES (?) ON DUPLICATE KEY UPDATE questionnaire_id = VALUES(questionnaire_id)", questionnaireID).Error
		if err != nil {
			return 0, fmt.Errorf("failed to serialize respondent creation: %w", err)
		}

		// 呼び出し元のトランザクションで既に読み取りが行われていても現在の状態を確認する。
		result := db.Raw(currentReadStatement+
			"SELECT response_id FROM respondents WHERE questionnaire_id = ? AND user_traqid = ? AND deleted_at IS NULL LIMIT 1 FOR UPDATE", questionnaireID, userID).
			Find(&Respondents{})
		if result.Error != nil {
			return 0, fmt.Errorf("failed to check duplicate answer: %w", result.Error)
		}
		if result.RowsAffected != 0 {
			return 0, ErrDuplicatedAnswered
		}
	}

	err = db.Create(&respondent).Error
	if err != nil {
		return 0, fmt.Errorf("failed to insert a respondent record: %w", err)
	}

	return respondent.ResponseID, nil

}

// UpdateSubmittedAt 投稿日時更新
func (*Respondent) UpdateSubmittedAt(ctx context.Context, responseID int) error {
	db, err := getTx(ctx)
	if err != nil {
		return fmt.Errorf("failed to get tx: %w", err)
	}

	err = db.
		Model(&Respondents{}).
		Where("response_id = ?", responseID).
		Update("submitted_at", time.Now()).Error
	if err != nil {
		return fmt.Errorf("failed to update response's submitted_at: %w", err)
	}

	return nil
}

// UpdateModifiedAt 編集日時更新
func (*Respondent) UpdateModifiedAt(ctx context.Context, responseID int) error {
	db, err := getTx(ctx)
	if err != nil {
		return fmt.Errorf("failed to get tx: %w", err)
	}

	err = db.
		Model(&Respondents{}).
		Where("response_id = ?", responseID).
		Update("modified_at", time.Now()).Error
	if err != nil {
		return fmt.Errorf("failed to update response's modified_at: %w", err)
	}

	return nil
}

// DeleteRespondent 回答の削除
func (*Respondent) DeleteRespondent(ctx context.Context, responseID int) error {
	db, err := getTx(ctx)
	if err != nil {
		return fmt.Errorf("failed to get tx: %w", err)
	}

	result := db.
		Where("response_id = ?", responseID).
		Delete(&Respondents{})
	if err := result.Error; err != nil {
		return fmt.Errorf("failed to delete respondent: %w", err)
	}

	if result.RowsAffected == 0 {
		return ErrNoRecordDeleted
	}

	return nil
}

func (*Respondent) DeleteRespondentsByQuestionnaireID(ctx context.Context, questionnaireID int) ([]int, error) {
	db, err := getTx(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get tx: %w", err)
	}

	var responseIDs []int
	if err := db.
		Model(&Respondents{}).
		Where("questionnaire_id = ?", questionnaireID).
		Pluck("response_id", &responseIDs).Error; err != nil {
		return nil, fmt.Errorf("failed to get respondent ids: %w", err)
	}
	if len(responseIDs) == 0 {
		return nil, nil
	}

	if err := db.
		Where("questionnaire_id = ?", questionnaireID).
		Delete(&Respondents{}).Error; err != nil {
		return nil, fmt.Errorf("failed to delete respondents: %w", err)
	}

	return responseIDs, nil
}

// CheckRespondentByResponseID 回答者かどうかの確認
func (*Respondent) GetRespondent(ctx context.Context, responseID int) (*Respondents, error) {
	db, err := getTx(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get tx: %w", err)
	}

	var respondent Respondents

	err = db.
		Where("response_id = ?", responseID).
		First(&respondent).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrRecordNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get response: %w", err)
	}

	return &respondent, nil
}

func (*Respondent) LockRespondentForUpdate(ctx context.Context, responseID int) (*Respondents, error) {
	db, err := getTx(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get tx: %w", err)
	}

	var respondent Respondents
	err = db.
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("response_id = ?", responseID).
		First(&respondent).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrRecordNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to lock respondent: %w", err)
	}

	return &respondent, nil
}

// GetRespondentInfos ユーザーの回答とその周辺情報一覧の取得
func (*Respondent) GetRespondentInfos(ctx context.Context, userID string, questionnaireIDs ...int) ([]RespondentInfo, error) {
	db, err := getTx(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get tx: %w", err)
	}

	respondentInfos := []RespondentInfo{}

	query := db.
		Table("respondents").
		Joins("LEFT OUTER JOIN questionnaires ON respondents.questionnaire_id = questionnaires.id").
		Order("respondents.submitted_at DESC").
		Where("user_traqid = ? AND respondents.deleted_at IS NULL AND questionnaires.deleted_at IS NULL", userID)

	if len(questionnaireIDs) != 0 {
		query = query.Where("questionnaire_id IN (?)", questionnaireIDs)
	}

	err = query.
		Select("respondents.questionnaire_id, respondents.response_id, respondents.modified_at, respondents.submitted_at, questionnaires.title, questionnaires.description, questionnaires.res_time_limit").
		Find(&respondentInfos).Error
	if err != nil {
		return nil, fmt.Errorf("failed to get my responses: %w", err)
	}

	return respondentInfos, nil
}

// GetRespondentDetail 回答のIDから回答の詳細情報を取得
func (*Respondent) GetRespondentDetail(ctx context.Context, responseID int) (RespondentDetail, error) {
	db, err := getTx(ctx)
	if err != nil {
		return RespondentDetail{}, fmt.Errorf("failed to get tx: %w", err)
	}

	respondent := Respondents{}

	err = db.
		Session(&gorm.Session{}).
		Where("respondents.response_id = ?", responseID).
		Select("QuestionnaireID", "UserTraqid", "ModifiedAt", "SubmittedAt").
		Take(&respondent).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return RespondentDetail{}, ErrRecordNotFound
	}
	if err != nil {
		return RespondentDetail{}, fmt.Errorf("failed to get respondent: %w", err)
	}

	questions := []Questions{}
	err = db.
		Where("questionnaire_id = ?", respondent.QuestionnaireID).
		Preload("Responses", func(db *gorm.DB) *gorm.DB {
			return db.
				Select("QuestionID", "Body").
				Where("response_id = ?", responseID)
		}).
		Select("ID", "Type").
		Order("question_num").
		Find(&questions).Error
	if err != nil {
		return RespondentDetail{}, fmt.Errorf("failed to get questions: %w", err)
	}

	respondentDetail := RespondentDetail{
		ResponseID:      responseID,
		TraqID:          respondent.UserTraqid,
		QuestionnaireID: respondent.QuestionnaireID,
		ModifiedAt:      respondent.ModifiedAt,
		SubmittedAt:     respondent.SubmittedAt,
	}

	for _, question := range questions {
		bodies := make([]string, 0, len(question.Responses))
		for _, response := range question.Responses {
			if response.Body.Valid {
				bodies = append(bodies, response.Body.String)
			}
		}
		respondentDetail.Responses = append(respondentDetail.Responses, newResponseBody(question, bodies))
	}

	return respondentDetail, nil
}

const respondentStreamBatchSize = 50

// newResponseBody 質問への回答本文(NULLを除いたもの)から回答詳細の1項目を組み立てる。
// 選択式は未回答なら空配列、それ以外は未回答なら null になる
func newResponseBody(question Questions, bodies []string) ResponseBody {
	responseBody := ResponseBody{
		QuestionID:   question.ID,
		QuestionType: question.Type,
	}
	switch question.Type {
	case "MultipleChoice", "Checkbox", "Dropdown":
		if bodies == nil {
			bodies = []string{}
		}
		responseBody.OptionResponse = bodies
	default:
		if len(bodies) == 0 {
			responseBody.Body = null.NewString("", false)
		} else {
			responseBody.Body = null.StringFrom(bodies[0])
		}
	}
	return responseBody
}

func buildBatchRespondentDetails(
	db *gorm.DB,
	questionnaireID int,
	isAnonymous bool,
	questions []Questions,
	batch []Respondents,
) ([]RespondentDetail, error) {
	responseIDs := make([]int, len(batch))
	for i, respondent := range batch {
		responseIDs[i] = respondent.ResponseID
	}

	responses := []Responses{}
	if err := db.
		Where("response_id IN (?)", responseIDs).
		Select("ResponseID", "QuestionID", "Body").
		Find(&responses).Error; err != nil {
		return nil, fmt.Errorf("failed to get responses: %w", err)
	}

	bodyByResponseAndQuestion := make(map[int]map[int][]string, len(batch))
	for _, resp := range responses {
		if !resp.Body.Valid {
			continue
		}
		qMap := bodyByResponseAndQuestion[resp.ResponseID]
		if qMap == nil {
			qMap = make(map[int][]string)
			bodyByResponseAndQuestion[resp.ResponseID] = qMap
		}
		qMap[resp.QuestionID] = append(qMap[resp.QuestionID], resp.Body.String)
	}

	details := make([]RespondentDetail, 0, len(batch))
	for _, respondent := range batch {
		r := RespondentDetail{
			ResponseID:      respondent.ResponseID,
			QuestionnaireID: questionnaireID,
			SubmittedAt:     respondent.SubmittedAt,
			ModifiedAt:      respondent.ModifiedAt,
			Responses:       make([]ResponseBody, 0, len(questions)),
		}
		if !isAnonymous {
			r.TraqID = respondent.UserTraqid
		}

		qMap := bodyByResponseAndQuestion[respondent.ResponseID]
		for _, question := range questions {
			var responseBodies []string
			if qMap != nil {
				responseBodies = qMap[question.ID]
			}

			r.Responses = append(r.Responses, newResponseBody(question, responseBodies))
		}

		details = append(details, r)
	}

	return details, nil
}

func (r *Respondent) StreamRespondentDetails(
	ctx context.Context,
	questionnaireID int,
	sort string,
	onlyMyResponse bool,
	userID string,
	isDraft *bool,
	yield func(RespondentDetail, bool) error,
) error {
	if !hasActiveTx(ctx) {
		// ストリーム途中で is_anonymous 変更や回答編集が混在しないよう、単一の REPEATABLE READ スナップショット内で読み切る
		return NewTransaction().Do(ctx, &sql.TxOptions{
			Isolation: sql.LevelRepeatableRead,
			ReadOnly:  true,
		}, func(txCtx context.Context) error {
			return r.streamRespondentDetailsTx(txCtx, questionnaireID, sort, onlyMyResponse, userID, isDraft, yield)
		})
	}
	return r.streamRespondentDetailsTx(ctx, questionnaireID, sort, onlyMyResponse, userID, isDraft, yield)
}

func (*Respondent) streamRespondentDetailsTx(
	ctx context.Context,
	questionnaireID int,
	sort string,
	onlyMyResponse bool,
	userID string,
	isDraft *bool,
	yield func(RespondentDetail, bool) error,
) error {
	db, err := getTx(ctx)
	if err != nil {
		return fmt.Errorf("failed to get tx: %w", err)
	}

	respondents := []Respondents{}

	query := db.
		Session(&gorm.Session{}).
		Where("respondents.questionnaire_id = ?", questionnaireID).
		Select("ResponseID", "UserTraqid", "ModifiedAt", "SubmittedAt")
	if onlyMyResponse {
		query = query.Where("user_traqid = ?", userID)
	}
	if isDraft != nil {
		if *isDraft {
			query = query.Where("submitted_at IS NULL")
		} else {
			query = query.Where("submitted_at IS NOT NULL")
		}
	}

	query, sortNum, err := setRespondentsOrder(query, sort)
	if err != nil {
		return fmt.Errorf("failed to set order: %w", err)
	}

	err = query.
		Find(&respondents).Error
	if err != nil {
		return fmt.Errorf("failed to get respondents: %w", err)
	}

	if len(respondents) == 0 {
		return nil
	}

	isAnonymous, err := NewQuestionnaire().GetResponseIsAnonymousByQuestionnaireID(ctx, questionnaireID)
	if err != nil {
		return fmt.Errorf("failed to get response is anonymous by questionnaire id: %w", err)
	}

	questions := []Questions{}
	err = db.
		Where("questionnaire_id = ?", questionnaireID).
		Order("question_num").
		Select("ID", "Type").
		Find(&questions).Error
	if err != nil {
		return fmt.Errorf("failed to get questions: %w", err)
	}

	if sortNum == 0 {
		for start := 0; start < len(respondents); start += respondentStreamBatchSize {
			end := min(start+respondentStreamBatchSize, len(respondents))
			batchDetails, err := buildBatchRespondentDetails(db, questionnaireID, isAnonymous, questions, respondents[start:end])
			if err != nil {
				return err
			}
			for i := range batchDetails {
				if err := yield(batchDetails[i], isAnonymous); err != nil {
					return err
				}
				batchDetails[i] = RespondentDetail{}
			}
		}
		return nil
	}

	allDetails := make([]RespondentDetail, 0, len(respondents))
	for start := 0; start < len(respondents); start += respondentStreamBatchSize {
		end := min(start+respondentStreamBatchSize, len(respondents))
		batchDetails, err := buildBatchRespondentDetails(db, questionnaireID, isAnonymous, questions, respondents[start:end])
		if err != nil {
			return err
		}
		allDetails = append(allDetails, batchDetails...)
	}

	allDetails, err = sortRespondentDetail(sortNum, len(questions), allDetails)
	if err != nil {
		return fmt.Errorf("failed to sort RespondentDetails: %w", err)
	}

	for i := range allDetails {
		if err := yield(allDetails[i], isAnonymous); err != nil {
			return err
		}
		allDetails[i] = RespondentDetail{}
	}

	return nil
}

func (r *Respondent) GetRespondentDetails(ctx context.Context, questionnaireID int, sort string, onlyMyResponse bool, userID string, isDraft *bool) ([]RespondentDetail, error) {
	respondentDetails := []RespondentDetail{}
	err := r.StreamRespondentDetails(ctx, questionnaireID, sort, onlyMyResponse, userID, isDraft, func(detail RespondentDetail, _ bool) error {
		respondentDetails = append(respondentDetails, detail)
		return nil
	})
	if err != nil {
		return nil, err
	}

	return respondentDetails, nil
}

type myResponseGroupRow struct {
	QuestionnaireID int       `gorm:"column:questionnaire_id"`
	Title           string    `gorm:"column:title"`
	CreatedAt       time.Time `gorm:"column:created_at"`
	ModifiedAt      time.Time `gorm:"column:modified_at"`
	ResTimeLimit    null.Time `gorm:"column:res_time_limit"`
	IsAnonymous     bool      `gorm:"column:is_anonymous"`
	IsTargetingMe   bool      `gorm:"column:is_targeting_me"`
	FirstResponseID int       `gorm:"column:first_response_id"`
}

func buildMyResponseBaseQuery(db *gorm.DB, userID string, questionnaireIDs []int, isDraft *bool) *gorm.DB {
	query := db.
		Table("respondents").
		Joins("INNER JOIN questionnaires ON respondents.questionnaire_id = questionnaires.id").
		Where(
			"respondents.deleted_at IS NULL AND questionnaires.deleted_at IS NULL AND respondents.user_traqid = ? AND (questionnaires.is_published = ? OR EXISTS (SELECT 1 FROM administrators WHERE administrators.questionnaire_id = questionnaires.id AND administrators.user_traqid = ?))",
			userID, true, userID,
		)

	if questionnaireIDs != nil {
		query = query.Where("respondents.questionnaire_id IN (?)", questionnaireIDs)
	}

	if isDraft != nil {
		if *isDraft {
			query = query.Where("respondents.submitted_at IS NULL")
		} else {
			query = query.Where("respondents.submitted_at IS NOT NULL")
		}
	}

	return query
}

// GetMyResponseGroups 自分の回答をアンケートごとにまとめて取得
func (*Respondent) GetMyResponseGroups(ctx context.Context, userID string, questionnaireIDs []int, isDraft *bool, pageNum int) ([]MyResponseGroup, int, error) {
	db, err := getTx(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get transaction: %w", err)
	}

	baseQuery := buildMyResponseBaseQuery(db, userID, questionnaireIDs, isDraft)

	var count int64
	err = baseQuery.
		Session(&gorm.Session{}).
		Distinct("respondents.questionnaire_id").
		Count(&count).Error
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count my response questionnaires: %w", err)
	}

	if count == 0 {
		return []MyResponseGroup{}, 0, nil
	}

	pageMax := (int(count) + 19) / 20
	if pageNum > pageMax {
		return nil, 0, ErrTooLargePageNum
	}

	groupRows := []myResponseGroupRow{}
	groupQuery := buildMyResponseBaseQuery(db, userID, questionnaireIDs, isDraft).
		Select(
			"respondents.questionnaire_id, questionnaires.title, questionnaires.created_at, questionnaires.modified_at, questionnaires.res_time_limit, questionnaires.is_anonymous, "+
				"EXISTS(SELECT 1 FROM targets WHERE targets.questionnaire_id = questionnaires.id AND (targets.user_traqid = ? OR targets.user_traqid = 'traP')) AS is_targeting_me, "+
				"MIN(respondents.response_id) AS first_response_id",
			userID,
		).
		Group("respondents.questionnaire_id, questionnaires.id, questionnaires.title, questionnaires.created_at, questionnaires.modified_at, questionnaires.res_time_limit, questionnaires.is_anonymous").
		Order("first_response_id")

	err = groupQuery.
		Limit(20).
		Offset((pageNum - 1) * 20).
		Find(&groupRows).Error
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get my response groups: %w", err)
	}

	if len(groupRows) == 0 {
		return []MyResponseGroup{}, pageMax, nil
	}

	groups := make([]MyResponseGroup, 0, len(groupRows))
	groupIndexByQuestionnaireID := make(map[int]int, len(groupRows))
	pageQuestionnaireIDs := make([]int, 0, len(groupRows))
	for i, row := range groupRows {
		groups = append(groups, MyResponseGroup{
			QuestionnaireInfo: MyResponseQuestionnaireInfo{
				QuestionnaireID:     row.QuestionnaireID,
				Title:               row.Title,
				CreatedAt:           row.CreatedAt,
				ModifiedAt:          row.ModifiedAt,
				ResponseDueDateTime: row.ResTimeLimit,
				IsAnonymous:         row.IsAnonymous,
				IsTargetingMe:       row.IsTargetingMe,
			},
			Responses: []RespondentDetail{},
		})
		groupIndexByQuestionnaireID[row.QuestionnaireID] = i
		pageQuestionnaireIDs = append(pageQuestionnaireIDs, row.QuestionnaireID)
	}

	respondents := []Respondents{}
	respondentQuery := db.
		Session(&gorm.Session{}).
		Where("respondents.deleted_at IS NULL AND respondents.user_traqid = ? AND respondents.questionnaire_id IN (?)", userID, pageQuestionnaireIDs).
		Select("ResponseID", "QuestionnaireID", "UserTraqid", "ModifiedAt", "SubmittedAt")
	if isDraft != nil {
		if *isDraft {
			respondentQuery = respondentQuery.Where("submitted_at IS NULL")
		} else {
			respondentQuery = respondentQuery.Where("submitted_at IS NOT NULL")
		}
	}
	respondentQuery = respondentQuery.Order("response_id")

	err = respondentQuery.Find(&respondents).Error
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get respondents for my response groups: %w", err)
	}

	if len(respondents) == 0 {
		return groups, pageMax, nil
	}

	type responseDetailPos struct {
		responseID int
		groupIdx   int
		respIdx    int
	}
	responseIDs := make([]int, 0, len(respondents))
	positionsByQuestionnaireID := make(map[int][]responseDetailPos, len(groupRows))
	for _, respondent := range respondents {
		groupIdx := groupIndexByQuestionnaireID[respondent.QuestionnaireID]
		groups[groupIdx].Responses = append(groups[groupIdx].Responses, RespondentDetail{
			ResponseID:      respondent.ResponseID,
			TraqID:          respondent.UserTraqid,
			QuestionnaireID: respondent.QuestionnaireID,
			ModifiedAt:      respondent.ModifiedAt,
			SubmittedAt:     respondent.SubmittedAt,
			Responses:       []ResponseBody{},
		})
		responseIDs = append(responseIDs, respondent.ResponseID)
		positionsByQuestionnaireID[respondent.QuestionnaireID] = append(positionsByQuestionnaireID[respondent.QuestionnaireID], responseDetailPos{
			responseID: respondent.ResponseID,
			groupIdx:   groupIdx,
			respIdx:    len(groups[groupIdx].Responses) - 1,
		})
	}

	questions := []Questions{}
	err = db.
		Preload("Responses", func(db *gorm.DB) *gorm.DB {
			return db.
				Select("ResponseID", "QuestionID", "Body").
				Where("response_id IN (?)", responseIDs)
		}).
		Where("questionnaire_id IN (?)", pageQuestionnaireIDs).
		Order("questionnaire_id").
		Order("question_num").
		Select("ID", "QuestionnaireID", "QuestionNum", "Type").
		Find(&questions).Error
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get questions for my response groups: %w", err)
	}

	for _, question := range questions {
		responseBodyMap := make(map[int][]string)
		for _, response := range question.Responses {
			if response.Body.Valid {
				responseBodyMap[response.ResponseID] = append(responseBodyMap[response.ResponseID], response.Body.String)
			}
		}

		for _, pos := range positionsByQuestionnaireID[question.QuestionnaireID] {
			respondentDetail := &groups[pos.groupIdx].Responses[pos.respIdx]
			respondentDetail.Responses = append(respondentDetail.Responses, newResponseBody(question, responseBodyMap[pos.responseID]))
		}
	}

	return groups, pageMax, nil
}

// GetRespondentsUserIDs 回答者のユーザーID取得
func (*Respondent) GetRespondentsUserIDs(ctx context.Context, questionnaireIDs []int) ([]Respondents, error) {
	db, err := getTx(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get tx: %w", err)
	}

	respondents := []Respondents{}

	err = db.
		Where("questionnaire_id IN (?)", questionnaireIDs).
		Select("questionnaire_id, user_traqid").
		Find(&respondents).Error
	if err != nil {
		return nil, fmt.Errorf("failed to get respondents:%w", err)
	}

	return respondents, nil
}

func (*Respondent) GetNotAllRespondedQuestionnaireIDs(ctx context.Context, questionnaireIDs []int) (map[int]bool, error) {
	if len(questionnaireIDs) == 0 {
		return map[int]bool{}, nil
	}

	db, err := getTx(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get tx: %w", err)
	}

	var notAllIDs []int
	err = db.Raw(
		"SELECT DISTINCT t.questionnaire_id "+
			"FROM targets t "+
			"WHERE t.questionnaire_id IN (?) "+
			"AND NOT EXISTS ("+
			"SELECT 1 "+
			"FROM respondents r "+
			"WHERE r.questionnaire_id = t.questionnaire_id "+
			"AND r.user_traqid = t.user_traqid "+
			"AND r.deleted_at IS NULL "+
			"AND r.submitted_at IS NOT NULL"+
			")",
		questionnaireIDs,
	).Scan(&notAllIDs).Error
	if err != nil {
		return nil, fmt.Errorf("failed to get not all responded questionnaire ids: %w", err)
	}

	result := make(map[int]bool, len(notAllIDs))
	for _, id := range notAllIDs {
		result[id] = true
	}

	return result, nil
}

// GetMyResponses 自分のすべての回答を取得
func (*Respondent) GetMyResponseIDs(ctx context.Context, sort string, userID string, questionnaireIDs []int, isDraft *bool) ([]int, error) {
	db, err := getTx(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get transaction: %w", err)
	}

	responsesID := []int{}
	query := db.Model(&Respondents{}).
		Where("deleted_at IS NULL AND user_traqid = ?", userID).
		Select("response_id")

	if questionnaireIDs != nil {
		query = query.Where("questionnaire_id IN (?)", questionnaireIDs)
	}

	if isDraft != nil {
		if *isDraft {
			query = query.Where("submitted_at IS NULL")
		} else {
			query = query.Where("submitted_at IS NOT NULL")
		}
	}

	query, _, err = setRespondentsOrder(query, sort)
	if err != nil {
		return nil, fmt.Errorf("failed to set respondents order: %w", err)
	}

	err = query.Select("respondents.response_id").Find(&responsesID).Error
	if err != nil {
		return nil, fmt.Errorf("failed to get responsesID: %w", err)
	}

	return responsesID, nil
}

// CheckRespondent 回答者かどうかの確認
func (*Respondent) CheckRespondent(ctx context.Context, userID string, questionnaireID int) (bool, error) {
	db, err := getTx(ctx)
	if err != nil {
		return false, fmt.Errorf("failed to get tx: %w", err)
	}

	err = db.
		Where("user_traqid = ? AND questionnaire_id = ?", userID, questionnaireID).
		First(&Respondents{}).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("failed to get response: %w", err)
	}

	return true, nil
}

func setRespondentsOrder(query *gorm.DB, sort string) (*gorm.DB, int, error) {
	var sortNum int
	switch sort {
	case "traqid":
		query = query.Order("user_traqid")
	case "-traqid":
		query = query.Order("user_traqid DESC")
	case "submitted_at":
		query = query.Order("submitted_at")
	case "-submitted_at":
		query = query.Order("submitted_at DESC")
	case "modified_at":
		query = query.Order("modified_at")
	case "-modified_at":
		query = query.Order("modified_at DESC")
	case "":
	default:
		var err error
		sortNum, err = strconv.Atoi(sort)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to convert sort param to int: %w", err)
		}
	}

	query = query.Order("response_id")

	return query, sortNum, nil
}

func numericAnswer(body null.String) (float64, bool) {
	value, err := strconv.ParseFloat(body.String, 64)
	return value, body.Valid && err == nil && !math.IsNaN(value)
}

// compareAnswers 同じ設問への2つの回答について、それぞれ回答済みかどうかと、両方回答済みのときの大小を返す
func compareAnswers(a, b ResponseBody) (answeredA bool, answeredB bool, order int) {
	switch a.QuestionType {
	case "Number":
		numA, okA := numericAnswer(a.Body)
		numB, okB := numericAnswer(b.Body)
		return okA, okB, cmp.Compare(numA, numB)
	case "MultipleChoice", "Checkbox", "Dropdown":
		return len(a.OptionResponse) > 0, len(b.OptionResponse) > 0,
			strings.Compare(strings.Join(a.OptionResponse, ", "), strings.Join(b.OptionResponse, ", "))
	default:
		return a.Body.String != "", b.Body.String != "", strings.Compare(a.Body.String, b.Body.String)
	}
}

func sortRespondentDetail(sortNum int, questionNum int, respondentDetails []RespondentDetail) ([]RespondentDetail, error) {
	if sortNum == 0 {
		return respondentDetails, nil
	}
	if sortNum > questionNum || sortNum < -questionNum {
		return nil, fmt.Errorf("sort param is too large: %d", sortNum)
	}
	sortNumAbs := sortNum
	if sortNumAbs < 0 {
		sortNumAbs = -sortNumAbs
	}

	sort.SliceStable(respondentDetails, func(i, j int) bool {
		answeredI, answeredJ, order := compareAnswers(
			respondentDetails[i].Responses[sortNumAbs-1],
			respondentDetails[j].Responses[sortNumAbs-1],
		)
		// 未回答は昇順・降順どちらでも末尾に置く
		if !answeredI || !answeredJ {
			return answeredI && !answeredJ
		}
		if sortNum < 0 {
			return order > 0
		}
		return order < 0
	})

	return respondentDetails, nil
}
