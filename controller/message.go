package controller

import (
	"fmt"
	"strings"
	"time"

	"github.com/guregu/null/v6"
	"github.com/traPtitech/anke-to/traq"
)

func createQuestionnaireMessage(questionnaireID int, title string, description string, administrators []string, resTimeLimit null.Time, targets []string) []string {
	var resTimeLimitText string
	if resTimeLimit.Valid {
		resTimeLimitText = resTimeLimit.Time.Local().Format("2006/01/02 15:04")
	} else {
		resTimeLimitText = "なし"
	}

	prefix := fmt.Sprintf(
		"### アンケート『[%s](https://anke-to.trap.jp/questionnaires/%d)』が作成されました\n#### 管理者\n%s\n#### 説明\n%s\n#### 回答期限\n%s",
		title,
		questionnaireID,
		strings.Join(administrators, ","),
		description,
		resTimeLimitText,
	)
	suffix := fmt.Sprintf("\n#### 回答リンク\nhttps://anke-to.trap.jp/responses/new/%d", questionnaireID)

	return createMessagesFromTargets(prefix, suffix, targets, traq.MessageLimit)
}

func createReminderMessage(questionnaireID int, title string, description string, administrators []string, resTimeLimit time.Time, targets []string, leftTimeText string) []string {
	resTimeLimitText := resTimeLimit.Local().Format("2006/01/02 15:04")

	prefix := fmt.Sprintf(
		"### アンケート『[%s](https://anke-to.trap.jp/questionnaires/%d)』の回答期限が迫っています!\n==残り%sです!==\n#### 管理者\n%s\n#### 説明\n%s\n#### 回答期限\n%s",
		title,
		questionnaireID,
		leftTimeText,
		strings.Join(administrators, ","),
		description,
		resTimeLimitText,
	)
	suffix := fmt.Sprintf("\n#### 回答リンク\nhttps://anke-to.trap.jp/responses/new/%d", questionnaireID)

	return createMessagesFromTargets(prefix, suffix, targets, traq.MessageLimit)
}

// createMessagesFromTargets は対象者リストをlimit文字以内に収まるよう分割し、
// それぞれに完全なヘッダーとフッターを付けた複数のメッセージを返す。
func createMessagesFromTargets(prefix, suffix string, targets []string, limit int) []string {
	const targetsHeader = "\n#### 対象者\n"

	if len(targets) == 0 {
		return []string{prefix + targetsHeader + "なし" + suffix}
	}

	allTargetsText := "@" + strings.Join(targets, " @")
	full := prefix + targetsHeader + allTargetsText + suffix
	if len([]rune(full)) <= limit {
		return []string{full}
	}

	available := limit - len([]rune(prefix)) - len([]rune(targetsHeader)) - len([]rune(suffix))

	var messages []string
	var group []string
	groupLen := 0

	for _, target := range targets {
		mention := "@" + target
		addLen := len([]rune(mention))
		if groupLen > 0 {
			addLen++ // スペース区切り分
		}

		if groupLen+addLen > available && len(group) > 0 {
			messages = append(messages, prefix+targetsHeader+"@"+strings.Join(group, " @")+suffix)
			group = []string{target}
			groupLen = len([]rune(mention))
		} else {
			group = append(group, target)
			groupLen += addLen
		}
	}

	if len(group) > 0 {
		messages = append(messages, prefix+targetsHeader+"@"+strings.Join(group, " @")+suffix)
	}

	return messages
}
