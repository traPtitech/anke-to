package model

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"time"

	"github.com/google/uuid"
	"gopkg.in/guregu/null.v4"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Questionnaire QuestionnaireRepositoryの実装
type Questionnaire struct{}

// NewQuestionnaire Questionnaireのコンストラクター
func NewQuestionnaire() *Questionnaire {
	return new(Questionnaire)
}

// Questionnaires questionnairesテーブルの構造体
type Questionnaires struct {
	ID                       int                   `json:"questionnaireID" gorm:"type:int(11) AUTO_INCREMENT;not null;primaryKey"`
	Title                    string                `json:"title"           gorm:"type:varchar(1024);size:1024;not null"`
	Description              string                `json:"description"     gorm:"type:text;not null"`
	ResTimeLimit             null.Time             `json:"res_time_limit,omitempty"  gorm:"type:TIMESTAMP NULL;default:NULL;"`
	DeletedAt                gorm.DeletedAt        `json:"-"      gorm:"type:TIMESTAMP NULL;default:NULL;index:idx_questionnaires_deleted_at"`
	ResSharedTo              string                `json:"res_shared_to"   gorm:"type:char(30);size:30;not null;default:administrators"`
	CreatedAt                time.Time             `json:"created_at"      gorm:"type:timestamp;not null;default:CURRENT_TIMESTAMP"`
	ModifiedAt               time.Time             `json:"modified_at"     gorm:"type:timestamp;not null;default:CURRENT_TIMESTAMP"`
	Administrators           []Administrators      `json:"-"  gorm:"foreignKey:QuestionnaireID"`
	AdministratorUsers       []AdministratorUsers  `json:"-" gorm:"foreignKey:QuestionnaireID"`
	AdministratorGroups      []AdministratorGroups `json:"-" gorm:"foreignKey:QuestionnaireID"`
	Targets                  []Targets             `json:"-"  gorm:"foreignKey:QuestionnaireID"`
	TargetUsers              []TargetUsers         `json:"-" gorm:"foreignKey:QuestionnaireID"`
	TargetGroups             []TargetGroups        `json:"-" gorm:"foreignKey:QuestionnaireID"`
	Questions                []Questions           `json:"-"  gorm:"foreignKey:QuestionnaireID"`
	Respondents              []Respondents         `json:"-"  gorm:"foreignKey:QuestionnaireID"`
	IsPublished              bool                  `json:"is_published" gorm:"type:boolean;not null;default:false"`
	IsAnonymous              bool                  `json:"is_anonymous" gorm:"type:boolean;not null;default:false"`
	IsDuplicateAnswerAllowed bool                  `json:"is_duplicate_answer_allowed" gorm:"type:boolean;not null;default:false"`
}

// BeforeCreate Update時に自動でmodified_atを現在時刻に
func (questionnaire *Questionnaires) BeforeCreate(_ *gorm.DB) error {
	now := time.Now()
	questionnaire.ModifiedAt = now
	questionnaire.CreatedAt = now

	return nil
}

// BeforeUpdate Update時に自動でmodified_atを現在時刻に
func (questionnaire *Questionnaires) BeforeUpdate(_ *gorm.DB) error {
	questionnaire.ModifiedAt = time.Now()

	return nil
}

// QuestionnaireInfo Questionnaireにtargetかの情報追加
type QuestionnaireInfo struct {
	Questionnaires
	IsTargeted          bool `json:"is_targeted" gorm:"type:boolean"`
	IsAdministratedByMe bool `json:"is_administrated_by_me" gorm:"type:boolean"`
}

// QuestionnaireDetail Questionnaireの詳細
type QuestionnaireDetail struct {
	Targets        []string
	Respondents    []string
	Administrators []string
	Questionnaires
}

// TargettedQuestionnaire targetになっているアンケートの情報
type TargettedQuestionnaire struct {
	Questionnaires
	RespondedAt null.Time `json:"responded_at"`
	HasResponse bool      `json:"has_response"`
}

type ResponseReadPrivilegeInfo struct {
	ResSharedTo     string
	IsPublished     bool
	IsAdministrator bool
	IsRespondent    bool
}

// InsertQuestionnaire アンケートの追加
func (*Questionnaire) InsertQuestionnaire(ctx context.Context, title string, description string, resTimeLimit null.Time, resSharedTo string, isPublished bool, isAnonymous bool, isDuplicateAnswerAllowed bool) (int, error) {
	db, err := getTx(ctx)
	if err != nil {
		return 0, fmt.Errorf("failed to get tx: %w", err)
	}

	var questionnaire Questionnaires
	if !resTimeLimit.Valid {
		questionnaire = Questionnaires{
			Title:                    title,
			Description:              description,
			ResSharedTo:              resSharedTo,
			IsPublished:              isPublished,
			IsAnonymous:              isAnonymous,
			IsDuplicateAnswerAllowed: isDuplicateAnswerAllowed,
		}
	} else {
		questionnaire = Questionnaires{
			Title:                    title,
			Description:              description,
			ResTimeLimit:             resTimeLimit,
			ResSharedTo:              resSharedTo,
			IsPublished:              isPublished,
			IsAnonymous:              isAnonymous,
			IsDuplicateAnswerAllowed: isDuplicateAnswerAllowed,
		}
	}

	err = db.Create(&questionnaire).Error
	if err != nil {
		return 0, fmt.Errorf("failed to insert a questionnaire: %w", err)
	}

	return questionnaire.ID, nil
}

// UpdateQuestionnaire アンケートの更新
func (*Questionnaire) UpdateQuestionnaire(ctx context.Context, title string, description string, resTimeLimit null.Time, resSharedTo string, questionnaireID int, isPublished bool, isAnonymous bool, isDuplicateAnswerAllowed bool) error {
	db, err := getTx(ctx)
	if err != nil {
		return fmt.Errorf("failed to get tx: %w", err)
	}

	questionnaire := map[string]interface{}{
		"title":                       title,
		"description":                 description,
		"res_shared_to":               resSharedTo,
		"is_published":                isPublished,
		"is_anonymous":                isAnonymous,
		"is_duplicate_answer_allowed": isDuplicateAnswerAllowed,
		"modified_at":                 time.Now(),
	}
	if resTimeLimit.Valid {
		questionnaire["res_time_limit"] = resTimeLimit
	} else {
		questionnaire["res_time_limit"] = gorm.Expr("NULL")
	}

	result := db.
		Model(&Questionnaires{}).
		Where("id = ?", questionnaireID).
		Updates(questionnaire)
	err = result.Error
	if err != nil {
		return fmt.Errorf("failed to update a questionnaire record: %w", err)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("failed to update a questionnaire record: %w", ErrNoRecordUpdated)
	}

	return nil
}

func (*Questionnaire) LockQuestionnaireForUpdate(ctx context.Context, questionnaireID int) (*Questionnaires, error) {
	db, err := getTx(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get tx: %w", err)
	}

	var questionnaire Questionnaires
	err = db.
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("id = ?", questionnaireID).
		First(&questionnaire).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrRecordNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to lock questionnaire: %w", err)
	}

	return &questionnaire, nil
}

// MariaDB の既存のスナップショットに左右されず、この文だけ現在の行を読む。
const currentReadStatement = "SET STATEMENT innodb_snapshot_isolation = OFF FOR "

func (*Questionnaire) LockQuestionnaireForResponse(ctx context.Context, questionnaireID int) (*Questionnaires, error) {
	db, err := getTx(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get tx: %w", err)
	}
	var questionnaire Questionnaires
	result := db.Raw(currentReadStatement+
		"SELECT * FROM questionnaires WHERE id = ? AND deleted_at IS NULL LOCK IN SHARE MODE", questionnaireID).
		Find(&questionnaire)
	if result.Error != nil {
		return nil, fmt.Errorf("failed to lock questionnaire: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, ErrRecordNotFound
	}
	return &questionnaire, nil
}

// UpdateQuestionnaireLimit アンケートの回答期限の更新
func (*Questionnaire) UpdateQuestionnaireLimit(ctx context.Context, questionnaireID int, resTimeLimit null.Time) error {
	db, err := getTx(ctx)
	if err != nil {
		return fmt.Errorf("failed to get tx: %w", err)
	}

	err = db.Select("id").First(&Questionnaires{}, questionnaireID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return fmt.Errorf("failed to update questionnaire limit: %w", ErrNoRecordUpdated)
	}
	if err != nil {
		return fmt.Errorf("failed to find questionnaire: %w", err)
	}

	update := map[string]interface{}{
		"modified_at": time.Now(),
	}
	if resTimeLimit.Valid {
		update["res_time_limit"] = resTimeLimit
	} else {
		update["res_time_limit"] = gorm.Expr("NULL")
	}

	if err := db.Model(&Questionnaires{}).Where("id = ?", questionnaireID).Updates(update).Error; err != nil {
		return fmt.Errorf("failed to update questionnaire limit: %w", err)
	}

	return nil
}

// DeleteQuestionnaire アンケートの削除
func (*Questionnaire) DeleteQuestionnaire(ctx context.Context, questionnaireID int) error {
	db, err := getTx(ctx)
	if err != nil {
		return fmt.Errorf("failed to get tx: %w", err)
	}

	result := db.Delete(&Questionnaires{ID: questionnaireID})
	err = result.Error
	if err != nil {
		return fmt.Errorf("failed to delete questionnaire: %w", err)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("failed to delete questionnaire: %w", ErrNoRecordDeleted)
	}

	return nil
}

func buildQuestionnairesQuery(db *gorm.DB, userID string, sort string, search string, onlyTargetingMe bool, onlyAdministratedByMe bool, notOverDue bool, hasMyResponse *bool, hasMyDraft *bool, isDraft *bool) (*gorm.DB, error) {
	query := db.
		Table("questionnaires").
		Where("deleted_at IS NULL").
		Joins("LEFT OUTER JOIN targets ON questionnaires.id = targets.questionnaire_id")

	var err error
	query, err = setQuestionnairesOrder(query, sort)
	if err != nil {
		return nil, fmt.Errorf("failed to set the order of the questionnaire table: %w", err)
	}

	if onlyTargetingMe {
		query = query.Where("targets.user_traqid = ? OR targets.user_traqid = 'traP'", userID)
	}

	if onlyAdministratedByMe {
		query = query.
			Joins("INNER JOIN administrators ON questionnaires.id = administrators.questionnaire_id").
			Where("administrators.user_traqid = ?", userID)
	}

	if notOverDue {
		query = query.Where("questionnaires.res_time_limit > ? OR questionnaires.res_time_limit IS NULL", time.Now())
	}

	if hasMyResponse != nil {
		if *hasMyResponse {
			query = query.Where("EXISTS (SELECT 1 FROM respondents WHERE questionnaires.id = respondents.questionnaire_id AND respondents.user_traqid = ? AND respondents.submitted_at IS NOT NULL AND respondents.deleted_at IS NULL)", userID)
		} else {
			query = query.Where("NOT EXISTS (SELECT 1 FROM respondents WHERE questionnaires.id = respondents.questionnaire_id AND respondents.user_traqid = ? AND respondents.submitted_at IS NOT NULL AND respondents.deleted_at IS NULL)", userID)
		}
	}

	if hasMyDraft != nil {
		if *hasMyDraft {
			query = query.Where("EXISTS (SELECT 1 FROM respondents WHERE questionnaires.id = respondents.questionnaire_id AND respondents.user_traqid = ? AND respondents.submitted_at IS NULL AND respondents.deleted_at IS NULL)", userID)
		} else {
			query = query.Where("NOT EXISTS (SELECT 1 FROM respondents WHERE questionnaires.id = respondents.questionnaire_id AND respondents.user_traqid = ? AND respondents.submitted_at IS NULL AND respondents.deleted_at IS NULL)", userID)
		}
	}

	if isDraft == nil {
		// No filter: show published questionnaires or drafts administered by the user
		query = query.Where("questionnaires.is_published IS TRUE OR EXISTS (SELECT 1 FROM administrators WHERE administrators.questionnaire_id = questionnaires.id AND administrators.user_traqid = ?)", userID)
	} else if *isDraft {
		// isDraft=true: show only unpublished (draft) questionnaires
		// Note: controller enforces onlyAdministratedByMe=true for this case
		query = query.Where("questionnaires.is_published IS NOT TRUE")
	} else {
		// isDraft=false: show only published questionnaires
		query = query.Where("questionnaires.is_published IS TRUE")
	}

	if len(search) != 0 {
		// MySQLでのregexpの構文は少なくともGoのregexpの構文でvalidである必要がある
		if _, err := regexp.Compile(search); err != nil {
			return nil, fmt.Errorf("invalid search param: %w", ErrInvalidRegex)
		}

		// BINARYをつけていないので大文字小文字区別しない
		query = query.Where("questionnaires.title REGEXP ?", search)
	}

	return query, nil
}

/*
GetQuestionnaires アンケートの一覧
2つ目の戻り値は対象件数、3つ目の戻り値はページ数の最大値
*/
func (*Questionnaire) GetQuestionnaires(ctx context.Context, userID string, sort string, search string, pageNum int, onlyTargetingMe bool, onlyAdministratedByMe bool, notOverDue bool, hasMyResponse *bool, hasMyDraft *bool, isDraft *bool, countOnly bool) ([]QuestionnaireInfo, int, int, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	db, err := getTx(ctx)
	if err != nil {
		return nil, 0, 0, fmt.Errorf("failed to get tx: %w", err)
	}

	questionnaires := make([]QuestionnaireInfo, 0, 20)
	query, err := buildQuestionnairesQuery(db, userID, sort, search, onlyTargetingMe, onlyAdministratedByMe, notOverDue, hasMyResponse, hasMyDraft, isDraft)
	if err != nil {
		return nil, 0, 0, err
	}

	var count int64
	err = query.
		Session(&gorm.Session{}).
		Group("questionnaires.id").
		Count(&count).Error
	if errors.Is(err, context.DeadlineExceeded) {
		return nil, 0, 0, ErrDeadlineExceeded
	}
	if err != nil {
		return nil, 0, 0, fmt.Errorf("failed to retrieve the number of questionnaires: %w", err)
	}

	if count == 0 {
		return []QuestionnaireInfo{}, 0, 0, nil
	}
	pageMax := (int(count) + 19) / 20

	if countOnly {
		return []QuestionnaireInfo{}, int(count), pageMax, nil
	}

	if pageNum > pageMax {
		return nil, 0, 0, fmt.Errorf("failed to set page offset: %w", ErrTooLargePageNum)
	}

	offset := (pageNum - 1) * 20

	err = query.
		Limit(20).
		Offset(offset).
		Select("questionnaires.*, EXISTS(SELECT 1 FROM targets WHERE targets.questionnaire_id = questionnaires.id AND (targets.user_traqid = ? OR targets.user_traqid = 'traP')) AS is_targeted, EXISTS(SELECT 1 FROM administrators WHERE administrators.questionnaire_id = questionnaires.id AND administrators.user_traqid = ?) AS is_administrated_by_me", userID, userID).
		Group("questionnaires.id").
		Find(&questionnaires).Error
	if errors.Is(err, context.DeadlineExceeded) {
		return nil, 0, 0, ErrDeadlineExceeded
	}
	if err != nil {
		return nil, 0, 0, fmt.Errorf("failed to get the targeted questionnaires: %w", err)
	}

	return questionnaires, int(count), pageMax, nil
}

// GetAdminQuestionnaires 自分が管理者のアンケートの取得
func (*Questionnaire) GetAdminQuestionnaires(ctx context.Context, userID string) ([]Questionnaires, error) {
	db, err := getTx(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get tx: %w", err)
	}

	questionnaires := []Questionnaires{}
	err = db.
		Table("questionnaires").
		Joins("INNER JOIN administrators ON questionnaires.id = administrators.questionnaire_id").
		Where("administrators.user_traqid = ?", userID).
		Order("questionnaires.modified_at DESC").
		Find(&questionnaires).Error
	if err != nil {
		return nil, fmt.Errorf("failed to get a questionnaire: %w", err)
	}

	return questionnaires, nil
}

// questionnaireMembersTable は questionnaireMembersQuery の結果につける名前。
// トレースのスパン名や、テストで特定の問い合わせだけを失敗させるときに使う
const questionnaireMembersTable = "questionnaire_members"

// questionnaireMembersQuery は、アンケートの対象者・管理者・回答者の一覧をまとめて取る。
// 各表の主キー (またはインデックス) の先頭が questionnaire_id なので、どの分岐もインデックスだけで引ける
const questionnaireMembersQuery = `
SELECT 'target_user' AS kind, user_traqid AS value FROM target_users WHERE questionnaire_id = ?
UNION ALL SELECT 'target_group', group_id FROM target_groups WHERE questionnaire_id = ?
UNION ALL SELECT 'administrator', user_traqid FROM administrators WHERE questionnaire_id = ?
UNION ALL SELECT 'administrator_user', user_traqid FROM administrator_users WHERE questionnaire_id = ?
UNION ALL SELECT 'administrator_group', group_id FROM administrator_groups WHERE questionnaire_id = ?
UNION ALL SELECT 'respondent', user_traqid FROM respondents WHERE questionnaire_id = ? AND deleted_at IS NULL AND submitted_at IS NOT NULL
ORDER BY kind, value`

// GetQuestionnaireInfo アンケートの詳細な情報取得
func (*Questionnaire) GetQuestionnaireInfo(ctx context.Context, questionnaireID int) (*Questionnaires, []string, []string, []uuid.UUID, []string, []string, []uuid.UUID, []string, error) {
	db, err := getTx(ctx)
	if err != nil {
		return nil, nil, nil, nil, nil, nil, nil, nil, fmt.Errorf("failed to get tx: %w", err)
	}

	questionnaire := Questionnaires{}
	targets := []string{}
	targetUsers := []string{}
	targetGroups := []uuid.UUID{}
	administrators := []string{}
	administratorUsers := []string{}
	administoratorGroups := []uuid.UUID{}
	respondents := []string{}

	err = db.
		Where("questionnaires.id = ?", questionnaireID).
		Preload("Targets").
		First(&questionnaire).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil, nil, nil, nil, nil, nil, nil, ErrRecordNotFound
	}
	if err != nil {
		return nil, nil, nil, nil, nil, nil, nil, nil, fmt.Errorf("failed to get a questionnaire: %w", err)
	}

	// 対象者は Preload 済みの questionnaire.Targets (リマインダーが使う) から取り、同じ表を2度引かない
	for _, target := range questionnaire.Targets {
		targets = append(targets, target.UserTraqid)
	}

	// 残りの一覧は1往復で取る。表ごとに問い合わせると、詳細を1回開くたびに往復が6回増える
	var members []struct {
		Kind  string
		Value string
	}
	err = db.
		Session(&gorm.Session{NewDB: true}).
		Table(questionnaireMembersTable).
		Raw(questionnaireMembersQuery, questionnaire.ID, questionnaire.ID, questionnaire.ID, questionnaire.ID, questionnaire.ID, questionnaire.ID).
		Find(&members).Error
	if err != nil {
		return nil, nil, nil, nil, nil, nil, nil, nil, fmt.Errorf("failed to get targets, administrators and respondents: %w", err)
	}
	for _, member := range members {
		switch member.Kind {
		case "target_user":
			targetUsers = append(targetUsers, member.Value)
		case "target_group":
			groupID, err := uuid.Parse(member.Value)
			if err != nil {
				return nil, nil, nil, nil, nil, nil, nil, nil, fmt.Errorf("failed to parse target group id %q: %w", member.Value, err)
			}
			targetGroups = append(targetGroups, groupID)
		case "administrator":
			administrators = append(administrators, member.Value)
		case "administrator_user":
			administratorUsers = append(administratorUsers, member.Value)
		case "administrator_group":
			groupID, err := uuid.Parse(member.Value)
			if err != nil {
				return nil, nil, nil, nil, nil, nil, nil, nil, fmt.Errorf("failed to parse administrator group id %q: %w", member.Value, err)
			}
			administoratorGroups = append(administoratorGroups, groupID)
		case "respondent":
			respondents = append(respondents, member.Value)
		}
	}

	return &questionnaire, targets, targetUsers, targetGroups, administrators, administratorUsers, administoratorGroups, respondents, nil
}

// GetTargettedQuestionnaires targetになっているアンケートの取得
func (*Questionnaire) GetTargettedQuestionnaires(ctx context.Context, userID string, answered string, sort string) ([]TargettedQuestionnaire, error) {
	db, err := getTx(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get tx: %w", err)
	}

	query := db.
		Table("questionnaires").
		Where("questionnaires.deleted_at IS NULL").
		Where("questionnaires.is_published = true").
		Where("questionnaires.res_time_limit > ? OR questionnaires.res_time_limit IS NULL", time.Now()).
		Joins("INNER JOIN targets ON questionnaires.id = targets.questionnaire_id").
		Where("targets.user_traqid = ? OR targets.user_traqid = 'traP'", userID).
		Joins("LEFT OUTER JOIN respondents ON questionnaires.id = respondents.questionnaire_id AND respondents.user_traqid = ? AND respondents.deleted_at IS NULL", userID).
		Group("questionnaires.id,respondents.user_traqid").
		Select("questionnaires.*, MAX(respondents.submitted_at) AS responded_at, COUNT(respondents.response_id) != 0 AS has_response")

	query, err = setQuestionnairesOrder(query, sort)
	if err != nil {
		return nil, fmt.Errorf("failed to set the order of the questionnaire table: %w", err)
	}

	query = query.
		Order("questionnaires.res_time_limit").
		Order("questionnaires.modified_at desc")

	switch answered {
	case "answered":
		query = query.Where("respondents.questionnaire_id IS NOT NULL")
	case "unanswered":
		query = query.Where("respondents.questionnaire_id IS NULL")
	case "":
	default:
		return nil, fmt.Errorf("invalid answered parameter value(%s): %w", answered, ErrInvalidAnsweredParam)
	}

	questionnaires := []TargettedQuestionnaire{}
	err = query.Find(&questionnaires).Error
	if err != nil {
		return nil, fmt.Errorf("failed to get the targeted questionnaires: %w", err)
	}

	return questionnaires, nil
}

// GetQuestionnairesInfoForReminder 再起動時に今後の通知を再構築するため、期限が残っている公開アンケートを取得する
func (*Questionnaire) GetQuestionnairesInfoForReminder(ctx context.Context) ([]Questionnaires, error) {
	db, err := getTx(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get tx: %w", err)
	}

	questionnaires := []Questionnaires{}
	err = db.
		Select("id", "res_time_limit").
		Where("deleted_at IS NULL AND is_published IS TRUE AND res_time_limit > ?", time.Now()).
		Find(&questionnaires).Error
	if err != nil {
		return nil, fmt.Errorf("failed to get the questionnaires: %w", err)
	}

	return questionnaires, nil
}

// GetQuestionnaireLimit アンケートの回答期限の取得
func (*Questionnaire) GetQuestionnaireLimit(ctx context.Context, questionnaireID int) (null.Time, error) {
	db, err := getTx(ctx)
	if err != nil {
		return null.NewTime(time.Time{}, false), fmt.Errorf("failed to get tx: %w", err)
	}

	var res Questionnaires

	err = db.
		Where("id = ?", questionnaireID).
		Select("res_time_limit").
		First(&res).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return null.NewTime(time.Time{}, false), ErrRecordNotFound
	}
	if err != nil {
		return null.NewTime(time.Time{}, false), fmt.Errorf("failed to get the questionnaires: %w", err)
	}

	return res.ResTimeLimit, nil
}

// GetQuestionnaireLimitByResponseID 回答のIDからアンケートの回答期限を取得
func (*Questionnaire) GetQuestionnaireLimitByResponseID(ctx context.Context, responseID int) (null.Time, error) {
	db, err := getTx(ctx)
	if err != nil {
		return null.NewTime(time.Time{}, false), fmt.Errorf("failed to get tx: %w", err)
	}

	var res Questionnaires

	err = db.
		Joins("INNER JOIN respondents ON questionnaires.id = respondents.questionnaire_id").
		Where("respondents.response_id = ? AND respondents.deleted_at IS NULL", responseID).
		Select("questionnaires.res_time_limit").
		First(&res).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return null.NewTime(time.Time{}, false), ErrRecordNotFound
	}
	if err != nil {
		return null.NewTime(time.Time{}, false), fmt.Errorf("failed to get the questionnaires: %w", err)
	}

	return res.ResTimeLimit, nil
}

// GetResponseReadPrivilegeInfoByResponseID 回答のIDから回答の閲覧権限情報を取得
func (*Questionnaire) GetResponseReadPrivilegeInfoByResponseID(ctx context.Context, userID string, responseID int) (*ResponseReadPrivilegeInfo, error) {
	db, err := getTx(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get tx: %w", err)
	}

	var responseReadPrivilegeInfo ResponseReadPrivilegeInfo
	err = db.
		Table("respondents").
		Where("respondents.response_id = ? AND respondents.submitted_at IS NOT NULL AND respondents.deleted_at IS NULL AND questionnaires.deleted_at IS NULL", responseID).
		Joins("INNER JOIN questionnaires ON questionnaires.id = respondents.questionnaire_id").
		Joins("LEFT OUTER JOIN administrators ON questionnaires.id = administrators.questionnaire_id AND administrators.user_traqid = ?", userID).
		Joins("LEFT OUTER JOIN respondents AS respondents2 ON questionnaires.id = respondents2.questionnaire_id AND respondents2.user_traqid = ? AND respondents2.submitted_at IS NOT NULL AND respondents2.deleted_at IS NULL", userID).
		Select("questionnaires.res_shared_to, questionnaires.is_published, administrators.questionnaire_id IS NOT NULL AS is_administrator, respondents2.response_id IS NOT NULL AS is_respondent").
		Take(&responseReadPrivilegeInfo).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrRecordNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get response read privilege info: %w", err)
	}

	return &responseReadPrivilegeInfo, nil
}

// GetResponseReadPrivilegeInfoByQuestionnaireID アンケートのIDから回答の閲覧権限情報を取得
func (*Questionnaire) GetResponseReadPrivilegeInfoByQuestionnaireID(ctx context.Context, userID string, questionnaireID int) (*ResponseReadPrivilegeInfo, error) {
	db, err := getTx(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get tx: %w", err)
	}

	var responseReadPrivilegeInfo ResponseReadPrivilegeInfo
	err = db.
		Table("questionnaires").
		Where("questionnaires.id = ? AND questionnaires.deleted_at IS NULL", questionnaireID).
		Joins("LEFT OUTER JOIN administrators ON questionnaires.id = administrators.questionnaire_id AND administrators.user_traqid = ?", userID).
		Joins("LEFT OUTER JOIN respondents ON questionnaires.id = respondents.questionnaire_id AND respondents.user_traqid = ? AND respondents.submitted_at IS NOT NULL AND respondents.deleted_at IS NULL", userID).
		Select("questionnaires.res_shared_to, questionnaires.is_published, administrators.questionnaire_id IS NOT NULL AS is_administrator, respondents.response_id IS NOT NULL AS is_respondent").
		Take(&responseReadPrivilegeInfo).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrRecordNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get response read privilege info: %w", err)
	}

	return &responseReadPrivilegeInfo, nil
}

func (*Questionnaire) GetResponseIsAnonymousByQuestionnaireID(ctx context.Context, questionnaireID int) (bool, error) {
	db, err := getTx(ctx)
	if err != nil {
		return true, fmt.Errorf("failed to get tx: %w", err)
	}

	var isAnonymous bool
	err = db.
		Table("questionnaires").
		Where("questionnaires.id = ? AND questionnaires.deleted_at IS NULL", questionnaireID).
		Select("questionnaires.is_anonymous").
		Take(&isAnonymous).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return true, ErrRecordNotFound
	}
	if err != nil {
		return true, fmt.Errorf("failed to get is_anonymous: %w", err)
	}

	return isAnonymous, nil
}

// GetQuestionnaireIsPublished アンケートが公開されているかを取得する。
// 削除済み・存在しないアンケートは GetQuestionnaireInfo と同様に ErrRecordNotFound を返す
func (*Questionnaire) GetQuestionnaireIsPublished(ctx context.Context, questionnaireID int) (bool, error) {
	db, err := getTx(ctx)
	if err != nil {
		return false, fmt.Errorf("failed to get tx: %w", err)
	}

	var isPublished bool
	err = db.
		Table("questionnaires").
		Where("questionnaires.id = ? AND questionnaires.deleted_at IS NULL", questionnaireID).
		Select("questionnaires.is_published").
		Take(&isPublished).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return false, ErrRecordNotFound
	}
	if err != nil {
		return false, fmt.Errorf("failed to get is_published: %w", err)
	}

	return isPublished, nil
}

func setQuestionnairesOrder(query *gorm.DB, sort string) (*gorm.DB, error) {
	switch sort {
	case "created_at":
		query = query.Order("questionnaires.created_at")
	case "-created_at":
		query = query.Order("questionnaires.created_at desc")
	case "title":
		query = query.Order("questionnaires.title")
	case "-title":
		query = query.Order("questionnaires.title desc")
	case "modified_at":
		query = query.Order("questionnaires.modified_at")
	case "-modified_at":
		query = query.Order("questionnaires.modified_at desc")
	case "":
	default:
		return nil, ErrInvalidSortParam
	}
	query = query.Order("questionnaires.id desc")

	return query, nil
}
