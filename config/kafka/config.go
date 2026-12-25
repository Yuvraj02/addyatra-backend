package kafka

// Config holds future Kafka connection settings.
// No producer/consumer is constructed until Kafka is required by a concrete feature.
type Config struct {
	Brokers []string
	GroupID string
}
