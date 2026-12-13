package model

import (
	"context"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"unicode/utf8"

	"gopkg.in/guregu/null.v4"
)

var legacyMaxLengthPattern = regexp.MustCompile(`^\^\.\{0,([0-9]+)\}\$$`)

func ParseLegacyMaxLengthRegex(pattern string) (int, bool) {
	matches := legacyMaxLengthPattern.FindStringSubmatch(pattern)
	if len(matches) != 2 {
		return 0, false
	}
	n, err := strconv.ParseInt(matches[1], 10, 32)
	if err != nil || n <= 0 || n > math.MaxInt32 {
		return 0, false
	}
	return int(n), true
}

// Validation ValidationRepositoryの実装
type Validation struct{}

// NewValidation Validationのコンストラクター
func NewValidation() *Validation {
	return new(Validation)
}

// Validations validationsテーブルの構造体
type Validations struct {
	QuestionID   int      `json:"questionID"    gorm:"type:int(11);not null;primaryKey"`
	RegexPattern string   `json:"regex_pattern" gorm:"type:text;default:NULL"`
	MinBound     string   `json:"min_bound"     gorm:"type:text;default:NULL"`
	MaxBound     string   `json:"max_bound"     gorm:"type:text;default:NULL"`
	MaxLength    null.Int `json:"max_length"    gorm:"type:int(11);default:NULL"`
}

// InsertValidation IDを指定してvalidationsを挿入する
func (*Validation) InsertValidation(ctx context.Context, lastID int, validation Validations) error {
	db, err := getTx(ctx)
	if err != nil {
		return fmt.Errorf("failed to get the transaction: %w", err)
	}

	validation.QuestionID = lastID
	err = db.Create(&validation).Error
	if err != nil {
		return fmt.Errorf("failed to insert the validation (lastID: %d): %w", lastID, err)
	}

	return nil
}

// UpdateValidation questionIDを指定してvalidationを更新する
func (*Validation) UpdateValidation(ctx context.Context, questionID int, validation Validations) error {
	db, err := getTx(ctx)
	if err != nil {
		return fmt.Errorf("failed to get the transaction: %w", err)
	}

	result := db.
		Model(&Validations{}).
		Where("question_id = ?", questionID).
		Updates(map[string]interface{}{
			"question_id":   questionID,
			"regex_pattern": validation.RegexPattern,
			"min_bound":     validation.MinBound,
			"max_bound":     validation.MaxBound,
			"max_length":    validation.MaxLength,
		})
	err = result.Error
	if err != nil {
		return fmt.Errorf("failed to update the validation (questionID: %d): %w", questionID, err)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("failed to update a validation record: %w", ErrNoRecordUpdated)
	}

	return nil
}

// DeleteValidation questionIDを指定してvalidationを削除する
func (*Validation) DeleteValidation(ctx context.Context, questionID int) error {
	db, err := getTx(ctx)
	if err != nil {
		return fmt.Errorf("failed to get the transaction: %w", err)
	}

	result := db.
		Where("question_id = ?", questionID).
		Delete(&Validations{})
	err = result.Error
	if err != nil {
		return fmt.Errorf("failed to delete the validation (questionID: %d): %w", questionID, err)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("failed to delete a validation : %w", ErrNoRecordDeleted)
	}

	return nil
}

// GetValidations questionIDのリストから対応するvalidationsのリストを取得する
func (*Validation) GetValidations(ctx context.Context, questionIDs []int) ([]Validations, error) {
	db, err := getTx(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get the transaction: %w", err)
	}

	validations := []Validations{}
	err = db.
		Where("question_id IN (?)", questionIDs).
		Find(&validations).
		Error
	if err != nil {
		return nil, fmt.Errorf("failed to get the validations : %w", err)
	}

	return validations, nil
}

// CheckNumberValidation BodyがMinBound,MaxBoundを満たしているか
func (v *Validation) CheckNumberValidation(validation Validations, Body string) error {
	if err := v.CheckNumberValid(validation.MinBound, validation.MaxBound); err != nil {
		return err
	}

	if Body == "" {
		return nil
	}
	number, err := strconv.ParseFloat(Body, 64)
	if err != nil {
		return ErrInvalidNumber
	}

	if validation.MinBound != "" {
		minBoundNum, _ := strconv.ParseFloat(validation.MinBound, 64)
		if minBoundNum > number {
			return fmt.Errorf("failed to meet the boundary value. the number must be greater than MinBound (number: %g, MinBound: %g): %w", number, minBoundNum, ErrNumberBoundary)
		}
	}
	if validation.MaxBound != "" {
		maxBoundNum, _ := strconv.ParseFloat(validation.MaxBound, 64)
		if maxBoundNum < number {
			return fmt.Errorf("failed to meet the boundary value. the number must be less than MaxBound (number: %g, MaxBound: %g): %w", number, maxBoundNum, ErrNumberBoundary)
		}
	}

	return nil
}

// 旧Podによる regex_pattern 更新と移行後の max_length が乖離した場合に備え、異なる旧形式正規表現を優先する。
func EffectiveMaxLength(validation Validations) (int, bool) {
	if legacyLen, isLegacy := ParseLegacyMaxLengthRegex(validation.RegexPattern); isLegacy && (!validation.MaxLength.Valid || int64(legacyLen) != validation.MaxLength.Int64) {
		return legacyLen, true
	}
	if validation.MaxLength.Valid && validation.MaxLength.Int64 > 0 {
		return int(validation.MaxLength.Int64), true
	}
	return 0, false
}

func (*Validation) CheckTextValidation(validation Validations, Response string) error {
	if maxLen, ok := EffectiveMaxLength(validation); ok {
		if Response != "" && utf8.RuneCountInString(Response) > maxLen {
			return fmt.Errorf("response exceeds max_length (%d): %w", maxLen, ErrTextMatching)
		}
		if _, isLegacy := ParseLegacyMaxLengthRegex(validation.RegexPattern); isLegacy {
			return nil
		}
	} else if validation.MaxLength.Valid && validation.MaxLength.Int64 <= 0 {
		return fmt.Errorf("invalid max_length (%d): %w", validation.MaxLength.Int64, ErrTextMatching)
	}

	if validation.RegexPattern != "" {
		// 旧形式の ^.{0,N}$ は Go の regexp 上限(1000)と改行非一致を避けるため MaxLength 側でのみ評価する
		if _, isLegacy := ParseLegacyMaxLengthRegex(validation.RegexPattern); isLegacy {
			return nil
		}
		r, err := regexp.Compile(validation.RegexPattern)
		if err != nil {
			return fmt.Errorf("failed to compile the pattern (RegexPattern: %s): %w", validation.RegexPattern, ErrInvalidRegex)
		}
		if !r.MatchString(Response) && Response != "" {
			return fmt.Errorf("failed to match the pattern (Response: %s, RegexPattern: %s): %w", Response, r, ErrTextMatching)
		}
	}

	return nil
}

// CheckNumberValid MinBound,MaxBoundが指定されていれば，有効な入力か確認する
func (*Validation) CheckNumberValid(MinBound, MaxBound string) error {
	var minBoundNum, maxBoundNum float64
	var err error
	if MinBound != "" {
		minBoundNum, err = strconv.ParseFloat(MinBound, 64)
		if err != nil {
			return fmt.Errorf("failed to check the boundary value. MinBound is not a numerical value: %w", ErrInvalidNumber)
		}
	}
	if MaxBound != "" {
		maxBoundNum, err = strconv.ParseFloat(MaxBound, 64)
		if err != nil {
			return fmt.Errorf("failed to check the boundary value. MaxBound is not a numerical value: %w", ErrInvalidNumber)
		}
	}

	if MinBound != "" && MaxBound != "" {
		if minBoundNum > maxBoundNum {
			return fmt.Errorf("failed to check the boundary value. MinBound must be less than MaxBound (MinBound: %g, MaxBound: %g): %w", minBoundNum, maxBoundNum, ErrInvalidNumber)

		}
	}

	return nil
}
