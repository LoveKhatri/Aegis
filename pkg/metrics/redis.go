package metrics

// import (
// 	"context"
// 	"time"

// 	"github.com/redis/go-redis/v9"
// )

// // RedisMetricsHook implements redis.Hook interface
// type RedisMetricsHook struct{}

// func (h *RedisMetricsHook) BeforeProcess(ctx context.Context, cmd redis.Cmder) (context.Context, error) {
// 	return context.WithValue(ctx, "start_time", time.Now()), nil
// }

// func (h *RedisMetricsHook) AfterProcess(ctx context.Context, cmd redis.Cmder) error {
// 	startTime, _ := ctx.Value("start_time").(time.Time)
// 	duration := time.Since(startTime).Seconds()

// 	// Record operation metrics
// 	RedisCacheOperationsTotal.WithLabelValues(
// 		cmd.Name(),
// 		cmd.Err() == nil,
// 	).Inc()

// 	// Record duration
// 	RedisCacheDuration.WithLabelValues(
// 		cmd.Name(),
// 	).Observe(duration)

// 	return nil
// }

// func (h *RedisMetricsHook) BeforeProcessPipeline(ctx context.Context, cmds []redis.Cmder) (context.Context, error) {
// 	return context.WithValue(ctx, "pipeline_start", time.Now()), nil
// }

// func (h *RedisMetricsHook) AfterProcessPipeline(ctx context.Context, cmds []redis.Cmder) error {
// 	startTime, _ := ctx.Value("pipeline_start").(time.Time)
// 	duration := time.Since(startTime).Seconds()

// 	for _, cmd := range cmds {
// 		RedisCacheOperationsTotal.WithLabelValues(
// 			cmd.Name(),
// 			cmd.Err() == nil,
// 		).Inc()
// 	}

// 	RedisPipelineDuration.WithLabelValues().Observe(duration)
// 	return nil
// }
