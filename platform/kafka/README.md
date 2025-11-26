# Kafka Platform Service

This package provides Kafka integration for the wallet service, including producer and consumer functionality for event-driven architecture.

## Features

- 🔄 **Event Publishing**: Publish wallet, user, and transaction events
- 📨 **Message Consumption**: Consume and process events from Kafka topics
- 🛡️ **Error Handling**: Comprehensive error handling and retry logic
- 📊 **Health Monitoring**: Health checks for Kafka connectivity
- ⚡ **Performance**: Optimized producer and consumer configurations
- 🔧 **Configurable**: Flexible configuration options

## Usage

### Basic Setup

```go
package main

import (
    "context"
    "log"
    
    "gitlab.com/microservices3192527/wallet/config"
    "gitlab.com/microservices3192527/wallet/platform/kafka"
    "gitlab.com/microservices3192527/wallet/platform/logger"
)

func main() {
    // Create logger
    log := logger.NewDefaultLogger()
    ctx := context.Background()

    // Load configuration
    cfg, err := config.LoadVault(log)
    if err != nil {
        log.Fatal(ctx, "Failed to load config", zap.Error(err))
    }

    // Create Kafka manager
    kafkaManager, err := kafka.NewKafkaManager(cfg, log)
    if err != nil {
        log.Fatal(ctx, "Failed to create Kafka manager", zap.Error(err))
    }
    defer kafkaManager.Close()

    // Publish an event
    err = kafkaManager.PublishWalletEvent(ctx, "wallet.created", "wallet-123", map[string]interface{}{
        "balance": 1000.0,
        "currency": "USD",
    })
    if err != nil {
        log.Error(ctx, "Failed to publish event", zap.Error(err))
    }
}
```

### Custom Configuration

```go
// Create custom Kafka configuration
kafkaConfig := &kafka.KafkaConfig{
    Brokers:           []string{"localhost:9092"},
    Topic:             "wallet-events",
    SecurityProtocol:  "PLAINTEXT",
    ConsumerGroup:     "wallet-service",
    RetryMax:          5,
    RetryBackoff:      time.Second * 3,
    RequiredAcks:      sarama.WaitForAll,
    Compression:       sarama.SnappyCompression,
    FlushFrequency:    time.Millisecond * 100,
    FlushBytes:        1024 * 1024, // 1MB
    MaxMessageBytes:   1024 * 1024, // 1MB
    SessionTimeout:    time.Second * 30,
    HeartbeatInterval: time.Second * 3,
}

// Create Kafka manager with custom configuration
kafkaManager, err := kafka.NewKafkaManagerWithConfig(cfg, log, kafkaConfig)
```

### Event Publishing

```go
// Publish wallet events
err := kafkaManager.PublishWalletEvent(ctx, kafka.EventWalletCreated, "wallet-123", walletData)

// Publish user events
err := kafkaManager.PublishUserEvent(ctx, kafka.EventUserCreated, "user-456", userData)

// Publish custom messages
err := kafkaManager.PublishMessage(ctx, "custom-topic", "key", customData)
```

### Event Consumption

```go
// Create consumer handler
handler := kafka.NewDefaultConsumerHandler(log)

// Start consumer
err := kafkaManager.StartConsumer(ctx, handler)
if err != nil {
    log.Error(ctx, "Failed to start consumer", zap.Error(err))
}
```

## Event Types

### User Events
- `user.created` - User account created
- `user.updated` - User information updated
- `user.deleted` - User account deleted
- `user.kyc_updated` - KYC status updated

### Wallet Events
- `wallet.created` - Wallet created
- `wallet.updated` - Wallet updated
- `wallet.deleted` - Wallet deleted
- `wallet.suspended` - Wallet suspended
- `wallet.activated` - Wallet activated

### Transaction Events
- `transaction.created` - Transaction created
- `transaction.updated` - Transaction updated
- `transaction.failed` - Transaction failed
- `transaction.completed` - Transaction completed

### Account Events
- `account.created` - Account created
- `account.updated` - Account updated
- `account.deleted` - Account deleted

## Configuration

### Environment Variables

```env
# Kafka Configuration
KAFKA_BROKERS=localhost:9092
KAFKA_TOPIC=wallet-events
KAFKA_SECURITY_PROTOCOL=PLAINTEXT
```

### Vault Secrets

The Kafka configuration can also be loaded from Vault:

```bash
vault kv put secret/data/wallet/kafka \
  brokers="localhost:9092" \
  topic="wallet-events" \
  security_protocol="PLAINTEXT"
```

## Health Monitoring

```go
// Check Kafka health
err := kafkaManager.HealthCheck(ctx)
if err != nil {
    log.Error(ctx, "Kafka health check failed", zap.Error(err))
}
```

## Error Handling

The Kafka manager includes comprehensive error handling:

- **Connection Errors**: Automatic retry with exponential backoff
- **Message Serialization**: JSON marshaling with error handling
- **Producer Errors**: Detailed error logging and reporting
- **Consumer Errors**: Error channel monitoring and logging

## Performance Considerations

### Producer Configuration
- **Compression**: Snappy compression for better throughput
- **Batching**: Configurable flush frequency and batch size
- **Acknowledgment**: Configurable acknowledgment requirements
- **Retry Logic**: Exponential backoff for failed messages

### Consumer Configuration
- **Session Timeout**: Configurable session and heartbeat intervals
- **Offset Management**: Automatic offset management
- **Error Handling**: Comprehensive error monitoring

## Best Practices

1. **Event Design**: Keep events simple and focused
2. **Error Handling**: Always handle producer and consumer errors
3. **Monitoring**: Monitor Kafka metrics and health
4. **Configuration**: Use appropriate timeouts and retry settings
5. **Security**: Use SASL/SSL in production environments

## Dependencies

- `github.com/IBM/sarama` - Kafka client library
- `go.uber.org/zap` - Structured logging
- `gitlab.com/microservices3192527/wallet/config` - Configuration management
- `gitlab.com/microservices3192527/wallet/platform/logger` - Logging platform






