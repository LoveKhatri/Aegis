package metrics

// import (
// 	"github.com/confluentinc/confluent-kafka-go/kafka"
// )

// // KafkaMetricsCollector wraps a Kafka producer/consumer with metrics
// type KafkaMetricsCollector struct {
// 	Producer *kafka.Producer
// 	Consumer *kafka.Consumer
// }

// func (k *KafkaMetricsCollector) RecordMessage(topic string, operation string, err error) {
// 	status := "success"
// 	if err != nil {
// 		status = "error"
// 	}

// 	KafkaMessagesTotal.WithLabelValues(
// 		topic,
// 		operation,
// 		status,
// 	).Inc()
// }

// func NewKafkaCollector(p *kafka.Producer, c *kafka.Consumer) *KafkaMetricsCollector {
// 	return &KafkaMetricsCollector{
// 		Producer: p,
// 		Consumer: c,
// 	}
// }
