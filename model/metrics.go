package model

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"gorm.io/gorm"
	gormPrometheus "gorm.io/plugin/prometheus"
)

type MetricsCollector struct {
	Prefix               string
	Interval             uint32
	questionnaireGauge   *prometheus.GaugeVec
	questionGauge        *prometheus.GaugeVec
	respondentGauge      *prometheus.GaugeVec
	responseGauge        *prometheus.GaugeVec
	administratorGauge   *prometheus.GaugeVec
	collectErrorsTotal   *prometheus.CounterVec
	lastSuccessTimestamp prometheus.Gauge
	mu                   sync.Mutex
	prevQuestionKeys     map[[3]string]struct{}
}

func (mc *MetricsCollector) Metrics(p *gormPrometheus.Prometheus) []prometheus.Collector {
	if mc.Prefix == "" {
		mc.Prefix = "gorm_anke_to"
	}

	if mc.Interval == 0 {
		mc.Interval = p.RefreshInterval
	}

	if mc.questionnaireGauge == nil {
		mc.questionnaireGauge = promauto.NewGaugeVec(prometheus.GaugeOpts{
			Namespace: mc.Prefix,
			Subsystem: "questionnaire",
			Name:      "count",
			Help:      "Number of questionnaires",
		}, []string{"status"})
	}

	if mc.questionGauge == nil {
		mc.questionGauge = promauto.NewGaugeVec(prometheus.GaugeOpts{
			Namespace: mc.Prefix,
			Subsystem: "question",
			Name:      "count",
			Help:      "Number of questions",
		}, []string{"status", "type", "required"})
	}

	if mc.respondentGauge == nil {
		mc.respondentGauge = promauto.NewGaugeVec(prometheus.GaugeOpts{
			Namespace: mc.Prefix,
			Subsystem: "respondent",
			Name:      "count",
			Help:      "Number of respondents",
		}, []string{"status"})
	}

	if mc.responseGauge == nil {
		mc.responseGauge = promauto.NewGaugeVec(prometheus.GaugeOpts{
			Namespace: mc.Prefix,
			Subsystem: "response",
			Name:      "count",
			Help:      "Number of responses",
		}, []string{"status"})
	}

	if mc.administratorGauge == nil {
		mc.administratorGauge = promauto.NewGaugeVec(prometheus.GaugeOpts{
			Namespace: mc.Prefix,
			Subsystem: "administrator",
			Name:      "count",
			Help:      "Number of administrators",
		}, []string{"kind"})
	}

	if mc.collectErrorsTotal == nil {
		mc.collectErrorsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
			Namespace: mc.Prefix,
			Subsystem: "metrics",
			Name:      "collect_errors_total",
			Help:      "Total number of DB metrics collection failures",
		}, []string{"collector"})
	}

	if mc.lastSuccessTimestamp == nil {
		mc.lastSuccessTimestamp = promauto.NewGauge(prometheus.GaugeOpts{
			Namespace: mc.Prefix,
			Subsystem: "metrics",
			Name:      "last_success_timestamp_seconds",
			Help:      "Unix timestamp of the last completely successful DB metrics collection",
		})
	}

	go func() {
		ticker := time.NewTicker(time.Duration(mc.Interval) * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			mc.collect(p)
		}
	}()

	mc.collect(p)

	return []prometheus.Collector{
		mc.questionnaireGauge,
		mc.questionGauge,
		mc.respondentGauge,
		mc.responseGauge,
		mc.administratorGauge,
		mc.collectErrorsTotal,
		mc.lastSuccessTimestamp,
	}
}

func (mc *MetricsCollector) collect(p *gormPrometheus.Prometheus) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	mc.collectWithContext(ctx, p)
}

func (mc *MetricsCollector) collectWithContext(ctx context.Context, p *gormPrometheus.Prometheus) {
	hadErr := false

	if err := mc.collectQuestionnaireMetrics(ctx, p); err != nil {
		hadErr = true
		p.DB.Logger.Error(ctx, "failed to collect questionnaire metrics: %v", err)
		if mc.collectErrorsTotal != nil {
			mc.collectErrorsTotal.WithLabelValues("questionnaire").Inc()
		}
	}

	if err := mc.collectQuestionMetrics(ctx, p); err != nil {
		hadErr = true
		p.DB.Logger.Error(ctx, "failed to collect question metrics: %v", err)
		if mc.collectErrorsTotal != nil {
			mc.collectErrorsTotal.WithLabelValues("question").Inc()
		}
	}

	if err := mc.collectRespondentMetrics(ctx, p); err != nil {
		hadErr = true
		p.DB.Logger.Error(ctx, "failed to collect respondent metrics: %v", err)
		if mc.collectErrorsTotal != nil {
			mc.collectErrorsTotal.WithLabelValues("respondent").Inc()
		}
	}

	if err := mc.collectResponseMetrics(ctx, p); err != nil {
		hadErr = true
		p.DB.Logger.Error(ctx, "failed to collect response metrics: %v", err)
		if mc.collectErrorsTotal != nil {
			mc.collectErrorsTotal.WithLabelValues("response").Inc()
		}
	}

	if err := mc.collectAdministratorMetrics(ctx, p); err != nil {
		hadErr = true
		p.DB.Logger.Error(ctx, "failed to collect administrator metrics: %v", err)
		if mc.collectErrorsTotal != nil {
			mc.collectErrorsTotal.WithLabelValues("administrator").Inc()
		}
	}

	if !hadErr && mc.lastSuccessTimestamp != nil {
		mc.lastSuccessTimestamp.SetToCurrentTime()
	}
}

func (mc *MetricsCollector) collectQuestionnaireMetrics(ctx context.Context, p *gormPrometheus.Prometheus) error {
	var counts struct {
		Total   int64 `gorm:"column:total"`
		Deleted int64 `gorm:"column:deleted"`
	}

	err := p.DB.
		Session(&gorm.Session{
			NewDB:   true,
			Context: ctx,
		}).
		Unscoped().
		Model(&Questionnaires{}).
		Select("COUNT(*) AS total, COUNT(deleted_at) AS deleted").
		Scan(&counts).Error
	if err != nil {
		return fmt.Errorf("failed to get questionnaire count from db: %v", err)
	}

	mc.questionnaireGauge.WithLabelValues("active").Set(float64(counts.Total - counts.Deleted))
	mc.questionnaireGauge.WithLabelValues("deleted").Set(float64(counts.Deleted))

	return nil
}

func (mc *MetricsCollector) collectQuestionMetrics(ctx context.Context, p *gormPrometheus.Prometheus) error {
	var questionCounts []struct {
		Type     string `gorm:"column:type"`
		Required bool   `gorm:"column:is_required"`
		Total    int64  `gorm:"column:total"`
		Deleted  int64  `gorm:"column:deleted"`
	}

	err := p.DB.
		Session(&gorm.Session{
			NewDB:   true,
			Context: ctx,
		}).
		Unscoped().
		Model(&Questions{}).
		Select("type, is_required, COUNT(*) AS total, COUNT(deleted_at) AS deleted").
		Group("type, is_required").
		Find(&questionCounts).Error
	if err != nil {
		return fmt.Errorf("failed to get question count from db: %v", err)
	}

	currentKeys := make(map[[3]string]struct{}, len(questionCounts)*2)
	for _, count := range questionCounts {
		required := "optional"
		if count.Required {
			required = "required"
		}

		if active := count.Total - count.Deleted; active > 0 {
			key := [3]string{"active", count.Type, required}
			mc.questionGauge.WithLabelValues(key[0], key[1], key[2]).Set(float64(active))
			currentKeys[key] = struct{}{}
		}
		if count.Deleted > 0 {
			key := [3]string{"deleted", count.Type, required}
			mc.questionGauge.WithLabelValues(key[0], key[1], key[2]).Set(float64(count.Deleted))
			currentKeys[key] = struct{}{}
		}
	}

	mc.mu.Lock()
	for prevKey := range mc.prevQuestionKeys {
		if _, ok := currentKeys[prevKey]; !ok {
			mc.questionGauge.DeleteLabelValues(prevKey[0], prevKey[1], prevKey[2])
		}
	}
	mc.prevQuestionKeys = currentKeys
	mc.mu.Unlock()

	return nil
}

func (mc *MetricsCollector) collectRespondentMetrics(ctx context.Context, p *gormPrometheus.Prometheus) error {
	var counts struct {
		Total   int64 `gorm:"column:total"`
		Deleted int64 `gorm:"column:deleted"`
	}

	err := p.DB.
		Session(&gorm.Session{
			NewDB:   true,
			Context: ctx,
		}).
		Unscoped().
		Model(&Respondents{}).
		Select("COUNT(*) AS total, COUNT(deleted_at) AS deleted").
		Scan(&counts).Error
	if err != nil {
		return fmt.Errorf("failed to get respondent count from db: %v", err)
	}

	mc.respondentGauge.WithLabelValues("active").Set(float64(counts.Total - counts.Deleted))
	mc.respondentGauge.WithLabelValues("deleted").Set(float64(counts.Deleted))

	return nil
}

func (mc *MetricsCollector) collectResponseMetrics(ctx context.Context, p *gormPrometheus.Prometheus) error {
	var counts struct {
		Total   int64 `gorm:"column:total"`
		Deleted int64 `gorm:"column:deleted"`
	}

	err := p.DB.
		Session(&gorm.Session{
			NewDB:   true,
			Context: ctx,
		}).
		Unscoped().
		Model(&Responses{}).
		Select("COUNT(*) AS total, COUNT(deleted_at) AS deleted").
		Scan(&counts).Error
	if err != nil {
		return fmt.Errorf("failed to get response count from db: %v", err)
	}

	mc.responseGauge.WithLabelValues("active").Set(float64(counts.Total - counts.Deleted))
	mc.responseGauge.WithLabelValues("deleted").Set(float64(counts.Deleted))

	return nil
}

func (mc *MetricsCollector) collectAdministratorMetrics(ctx context.Context, p *gormPrometheus.Prometheus) error {
	var counts struct {
		Assignments   int64 `gorm:"column:assignments"`
		DistinctUsers int64 `gorm:"column:distinct_users"`
	}

	err := p.DB.
		Session(&gorm.Session{
			NewDB:   true,
			Context: ctx,
		}).
		Unscoped().
		Model(&Administrators{}).
		Select("COUNT(*) AS assignments, COUNT(DISTINCT user_traqid) AS distinct_users").
		Scan(&counts).Error
	if err != nil {
		return fmt.Errorf("failed to get admin count from db: %w", err)
	}

	mc.administratorGauge.WithLabelValues("assignments").Set(float64(counts.Assignments))
	mc.administratorGauge.WithLabelValues("distinct_users").Set(float64(counts.DistinctUsers))

	return nil
}
