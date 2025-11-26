package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/IBM/sarama"
	"gitlab.com/microservices3192527/wallet/config"
	"gitlab.com/microservices3192527/wallet/platform/logger"
	"go.uber.org/zap"
)

// KafkaManager manages Kafka producer and consumer
type KafkaManager struct {
	producer sarama.SyncProducer
	consumer sarama.ConsumerGroup
	config   *config.VaultConfig
	logger   logger.Logger
}

// KafkaConfig holds Kafka configuration
type KafkaConfig struct {
	Brokers           []string
	Topic             string
	SecurityProtocol  string
	ConsumerGroup     string
	RetryMax          int
	RetryBackoff      time.Duration
	RequiredAcks      sarama.RequiredAcks
	Compression       sarama.CompressionCodec
	FlushFrequency    time.Duration
	FlushBytes        int
	MaxMessageBytes   int
	SessionTimeout    time.Duration
	HeartbeatInterval time.Duration
}

// DefaultKafkaConfig returns default Kafka configuration
func DefaultKafkaConfig() *KafkaConfig {
	return &KafkaConfig{
		Brokers:           []string{"localhost:9092"},
		Topic:             "wallet-events",
		SecurityProtocol:  "PLAINTEXT",
		ConsumerGroup:     "wallet-service",
		RetryMax:          3,
		RetryBackoff:      time.Second * 2,
		RequiredAcks:      sarama.WaitForAll,
		Compression:       sarama.CompressionSnappy,
		FlushFrequency:    time.Millisecond * 100,
		FlushBytes:        1024 * 1024, // 1MB
		MaxMessageBytes:   1024 * 1024, // 1MB
		SessionTimeout:    time.Second * 30,
		HeartbeatInterval: time.Second * 3,
	}
}

// NewKafkaManager creates a new Kafka manager
func NewKafkaManager(cfg *config.VaultConfig, log logger.Logger) (*KafkaManager, error) {
	return NewKafkaManagerWithConfig(cfg, log, DefaultKafkaConfig())
}

// NewKafkaManagerWithConfig creates a new Kafka manager with custom configuration
func NewKafkaManagerWithConfig(cfg *config.VaultConfig, log logger.Logger, kafkaConfig *KafkaConfig) (*KafkaManager, error) {
	ctx := context.Background()

	// Parse brokers from config
	var brokers []string
	if cfg.KafkaBrokers != "" {
		brokers = []string{cfg.KafkaBrokers}
	} else {
		brokers = kafkaConfig.Brokers
	}

	log.Info(ctx, "initializing Kafka manager",
		zap.Strings("brokers", brokers),
		zap.String("topic", kafkaConfig.Topic),
		zap.String("consumer_group", kafkaConfig.ConsumerGroup),
	)

	// Producer configuration
	producerConfig := sarama.NewConfig()
	producerConfig.Producer.RequiredAcks = kafkaConfig.RequiredAcks
	producerConfig.Producer.Retry.Max = kafkaConfig.RetryMax
	producerConfig.Producer.Retry.Backoff = kafkaConfig.RetryBackoff
	producerConfig.Producer.Compression = kafkaConfig.Compression
	producerConfig.Producer.Flush.Frequency = kafkaConfig.FlushFrequency
	producerConfig.Producer.Flush.Bytes = kafkaConfig.FlushBytes
	producerConfig.Producer.MaxMessageBytes = kafkaConfig.MaxMessageBytes
	producerConfig.Producer.Return.Successes = true
	producerConfig.Producer.Return.Errors = true

	// Consumer configuration
	consumerConfig := sarama.NewConfig()
	consumerConfig.Consumer.Group.Session.Timeout = kafkaConfig.SessionTimeout
	consumerConfig.Consumer.Group.Heartbeat.Interval = kafkaConfig.HeartbeatInterval
	consumerConfig.Consumer.Offsets.Initial = sarama.OffsetNewest
	consumerConfig.Consumer.Return.Errors = true

	// Create producer
	producer, err := sarama.NewSyncProducer(brokers, producerConfig)
	if err != nil {
		log.Error(ctx, "failed to create Kafka producer", zap.Error(err))
		return nil, fmt.Errorf("failed to create Kafka producer: %w", err)
	}

	// Create consumer group
	consumer, err := sarama.NewConsumerGroup(brokers, kafkaConfig.ConsumerGroup, consumerConfig)
	if err != nil {
		log.Error(ctx, "failed to create Kafka consumer group", zap.Error(err))
		producer.Close()
		return nil, fmt.Errorf("failed to create Kafka consumer group: %w", err)
	}

	log.Info(ctx, "Kafka manager initialized successfully",
		zap.Strings("brokers", brokers),
		zap.String("topic", kafkaConfig.Topic),
	)

	return &KafkaManager{
		producer: producer,
		consumer: consumer,
		config:   cfg,
		logger:   log,
	}, nil
}

// PublishMessage publishes a message to Kafka
func (km *KafkaManager) PublishMessage(ctx context.Context, topic string, key string, message interface{}) error {
	// Serialize message to JSON
	messageBytes, err := json.Marshal(message)
	if err != nil {
		km.logger.Error(ctx, "failed to marshal message", zap.Error(err))
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	// Create producer message
	producerMessage := &sarama.ProducerMessage{
		Topic: topic,
		Key:   sarama.StringEncoder(key),
		Value: sarama.ByteEncoder(messageBytes),
		Headers: []sarama.RecordHeader{
			{
				Key:   []byte("content-type"),
				Value: []byte("application/json"),
			},
			{
				Key:   []byte("timestamp"),
				Value: []byte(time.Now().Format(time.RFC3339)),
			},
		},
	}

	// Send message
	partition, offset, err := km.producer.SendMessage(producerMessage)
	if err != nil {
		km.logger.Error(ctx, "failed to send message to Kafka",
			zap.String("topic", topic),
			zap.String("key", key),
			zap.Error(err),
		)
		return fmt.Errorf("failed to send message to Kafka: %w", err)
	}

	km.logger.Info(ctx, "message published to Kafka",
		zap.String("topic", topic),
		zap.String("key", key),
		zap.Int32("partition", partition),
		zap.Int64("offset", offset),
	)

	return nil
}

// PublishWalletEvent publishes a wallet event
func (km *KafkaManager) PublishWalletEvent(ctx context.Context, eventType string, walletID string, data interface{}) error {
	event := WalletEvent{
		EventType: eventType,
		WalletID:  walletID,
		Data:      data,
		Timestamp: time.Now(),
	}

	return km.PublishMessage(ctx, km.config.KafkaTopic, walletID, event)
}

// PublishUserEvent publishes a user event
func (km *KafkaManager) PublishUserEvent(ctx context.Context, eventType string, userID string, data interface{}) error {
	event := UserEvent{
		EventType: eventType,
		UserID:    userID,
		Data:      data,
		Timestamp: time.Now(),
	}

	return km.PublishMessage(ctx, km.config.KafkaTopic, userID, event)
}

// StartConsumer starts the Kafka consumer
func (km *KafkaManager) StartConsumer(ctx context.Context, handler ConsumerHandler) error {
	km.logger.Info(ctx, "starting Kafka consumer",
		zap.String("topic", km.config.KafkaTopic),
		zap.String("consumer_group", "wallet-service"),
	)

	// Start consuming messages
	go func() {
		for {
			select {
			case <-ctx.Done():
				km.logger.Info(ctx, "stopping Kafka consumer")
				return
			default:
				err := km.consumer.Consume(ctx, []string{km.config.KafkaTopic}, handler)
				if err != nil {
					km.logger.Error(ctx, "error consuming messages", zap.Error(err))
					time.Sleep(time.Second * 5) // Wait before retrying
				}
			}
		}
	}()

	// Handle consumer errors
	go func() {
		for err := range km.consumer.Errors() {
			km.logger.Error(ctx, "Kafka consumer error", zap.Error(err))
		}
	}()

	return nil
}

// HealthCheck performs a health check on Kafka
func (km *KafkaManager) HealthCheck(ctx context.Context) error {
	// Try to get metadata from brokers
	brokers := []string{km.config.KafkaBrokers}
	config := sarama.NewConfig()
	config.Net.DialTimeout = time.Second * 5
	config.Net.ReadTimeout = time.Second * 5

	client, err := sarama.NewClient(brokers, config)
	if err != nil {
		km.logger.Error(ctx, "Kafka health check failed", zap.Error(err))
		return fmt.Errorf("Kafka health check failed: %w", err)
	}
	defer client.Close()

	// Get broker metadata
	brokersInfo := client.Brokers()
	km.logger.Debug(ctx, "Kafka health check successful",
		zap.Int("broker_count", len(brokersInfo)),
	)

	return nil
}

// Close closes the Kafka manager
func (km *KafkaManager) Close() error {
	km.logger.Info(context.Background(), "closing Kafka manager")

	var err error
	if km.producer != nil {
		if closeErr := km.producer.Close(); closeErr != nil {
			err = closeErr
		}
	}

	if km.consumer != nil {
		if closeErr := km.consumer.Close(); closeErr != nil {
			err = closeErr
		}
	}

	return err
}

// GetProducer returns the underlying producer
func (km *KafkaManager) GetProducer() sarama.SyncProducer {
	return km.producer
}

// GetConsumer returns the underlying consumer
func (km *KafkaManager) GetConsumer() sarama.ConsumerGroup {
	return km.consumer
}
