package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/IBM/sarama"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"net/http"
)

// UserEvent represents a simulated user interaction event
type UserEvent struct {
	UserID    string    `json:"user_id"`
	EventType string    `json:"event_type"` // "view", "click", "like", "share"
	PostID    string    `json:"post_id"`
	Timestamp time.Time `json:"timestamp"`
	Duration  float64   `json:"duration"` // seconds
}

var (
	eventsProduced = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "producer_events_produced_total",
			Help: "Total number of events produced",
		},
		[]string{"event_type"},
	)

	producerErrors = prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "producer_errors_total",
			Help: "Total number of producer errors",
		},
	)

	producerLatency = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "producer_latency_seconds",
			Help:    "Latency of producing events",
			Buckets: prometheus.ExponentialBuckets(0.001, 2, 10),
		},
		[]string{"event_type"},
	)
)

func init() {
	prometheus.MustRegister(eventsProduced)
	prometheus.MustRegister(producerErrors)
	prometheus.MustRegister(producerLatency)
}

func main() {
	// Configuration
	brokers := getEnv("KAFKA_BROKERS", "localhost:9092")
	topic := getEnv("KAFKA_TOPIC", "user-events")
	eventsPerSecond := getEnvInt("EVENTS_PER_SECOND", 10)
	metricsPort := getEnv("METRICS_PORT", "2112")

	// Setup Kafka producer
	config := sarama.NewConfig()
	config.Producer.Return.Successes = true
	config.Producer.RequiredAcks = sarama.WaitForAll
	config.Producer.Retry.Max = 5

	producer, err := sarama.NewSyncProducer([]string{brokers}, config)
	if err != nil {
		log.Fatalf("Failed to create Kafka producer: %v", err)
	}
	defer producer.Close()

	log.Printf("Producer started. Brokers: %s, Topic: %s, Rate: %d events/sec", brokers, topic, eventsPerSecond)

	// Start metrics server
	go func() {
		http.Handle("/metrics", promhttp.Handler())
		log.Printf("Metrics server started on :%s/metrics", metricsPort)
		if err := http.ListenAndServe(":"+metricsPort, nil); err != nil {
			log.Printf("Metrics server error: %v", err)
		}
	}()

	// Setup graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Event generation loop
	ticker := time.NewTicker(time.Second / time.Duration(eventsPerSecond))
	defer ticker.Stop()

	eventTypes := []string{"view", "click", "like", "share"}
	userIDs := generateUserIDs(1000) // Simulate 1000 users
	postIDs := generatePostIDs(10000) // Simulate 10000 posts

	// Create a random source seeded with current time
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	for {
		select {
		case <-sigChan:
			log.Println("Shutting down producer...")
			return
		case <-ticker.C:
			event := generateEvent(rng, eventTypes, userIDs, postIDs)
			if err := produceEvent(producer, topic, event); err != nil {
				log.Printf("Error producing event: %v", err)
				producerErrors.Inc()
			}
		}
	}
}

func generateEvent(rng *rand.Rand, eventTypes, userIDs, postIDs []string) UserEvent {
	return UserEvent{
		UserID:    userIDs[rng.Intn(len(userIDs))],
		EventType: eventTypes[rng.Intn(len(eventTypes))],
		PostID:    postIDs[rng.Intn(len(postIDs))],
		Timestamp: time.Now(),
		Duration:  rng.Float64() * 60.0, // 0-60 seconds
	}
}

func produceEvent(producer sarama.SyncProducer, topic string, event UserEvent) error {
	start := time.Now()

	eventJSON, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal event: %w", err)
	}

	message := &sarama.ProducerMessage{
		Topic: topic,
		Value: sarama.StringEncoder(eventJSON),
	}

	partition, offset, err := producer.SendMessage(message)
	if err != nil {
		return fmt.Errorf("failed to send message: %w", err)
	}

	latency := time.Since(start).Seconds()
	eventsProduced.WithLabelValues(event.EventType).Inc()
	producerLatency.WithLabelValues(event.EventType).Observe(latency)

	log.Printf("Produced event: user=%s, type=%s, partition=%d, offset=%d, latency=%.3fs",
		event.UserID, event.EventType, partition, offset, latency)

	return nil
}

func generateUserIDs(count int) []string {
	ids := make([]string, count)
	for i := 0; i < count; i++ {
		ids[i] = fmt.Sprintf("user_%04d", i+1)
	}
	return ids
}

func generatePostIDs(count int) []string {
	ids := make([]string, count)
	for i := 0; i < count; i++ {
		ids[i] = fmt.Sprintf("post_%05d", i+1)
	}
	return ids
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

