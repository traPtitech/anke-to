package model

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/guregu/null/v6"
	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
	gormPrometheus "gorm.io/plugin/prometheus"
)

func TestMetricsCollectorAndIndexes(t *testing.T) {
	ctx := context.Background()
	sessionDB := func() *gorm.DB {
		return db.Session(&gorm.Session{NewDB: true, Context: ctx})
	}

	require.NoError(t, migrationMetricsIndexes().Migrate(sessionDB()))

	expectedIndexes := map[string][]string{
		"questionnaires": {"idx_questionnaires_deleted_at"},
		"question":       {"idx_question_metrics"},
		"respondents": {
			"idx_respondents_deleted_at",
			"idx_respondents_user_deleted_qid",
			"idx_respondents_qid_user_deleted_submitted",
		},
		"responses":      {"idx_responses_deleted_at"},
		"administrators": {"idx_administrators_user_traqid"},
		"targets":        {"idx_targets_user_traqid"},
	}
	for table, indexNames := range expectedIndexes {
		type indexRow struct {
			KeyName string `gorm:"column:Key_name"`
		}
		var rows []indexRow
		require.NoError(t, sessionDB().Raw(fmt.Sprintf("SHOW INDEX FROM `%s`", table)).Scan(&rows).Error)
		present := make(map[string]bool, len(rows))
		for _, r := range rows {
			present[r.KeyName] = true
		}
		for _, idx := range indexNames {
			assert.True(t, present[idx], "table %s should have index %s", table, idx)
		}
	}

	// 行数が極端に少ないとオプティマイザがインデックスを使わずフルスキャンを選ぶため、十分な件数を投入する
	now := time.Now()
	const prefix = "metrics_test_"
	var createdQIDs []int
	var createdRespIDs []int

	t.Cleanup(func() {
		if len(createdRespIDs) > 0 {
			_ = sessionDB().Unscoped().Where("response_id IN ?", createdRespIDs).Delete(&Responses{}).Error
			_ = sessionDB().Unscoped().Where("response_id IN ?", createdRespIDs).Delete(&Respondents{}).Error
		}
		if len(createdQIDs) > 0 {
			_ = sessionDB().Unscoped().Where("questionnaire_id IN ?", createdQIDs).Delete(&Questions{}).Error
			_ = sessionDB().Unscoped().Where("questionnaire_id IN ?", createdQIDs).Delete(&Administrators{}).Error
			_ = sessionDB().Unscoped().Where("id IN ?", createdQIDs).Delete(&Questionnaires{}).Error
		}
	})

	mc := &MetricsCollector{
		Prefix:   "gorm_anke_to_test",
		Interval: 60,
		questionnaireGauge: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "test_q_count", Help: "test",
		}, []string{"status"}),
		questionGauge: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "test_question_count", Help: "test",
		}, []string{"status", "type", "required"}),
		respondentGauge: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "test_respondent_count", Help: "test",
		}, []string{"status"}),
		responseGauge: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "test_response_count", Help: "test",
		}, []string{"status"}),
		administratorGauge: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "test_admin_count", Help: "test",
		}, []string{"kind"}),
		collectErrorsTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "test_collect_errors_total", Help: "test",
		}, []string{"collector"}),
		lastSuccessTimestamp: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "test_last_success_timestamp_seconds", Help: "test",
		}),
	}
	p := &gormPrometheus.Prometheus{
		DB: db,
	}

	mc.collect(p)
	readGauge := func(g prometheus.Gauge) float64 {
		var m dto.Metric
		require.NoError(t, g.Write(&m))
		return m.GetGauge().GetValue()
	}
	readCounter := func(c prometheus.Counter) float64 {
		var m dto.Metric
		require.NoError(t, c.Write(&m))
		return m.GetCounter().GetValue()
	}
	baseQActive := readGauge(mc.questionnaireGauge.WithLabelValues("active"))
	baseQDeleted := readGauge(mc.questionnaireGauge.WithLabelValues("deleted"))
	baseRespondentActive := readGauge(mc.respondentGauge.WithLabelValues("active"))
	baseRespondentDeleted := readGauge(mc.respondentGauge.WithLabelValues("deleted"))
	baseResponseActive := readGauge(mc.responseGauge.WithLabelValues("active"))
	baseResponseDeleted := readGauge(mc.responseGauge.WithLabelValues("deleted"))
	baseAdminAssignments := readGauge(mc.administratorGauge.WithLabelValues("assignments"))
	baseAdminDistinctUsers := readGauge(mc.administratorGauge.WithLabelValues("distinct_users"))
	assert.Greater(t, readGauge(mc.lastSuccessTimestamp), float64(0))

	qActive := Questionnaires{Title: prefix + "active", Description: "d", ResSharedTo: "public", IsPublished: true}
	qDeleted := Questionnaires{
		Title: prefix + "deleted", Description: "d", ResSharedTo: "public", IsPublished: true,
		DeletedAt: gorm.DeletedAt{Time: now, Valid: true},
	}
	require.NoError(t, sessionDB().Create(&qActive).Error)
	require.NoError(t, sessionDB().Create(&qDeleted).Error)
	createdQIDs = append(createdQIDs, qActive.ID, qDeleted.ID)

	adminUser := prefix + "admin"
	require.NoError(t, sessionDB().Create(&Administrators{QuestionnaireID: qActive.ID, UserTraqid: adminUser}).Error)
	require.NoError(t, sessionDB().Create(&Administrators{QuestionnaireID: qDeleted.ID, UserTraqid: adminUser}).Error)

	question := Questions{QuestionnaireID: qActive.ID, PageNum: 1, QuestionNum: 1, Type: "Text", Body: "q", IsRequired: true}
	require.NoError(t, sessionDB().Create(&question).Error)

	respActive := Respondents{QuestionnaireID: qActive.ID, UserTraqid: "u1", SubmittedAt: null.NewTime(now, true)}
	respDeleted := Respondents{
		QuestionnaireID: qActive.ID, UserTraqid: "u2", SubmittedAt: null.NewTime(now, true),
		DeletedAt: gorm.DeletedAt{Time: now, Valid: true},
	}
	require.NoError(t, sessionDB().Create(&respActive).Error)
	require.NoError(t, sessionDB().Create(&respDeleted).Error)
	createdRespIDs = append(createdRespIDs, respActive.ResponseID, respDeleted.ResponseID)

	require.NoError(t, sessionDB().Create(&Responses{ResponseID: respActive.ResponseID, QuestionID: question.ID, Body: null.StringFrom("ok")}).Error)
	require.NoError(t, sessionDB().Create(&Responses{
		ResponseID: respDeleted.ResponseID, QuestionID: question.ID, Body: null.StringFrom("del"),
		DeletedAt: gorm.DeletedAt{Time: now, Valid: true},
	}).Error)

	mc.collect(p)

	assert.Equal(t, baseQActive+1, readGauge(mc.questionnaireGauge.WithLabelValues("active")))
	assert.Equal(t, baseQDeleted+1, readGauge(mc.questionnaireGauge.WithLabelValues("deleted")))
	assert.Equal(t, baseRespondentActive+1, readGauge(mc.respondentGauge.WithLabelValues("active")))
	assert.Equal(t, baseRespondentDeleted+1, readGauge(mc.respondentGauge.WithLabelValues("deleted")))
	assert.Equal(t, baseResponseActive+1, readGauge(mc.responseGauge.WithLabelValues("active")))
	assert.Equal(t, baseResponseDeleted+1, readGauge(mc.responseGauge.WithLabelValues("deleted")))
	assert.Equal(t, baseAdminAssignments+2, readGauge(mc.administratorGauge.WithLabelValues("assignments")))
	assert.Equal(t, baseAdminDistinctUsers+1, readGauge(mc.administratorGauge.WithLabelValues("distinct_users")))
	assert.GreaterOrEqual(t, readGauge(mc.questionGauge.WithLabelValues("active", "Text", "required")), float64(1))

	type explainRow struct {
		Table        *string `gorm:"column:table"`
		Type         string  `gorm:"column:type"`
		PossibleKeys *string `gorm:"column:possible_keys"`
		Key          *string `gorm:"column:key"`
		Extra        string  `gorm:"column:Extra"`
	}
	queries := []struct {
		name        string
		query       string
		expectTable string
		expectIndex string
	}{
		{"questionnaires", "SELECT COUNT(*) AS total, COUNT(deleted_at) AS deleted FROM questionnaires", "questionnaires", "idx_questionnaires_deleted_at"},
		{"question", "SELECT type, is_required, COUNT(*) AS total, COUNT(deleted_at) AS deleted FROM question GROUP BY type, is_required", "question", "idx_question_metrics"},
		{"respondents", "SELECT COUNT(*) AS total, COUNT(deleted_at) AS deleted FROM respondents", "respondents", "idx_respondents_deleted_at"},
		{"responses", "SELECT COUNT(*) AS total, COUNT(deleted_at) AS deleted FROM responses", "responses", "idx_responses_deleted_at"},
		{"administrators", "SELECT COUNT(*) AS assignments, COUNT(DISTINCT user_traqid) AS distinct_users FROM administrators", "administrators", "idx_administrators_user_traqid"},
		{
			"all_responded_not_exists",
			fmt.Sprintf("SELECT DISTINCT t.questionnaire_id FROM targets t WHERE t.questionnaire_id IN (%d) AND NOT EXISTS (SELECT 1 FROM respondents r WHERE r.questionnaire_id = t.questionnaire_id AND r.user_traqid = t.user_traqid AND r.deleted_at IS NULL AND r.submitted_at IS NOT NULL)", qActive.ID),
			"r",
			"idx_respondents_qid_user_deleted_submitted",
		},
	}
	for _, q := range queries {
		var rows []explainRow
		require.NoError(t, sessionDB().Raw("EXPLAIN "+q.query).Scan(&rows).Error)
		require.NotEmpty(t, rows, q.name)
		matchedTarget := false
		for _, r := range rows {
			keyName := ""
			if r.Key != nil {
				keyName = *r.Key
			}
			assert.NotEmpty(t, keyName, "%s EXPLAIN should pick an index (got type=%s, Extra=%s)", q.name, r.Type, r.Extra)
			assert.NotContains(t, r.Extra, "Using filesort", "%s EXPLAIN should not require filesort (got %q)", q.name, r.Extra)
			if r.Table != nil && *r.Table == q.expectTable {
				matchedTarget = true
				assert.Equal(t, q.expectIndex, keyName, "%s EXPLAIN index mismatch on table %s", q.name, q.expectTable)
				assert.True(t, strings.Contains(r.Extra, "Using index"), "%s EXPLAIN Extra should include Using index on %s (got %q)", q.name, q.expectTable, r.Extra)
			}
		}
		assert.True(t, matchedTarget, "%s EXPLAIN did not contain table %s", q.name, q.expectTable)
	}

	// 他のテストが作った質問に数が左右されないよう、このテストでしか使わない種類で数える
	const metricsOnlyType = "MetricsTestOnly"
	scaleQuestion := Questions{QuestionnaireID: qActive.ID, PageNum: 1, QuestionNum: 2, Type: metricsOnlyType, Body: "scale", IsRequired: false}
	require.NoError(t, sessionDB().Create(&scaleQuestion).Error)
	mc.collect(p)
	assert.Equal(t, float64(1), readGauge(mc.questionGauge.WithLabelValues("active", metricsOnlyType, "optional")))

	require.NoError(t, sessionDB().Unscoped().Where("id = ?", scaleQuestion.ID).Delete(&Questions{}).Error)
	require.NoError(t, sessionDB().Unscoped().Where("questionnaire_id IN ? AND user_traqid = ?", createdQIDs, adminUser).Delete(&Administrators{}).Error)
	mc.collect(p)

	collectLabels := func(c prometheus.Collector) []map[string]string {
		ch := make(chan prometheus.Metric, 64)
		c.Collect(ch)
		close(ch)
		var out []map[string]string
		for m := range ch {
			var dm dto.Metric
			require.NoError(t, m.Write(&dm))
			labels := make(map[string]string, len(dm.Label))
			for _, lp := range dm.Label {
				labels[lp.GetName()] = lp.GetValue()
			}
			out = append(out, labels)
		}
		return out
	}

	adminLabels := collectLabels(mc.administratorGauge)
	require.Len(t, adminLabels, 2)
	for _, labels := range adminLabels {
		_, hasTraqID := labels["traq_id"]
		assert.False(t, hasTraqID, "administrator metric must not expose high-cardinality traq_id label")
		assert.Contains(t, []string{"assignments", "distinct_users"}, labels["kind"])
	}
	assert.Equal(t, baseAdminAssignments, readGauge(mc.administratorGauge.WithLabelValues("assignments")))
	assert.Equal(t, baseAdminDistinctUsers, readGauge(mc.administratorGauge.WithLabelValues("distinct_users")))
	for _, labels := range collectLabels(mc.questionGauge) {
		assert.False(t, labels["status"] == "active" && labels["type"] == metricsOnlyType && labels["required"] == "optional")
	}

	lastSuccessBeforeErr := readGauge(mc.lastSuccessTimestamp)
	collectors := []string{"questionnaire", "question", "respondent", "response", "administrator"}
	beforeErrs := make(map[string]float64, len(collectors))
	for _, name := range collectors {
		beforeErrs[name] = readCounter(mc.collectErrorsTotal.WithLabelValues(name))
	}
	canceledCtx, cancel := context.WithCancel(ctx)
	cancel()
	mc.collectWithContext(canceledCtx, p)
	for _, name := range collectors {
		assert.Equal(t, beforeErrs[name]+1, readCounter(mc.collectErrorsTotal.WithLabelValues(name)), "collector %s error count", name)
	}
	assert.Equal(t, lastSuccessBeforeErr, readGauge(mc.lastSuccessTimestamp))
}
