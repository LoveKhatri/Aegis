package metrics

import (
	"time"

	"gorm.io/gorm"
)

// DBMetrics implements gorm.Plugin interface
type DBMetrics struct{}

func (m *DBMetrics) Name() string {
	return "prometheus_metrics"
}

func (m *DBMetrics) Initialize(db *gorm.DB) error {
	// Add callbacks for Create, Query, Update, Delete
	if err := db.Callback().Create().Before("gorm:create").Register("metrics:before_create", m.before); err != nil {
		return err
	}
	if err := db.Callback().Create().After("gorm:create").Register("metrics:after_create", m.after("create")); err != nil {
		return err
	}

	// Similar callbacks for Query, Update, Delete
	if err := db.Callback().Query().Before("gorm:query").Register("metrics:before_query", m.before); err != nil {
		return err
	}
	if err := db.Callback().Query().After("gorm:query").Register("metrics:after_query", m.after("query")); err != nil {
		return err
	}

	return nil
}

func (m *DBMetrics) before(db *gorm.DB) {
	db.InstanceSet("gorm:metrics_start_time", time.Now())
}

func (m *DBMetrics) after(operation string) func(db *gorm.DB) {
	return func(db *gorm.DB) {
		startTime, ok := db.InstanceGet("gorm:metrics_start_time")
		if !ok {
			return
		}

		duration := time.Since(startTime.(time.Time)).Seconds()
		status := "success"
		if db.Error != nil {
			status = "error"
		}

		DBQueriesTotal.WithLabelValues(
			operation,
			status,
		).Inc()

		DBQueryDuration.WithLabelValues(
			operation,
		).Observe(duration)
	}
}
