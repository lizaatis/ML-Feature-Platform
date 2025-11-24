package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gorilla/mux"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/redis/go-redis/v9"
)

// End of imports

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

var (
	apiRequests = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "api_requests_total",
			Help: "Total number of API requests",
		},
		[]string{"endpoint", "status"},
	)

	apiLatency = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "api_latency_seconds",
			Help:    "API request latency",
			Buckets: prometheus.ExponentialBuckets(0.001, 2, 10),
		},
		[]string{"endpoint"},
	)

	redisLatency = prometheus.NewHistogram(
		prometheus.HistogramOpts{
			Name:    "api_redis_latency_seconds",
			Help:    "Redis read latency",
			Buckets: prometheus.ExponentialBuckets(0.001, 2, 10),
		},
	)
)

func init() {
	prometheus.MustRegister(apiRequests)
	prometheus.MustRegister(apiLatency)
	prometheus.MustRegister(redisLatency)
}

func main() {
	// Configuration
	redisAddr := getEnv("REDIS_ADDR", "localhost:6379")
	redisPassword := getEnv("REDIS_PASSWORD", "")
	apiPort := getEnv("API_PORT", "8080")
	metricsPort := getEnv("METRICS_PORT", "2114")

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

	// Setup router
	r := mux.NewRouter()

	// API routes
	api := r.PathPrefix("/api/v1").Subrouter()
	api.HandleFunc("/features/user/{id}", getFeaturesHandler(rdb, ctx)).Methods("GET")
	api.HandleFunc("/health", healthHandler).Methods("GET")

	// Metrics endpoint
	r.Handle("/metrics", promhttp.Handler())

	// Start metrics server
	go func() {
		metricsRouter := mux.NewRouter()
		metricsRouter.Handle("/metrics", promhttp.Handler())
		log.Printf("Metrics server started on :%s/metrics", metricsPort)
		if err := http.ListenAndServe(":"+metricsPort, metricsRouter); err != nil {
			log.Printf("Metrics server error: %v", err)
		}
	}()

	// Start API server
	log.Printf("API server started on :%s", apiPort)
	if err := http.ListenAndServe(":"+apiPort, r); err != nil {
		log.Fatalf("Failed to start API server: %v", err)
	}
}

func getFeaturesHandler(rdb *redis.Client, ctx context.Context) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		vars := mux.Vars(r)
		userID := vars["id"]

		// Set content type
		w.Header().Set("Content-Type", "application/json")

		// Get features from Redis
		key := fmt.Sprintf("features:user:%s", userID)
		redisStart := time.Now()
		val, err := rdb.Get(ctx, key).Result()
		redisLatency.Observe(time.Since(redisStart).Seconds())

		if err == redis.Nil {
			// User not found
			w.WriteHeader(http.StatusNotFound)
			response := map[string]string{
				"error":   "User not found",
				"user_id": userID,
			}
			json.NewEncoder(w).Encode(response)
			apiRequests.WithLabelValues("/features/user/{id}", "404").Inc()
			apiLatency.WithLabelValues("/features/user/{id}").Observe(time.Since(start).Seconds())
			return
		} else if err != nil {
			// Redis error
			log.Printf("Redis error: %v", err)
			w.WriteHeader(http.StatusInternalServerError)
			response := map[string]string{
				"error": "Internal server error",
			}
			json.NewEncoder(w).Encode(response)
			apiRequests.WithLabelValues("/features/user/{id}", "500").Inc()
			apiLatency.WithLabelValues("/features/user/{id}").Observe(time.Since(start).Seconds())
			return
		}

		// Parse features
		var features UserFeatures
		if err := json.Unmarshal([]byte(val), &features); err != nil {
			log.Printf("Error unmarshaling features: %v", err)
			w.WriteHeader(http.StatusInternalServerError)
			response := map[string]string{
				"error": "Internal server error",
			}
			json.NewEncoder(w).Encode(response)
			apiRequests.WithLabelValues("/features/user/{id}", "500").Inc()
			apiLatency.WithLabelValues("/features/user/{id}").Observe(time.Since(start).Seconds())
			return
		}

		// Return features
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(features)
		apiRequests.WithLabelValues("/features/user/{id}", "200").Inc()
		apiLatency.WithLabelValues("/features/user/{id}").Observe(time.Since(start).Seconds())
	}
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	response := map[string]string{
		"status":  "healthy",
		"service": "api",
	}
	json.NewEncoder(w).Encode(response)
	apiRequests.WithLabelValues("/health", "200").Inc()
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
