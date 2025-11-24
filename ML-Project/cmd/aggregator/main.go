package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"net/http"

	"github.com/IBM/sarama"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/redis/go-redis/v9"
)

// UserEvent represents a user interaction event
type UserEvent struct {
	UserID    string    `json:"user_id"`
	EventType string    `json:"event_type"`
	PostID    string    `json:"post_id"`
	Timestamp time.Time `json:"timestamp"`
	Duration  float64   `json:"duration"`
}

// UserFeatures represents computed features for a user
type UserFeatures struct {
	UserID          string    `json:"user_id"`
	Views1h         int       `json:"views_1h"`
	Clicks1h        int       `json:"clicks_1h"`
	Likes1h         int       `json:"likes_1h"`
	Shares1h        int       `json:"shares_1h"`
	AvgDuration1h   float64   `json:"avg_duration_1h"`
	EngagementScore float64   `json:"engagement_score"`
	LastUpdated     time.Time `json:"last_updated"`
}

// FeatureWindow tracks events in a time window
type FeatureWindow struct {
	mu          sync.RWMutex
	events      []UserEvent
	windowSize  time.Duration
	lastCleanup time.Time
}

var (
	eventsConsumed = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "aggregator_events_consumed_total",
			Help: "Total number of events consumed",
		},
		[]string{"event_type"},
	)

	featuresWritten = prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "aggregator_features_written_total",
			Help: "Total number of features written to Redis",
		},
	)

	aggregatorErrors = prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "aggregator_errors_total",
			Help: "Total number of aggregator errors",
		},
	)

	processingLatency = prometheus.NewHistogram(
		prometheus.HistogramOpts{
			Name:    "aggregator_processing_latency_seconds",
			Help:    "Latency of processing events",
			Buckets: prometheus.ExponentialBuckets(0.001, 2, 10),
		},
	)

	redisLatency = prometheus.NewHistogram(
		prometheus.HistogramOpts{
			Name:    "aggregator_redis_latency_seconds",
			Help:    "Latency of Redis operations",
			Buckets: prometheus.ExponentialBuckets(0.001, 2, 10),
		},
	)
)

func init() {
	prometheus.MustRegister(eventsConsumed)
	prometheus.MustRegister(featuresWritten)
	prometheus.MustRegister(aggregatorErrors)
	prometheus.MustRegister(processingLatency)
	prometheus.MustRegister(redisLatency)
}

func main() {
	// Configuration
	brokers := getEnv("KAFKA_BROKERS", "localhost:9092")
	topic := getEnv("KAFKA_TOPIC", "user-events")
	consumerGroup := getEnv("CONSUMER_GROUP", "feature-aggregator")
	redisAddr := getEnv("REDIS_ADDR", "localhost:6379")
	redisPassword := getEnv("REDIS_PASSWORD", "")
	metricsPort := getEnv("METRICS_PORT", "2113")
	windowSize := time.Duration(getEnvInt("WINDOW_SIZE_MINUTES", 60)) * time.Minute

	// Setup Redis client
	rdb := redis.NewClient(&redis.Options{
		Addr:     redisAddr,
		Password: redisPassword,
		DB:       0,
	})
	defer rdb.Close()

	// Test Redis connection
	ctx := context.Background()
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}
	log.Println("Connected to Redis")

	// Setup Kafka consumer
	config := sarama.NewConfig()
	// Let Sarama auto-negotiate version with Redpanda (like producer does)
	config.Consumer.Group.Rebalance.Strategy = sarama.NewBalanceStrategyRoundRobin()
	config.Consumer.Offsets.Initial = sarama.OffsetOldest
	config.Net.DialTimeout = 10 * time.Second
	config.Net.ReadTimeout = 10 * time.Second
	config.Net.WriteTimeout = 10 * time.Second
	config.Metadata.Retry.Max = 5
	config.Metadata.Retry.Backoff = 200 * time.Millisecond

	// Retry connecting to Kafka with exponential backoff
	var consumer sarama.ConsumerGroup
	maxRetries := 10
	for i := 0; i < maxRetries; i++ {
		var err error
		consumer, err = sarama.NewConsumerGroup([]string{brokers}, consumerGroup, config)
		if err == nil {
			break
		}
		if i < maxRetries-1 {
			waitTime := time.Duration(i+1) * 2 * time.Second
			log.Printf("Failed to create consumer group (attempt %d/%d): %v. Retrying in %v...", i+1, maxRetries, err, waitTime)
			time.Sleep(waitTime)
		} else {
			log.Fatalf("Failed to create consumer group after %d attempts: %v", maxRetries, err)
		}
	}
	defer consumer.Close()

	log.Printf("Aggregator started. Brokers: %s, Topic: %s, Group: %s, Window: %v",
		brokers, topic, consumerGroup, windowSize)

	// Start metrics server
	go func() {
		http.Handle("/metrics", promhttp.Handler())
		log.Printf("Metrics server started on :%s/metrics", metricsPort)
		if err := http.ListenAndServe(":"+metricsPort, nil); err != nil {
			log.Printf("Metrics server error: %v", err)
		}
	}()

	// Feature windows per user
	windows := make(map[string]*FeatureWindow)
	var windowsMu sync.RWMutex

	// Cleanup old events periodically
	go func() {
		ticker := time.NewTicker(1 * time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			windowsMu.Lock()
			now := time.Now()
			for userID, window := range windows {
				window.mu.Lock()
				window.cleanup(now)
				if len(window.events) == 0 && now.Sub(window.lastCleanup) > 5*time.Minute {
					delete(windows, userID)
				}
				window.mu.Unlock()
			}
			windowsMu.Unlock()
		}
	}()

	// Consumer handler
	handler := &ConsumerHandler{
		windows:    windows,
		windowsMu:  &windowsMu,
		rdb:        rdb,
		ctx:        ctx,
		windowSize: windowSize,
	}

	// Setup graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Start consuming
	go func() {
		for {
			if err := consumer.Consume(ctx, []string{topic}, handler); err != nil {
				log.Printf("Error from consumer: %v", err)
				aggregatorErrors.Inc()
			}
		}
	}()

	<-sigChan
	log.Println("Shutting down aggregator...")
}

type ConsumerHandler struct {
	windows    map[string]*FeatureWindow
	windowsMu  *sync.RWMutex
	rdb        *redis.Client
	ctx        context.Context
	windowSize time.Duration
}

func (h *ConsumerHandler) Setup(sarama.ConsumerGroupSession) error   { return nil }
func (h *ConsumerHandler) Cleanup(sarama.ConsumerGroupSession) error { return nil }

func (h *ConsumerHandler) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	for {
		select {
		case message := <-claim.Messages():
			if message == nil {
				return nil
			}

			start := time.Now()
			var event UserEvent
			if err := json.Unmarshal(message.Value, &event); err != nil {
				log.Printf("Error unmarshaling event: %v", err)
				aggregatorErrors.Inc()
				session.MarkMessage(message, "")
				continue
			}

			// Parse timestamp if it's a string
			if event.Timestamp.IsZero() {
				event.Timestamp = time.Now()
			}

			// Get or create window for user
			h.windowsMu.Lock()
			window, exists := h.windows[event.UserID]
			if !exists {
				window = &FeatureWindow{
					events:      make([]UserEvent, 0),
					windowSize:  h.windowSize,
					lastCleanup: time.Now(),
				}
				h.windows[event.UserID] = window
			}
			h.windowsMu.Unlock()

			// Add event to window
			window.mu.Lock()
			window.events = append(window.events, event)
			window.cleanup(time.Now())
			window.mu.Unlock()

			// Compute and store features
			features := h.computeFeatures(event.UserID, window)
			if err := h.storeFeatures(features); err != nil {
				log.Printf("Error storing features: %v", err)
				aggregatorErrors.Inc()
			} else {
				featuresWritten.Inc()
			}

			eventsConsumed.WithLabelValues(event.EventType).Inc()
			processingLatency.Observe(time.Since(start).Seconds())

			session.MarkMessage(message, "")

		case <-session.Context().Done():
			return nil
		}
	}
}

func (h *ConsumerHandler) computeFeatures(userID string, window *FeatureWindow) UserFeatures {
	window.mu.RLock()
	defer window.mu.RUnlock()

	features := UserFeatures{
		UserID:      userID,
		LastUpdated: time.Now(),
	}

	var totalDuration float64
	durationCount := 0

	for _, event := range window.events {
		switch event.EventType {
		case "view":
			features.Views1h++
		case "click":
			features.Clicks1h++
		case "like":
			features.Likes1h++
		case "share":
			features.Shares1h++
		}

		if event.Duration > 0 {
			totalDuration += event.Duration
			durationCount++
		}
	}

	if durationCount > 0 {
		features.AvgDuration1h = totalDuration / float64(durationCount)
	}

	// Compute engagement score: weighted sum
	// views=1, clicks=2, likes=3, shares=5
	features.EngagementScore = float64(features.Views1h)*1.0 +
		float64(features.Clicks1h)*2.0 +
		float64(features.Likes1h)*3.0 +
		float64(features.Shares1h)*5.0

	return features
}

func (h *ConsumerHandler) storeFeatures(features UserFeatures) error {
	start := time.Now()
	defer func() {
		redisLatency.Observe(time.Since(start).Seconds())
	}()

	featuresJSON, err := json.Marshal(features)
	if err != nil {
		return fmt.Errorf("failed to marshal features: %w", err)
	}

	key := fmt.Sprintf("features:user:%s", features.UserID)
	if err := h.rdb.Set(h.ctx, key, featuresJSON, 2*h.windowSize).Err(); err != nil {
		return fmt.Errorf("failed to set Redis key: %w", err)
	}

	return nil
}

func (fw *FeatureWindow) cleanup(now time.Time) {
	cutoff := now.Add(-fw.windowSize)
	validEvents := make([]UserEvent, 0)
	for _, event := range fw.events {
		if event.Timestamp.After(cutoff) {
			validEvents = append(validEvents, event)
		}
	}
	fw.events = validEvents
	fw.lastCleanup = now
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		var result int
		if _, err := fmt.Sscanf(value, "%d", &result); err == nil {
			return result
		}
	}
	return defaultValue
}
