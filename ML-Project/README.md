# 🚀 NovaTech ML Feature Platform

A cloud-native, end-to-end machine learning infrastructure project built entirely in Go (Golang) to simulate large-scale data systems used at companies like Reddit. This platform helps develop hands-on experience with distributed systems, data streaming, feature engineering, and ML-ready data pipelines.

## Overview

The NovaTech ML Feature Platform mimics how real production systems compute, store, and serve machine-learning features for personalization, recommendations, and content ranking. It processes simulated "user events" (likes, clicks, views) in real time, aggregates engagement metrics, and exposes feature vectors through an API.

## Architecture

The platform consists of three core microservices:

### 1. Producer Service (Data Ingestion)
- Generates continuous simulated user events (like, click, view, share)
- Streams events to a Kafka-compatible broker (Redpanda)
- Represents real-time user activity logs

### 2. Aggregator Service (Feature Computation Engine)
- Consumes the event stream from Kafka
- Aggregates actions per user (views, clicks, likes)
- Computes rolling feature vectors (engagement scores, average duration)
- Writes computed features to Redis (feature store)
- Exposes Prometheus metrics for observability

### 3. API Service (Feature Serving Layer)
- Provides REST endpoints (`/api/v1/features/user/<id>`) for retrieving user features
- Enables integration with other systems (e.g., recommendation models)
- Includes health checks and metrics endpoints

### Supporting Components

- **Redis**: Feature store for storing and retrieving computed user features
- **Redpanda (Kafka)**: Data pipeline backbone for streaming user events
- **Prometheus**: Metrics collection and monitoring
- **Grafana**: Visualization and dashboards

## Features

- **Real-time Event Processing**: Stream-based architecture using Kafka/Redpanda
- **Feature Engineering**: Computes metrics like `views_1h`, `clicks_1h`, `avg_duration_1h`, and weighted engagement scores
- **Low-latency Feature Serving**: Redis-backed feature store for fast retrieval
- **Observability**: Prometheus metrics for throughput, latency, and service health
- **Containerization**: Docker Compose for local deployment
- **Production-ready**: Error handling, graceful shutdowns, and health checks

## Prerequisites

- Go 1.21 or later
- Docker and Docker Compose
- Make (optional, for convenience commands)

## Quick Start

### 1. Clone and Setup

```bash
git clone <repository-url>
cd ML-Project
```

### 2. Start All Services with Docker Compose

```bash
docker-compose up -d
```

This will start:
- Redpanda (Kafka) on port 19092
- Redis on port 6379
- Prometheus on port 9090
- Grafana on port 3000
- Producer service (metrics on port 2112)
- Aggregator service (metrics on port 2113)
- API service on port 8080 (metrics on port 2114)

### 3. Verify Services

Check that all services are running:

```bash
docker-compose ps
```

### 4. Test the API

Wait a few seconds for events to be generated and processed, then query a user's features:

```bash
# Get features for a user (replace user_0001 with any user ID)
curl http://localhost:8080/api/v1/features/user/user_0001

# Health check
curl http://localhost:8080/api/v1/health
```

### 5. View Metrics

- **Prometheus**: http://localhost:9090
- **Grafana**: http://localhost:3000 (admin/admin)
- **Producer Metrics**: http://localhost:2112/metrics
- **Aggregator Metrics**: http://localhost:2113/metrics
- **API Metrics**: http://localhost:2114/metrics

## Local Development

### Run Services Locally (without Docker)

1. **Start Infrastructure** (Redis, Redpanda, Prometheus):
   ```bash
   docker-compose up -d redpanda redis prometheus grafana
   ```

2. **Run Producer**:
   ```bash
   cd cmd/producer
   go run main.go
   ```

3. **Run Aggregator**:
   ```bash
   cd cmd/aggregator
   go run main.go
   ```

4. **Run API**:
   ```bash
   cd cmd/api
   go run main.go
   ```

### Environment Variables

#### Producer Service
- `KAFKA_BROKERS`: Kafka broker addresses (default: `localhost:9092`)
- `KAFKA_TOPIC`: Topic name (default: `user-events`)
- `EVENTS_PER_SECOND`: Event generation rate (default: `10`)
- `METRICS_PORT`: Metrics server port (default: `2112`)

#### Aggregator Service
- `KAFKA_BROKERS`: Kafka broker addresses (default: `localhost:9092`)
- `KAFKA_TOPIC`: Topic name (default: `user-events`)
- `CONSUMER_GROUP`: Consumer group ID (default: `feature-aggregator`)
- `REDIS_ADDR`: Redis address (default: `localhost:6379`)
- `REDIS_PASSWORD`: Redis password (default: empty)
- `METRICS_PORT`: Metrics server port (default: `2113`)
- `WINDOW_SIZE_MINUTES`: Feature window size in minutes (default: `60`)

#### API Service
- `REDIS_ADDR`: Redis address (default: `localhost:6379`)
- `REDIS_PASSWORD`: Redis password (default: empty)
- `API_PORT`: API server port (default: `8080`)
- `METRICS_PORT`: Metrics server port (default: `2114`)

## API Endpoints

### Get User Features
```http
GET /api/v1/features/user/{user_id}
```

**Response:**
```json
{
  "user_id": "user_0001",
  "views_1h": 15,
  "clicks_1h": 8,
  "likes_1h": 3,
  "shares_1h": 1,
  "avg_duration_1h": 12.5,
  "engagement_score": 45.0,
  "last_updated": "2024-01-15T10:30:00Z"
}
```

### Health Check
```http
GET /api/v1/health
```

**Response:**
```json
{
  "status": "healthy",
  "service": "api"
}
```

## Feature Engineering

The platform computes the following features per user:

- **views_1h**: Number of view events in the last hour
- **clicks_1h**: Number of click events in the last hour
- **likes_1h**: Number of like events in the last hour
- **shares_1h**: Number of share events in the last hour
- **avg_duration_1h**: Average duration of events in the last hour
- **engagement_score**: Weighted sum of events (views=1, clicks=2, likes=3, shares=5)

## Testing

Run unit tests:

```bash
go test ./pkg/features/...
```

Run all tests:

```bash
go test ./...
```

## Monitoring

### Prometheus Metrics

The platform exposes the following metrics:

**Producer:**
- `producer_events_produced_total`: Total events produced by type
- `producer_errors_total`: Total producer errors
- `producer_latency_seconds`: Event production latency

**Aggregator:**
- `aggregator_events_consumed_total`: Total events consumed by type
- `aggregator_features_written_total`: Total features written to Redis
- `aggregator_errors_total`: Total aggregator errors
- `aggregator_processing_latency_seconds`: Event processing latency
- `aggregator_redis_latency_seconds`: Redis write latency

**API:**
- `api_requests_total`: Total API requests by endpoint and status
- `api_latency_seconds`: API request latency
- `api_redis_latency_seconds`: Redis read latency

### Grafana Dashboards

Access Grafana at http://localhost:3000 and create dashboards to visualize:
- Event throughput
- Processing latency
- Feature computation rates
- Service health

## Project Structure

```
ML-Project/
├── cmd/
│   ├── producer/        # Producer service
│   ├── aggregator/      # Aggregator service
│   └── api/             # API service
├── pkg/
│   └── features/        # Feature computation logic and tests
├── config/
│   ├── prometheus.yml   # Prometheus configuration
│   └── grafana/         # Grafana provisioning
├── docker-compose.yml   # Docker Compose configuration
├── Dockerfile.*         # Dockerfiles for each service
├── go.mod               # Go module definition
└── README.md            # This file
```

## Future Enhancements

- [ ] OpenTelemetry tracing for distributed request visibility
- [ ] Batch feature backfilling (historical data)
- [ ] Lightweight recommendation model consuming API features
- [ ] AWS EKS or GKE deployment with Terraform
- [ ] Grafana dashboards for feature trends per user
- [ ] Kubernetes manifests for production deployment
- [ ] CI/CD pipeline with GitHub Actions

## Troubleshooting

### Services not starting
```bash
# Check logs
docker-compose logs -f

# Restart services
docker-compose restart
```

### Redis connection errors
Ensure Redis is running and accessible:
```bash
docker-compose ps redis
redis-cli -h localhost ping
```

### Kafka/Redpanda connection errors
Check that Redpanda is running:
```bash
docker-compose ps redpanda
```

### No features returned
1. Wait a few seconds for events to be generated and processed
2. Check aggregator logs: `docker-compose logs aggregator`
3. Verify events are being produced: `docker-compose logs producer`

## License

This project is for educational and portfolio purposes.

## Author

**Elizabeth Atieno**

Built to demonstrate expertise in:
- Distributed systems
- Data streaming
- Feature engineering
- ML infrastructure
- Cloud-native architectures

