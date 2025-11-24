# 📚 NovaTech ML Feature Platform - Complete Guide

## Table of Contents
1. [Repository Structure](#repository-structure)
2. [File-by-File Explanation](#file-by-file-explanation)
3. [How to Run the Project](#how-to-run-the-project)
4. [Concepts Learned](#concepts-learned)
5. [Docker Setup & Usage](#docker-setup--usage)
6. [Kubernetes Setup & Deployment](#kubernetes-setup--deployment)
7. [Tool Explanations](#tool-explanations)
8. [Skills Gained](#skills-gained)

---

## Repository Structure

```
ML-Project/
├── cmd/                    # Application entry points
│   ├── producer/          # Producer service
│   ├── aggregator/        # Aggregator service
│   └── api/               # API service
├── pkg/                    # Shared packages
│   └── features/          # Feature computation logic
├── config/                 # Configuration files
│   ├── prometheus.yml     # Prometheus config
│   └── grafana/           # Grafana provisioning
├── scripts/                # Utility scripts
├── docker-compose.yml      # Docker Compose configuration
├── Dockerfile.*           # Dockerfiles for each service
├── go.mod                 # Go module definition
├── Makefile              # Build automation
└── README.md             # Project overview
```

---

## File-by-File Explanation

### Core Application Files

#### `cmd/producer/main.go`
**Purpose**: Producer Service - Data Ingestion Layer

**What it does**:
- Generates simulated user events (view, click, like, share)
- Streams events to Kafka/Redpanda using the Sarama Kafka client
- Exposes Prometheus metrics for monitoring (events produced, latency, errors)
- Runs a metrics server on port 2112

**Key Components**:
- `UserEvent` struct: Represents a user interaction event
- Event generation loop: Creates events at configurable rate (default: 10/sec)
- Kafka producer: Uses Sarama library to send events to Kafka topic
- Prometheus metrics: Tracks production statistics

**Concepts**:
- Event-driven architecture
- Kafka producer patterns
- Metrics instrumentation
- Graceful shutdown handling

---

#### `cmd/aggregator/main.go`
**Purpose**: Aggregator Service - Feature Computation Engine

**What it does**:
- Consumes events from Kafka using consumer groups
- Aggregates events per user within a time window (default: 1 hour)
- Computes features: views_1h, clicks_1h, likes_1h, shares_1h, avg_duration_1h, engagement_score
- Stores computed features in Redis (feature store)
- Exposes Prometheus metrics on port 2113

**Key Components**:
- `ConsumerHandler`: Implements Kafka consumer group interface
- `FeatureWindow`: Tracks events in a sliding time window
- Feature computation: Aggregates and calculates engagement metrics
- Redis storage: Writes features with TTL for automatic expiration

**Concepts**:
- Kafka consumer groups
- Stream processing
- Feature engineering
- Time-windowed aggregations
- Redis as a feature store

---

#### `cmd/api/main.go`
**Purpose**: API Service - Feature Serving Layer

**What it does**:
- Provides REST API endpoints for retrieving user features
- Fetches features from Redis
- Returns JSON responses
- Includes health check endpoint
- Exposes Prometheus metrics on port 2114

**Key Endpoints**:
- `GET /api/v1/features/user/{id}`: Get features for a specific user
- `GET /api/v1/health`: Health check endpoint
- `GET /metrics`: Prometheus metrics endpoint

**Concepts**:
- REST API design
- Feature serving
- Low-latency data retrieval
- HTTP handlers and routing

---

#### `pkg/features/features.go`
**Purpose**: Shared feature computation logic

**What it does**:
- Contains reusable feature computation functions
- Implements engagement score calculation
- Provides testable business logic

**Key Functions**:
- `ComputeFeatures()`: Calculates all features from event list
- Engagement score formula: `views*1 + clicks*2 + likes*3 + shares*5`

---

#### `pkg/features/features_test.go`
**Purpose**: Unit tests for feature computation

**What it does**:
- Tests feature computation logic
- Validates engagement score calculations
- Ensures correctness of aggregations

**Test Cases**:
- Empty events
- Single event types
- Multiple event types
- Engagement score weights

---

### Configuration Files

#### `docker-compose.yml`
**Purpose**: Orchestrates all services in Docker

**What it defines**:
- 7 services: redpanda, redis, prometheus, grafana, producer, aggregator, api
- Network configuration
- Volume mounts for data persistence
- Environment variables
- Port mappings
- Service dependencies

**Key Services**:
- **redpanda**: Kafka-compatible message broker
- **redis**: Feature store database
- **prometheus**: Metrics collection
- **grafana**: Visualization dashboards
- **producer/aggregator/api**: Application services

---

#### `Dockerfile.producer`, `Dockerfile.aggregator`, `Dockerfile.api`
**Purpose**: Multi-stage Docker builds for each service

**Build Process**:
1. **Builder stage**: Compiles Go code
2. **Runtime stage**: Creates minimal Alpine image with binary

**Benefits**:
- Small final images (~10MB)
- Fast builds with layer caching
- Production-ready containers

---

#### `config/prometheus.yml`
**Purpose**: Prometheus scraping configuration

**What it does**:
- Defines scrape intervals (15 seconds)
- Configures targets for each service
- Sets up metric collection endpoints

**Scrape Targets**:
- Producer: `producer:2112/metrics`
- Aggregator: `aggregator:2113/metrics`
- API: `api:2114/metrics`

---

#### `config/grafana/provisioning/`
**Purpose**: Grafana auto-provisioning

**Files**:
- `datasources/prometheus.yml`: Auto-configures Prometheus as data source
- `dashboards/default.yml`: Configures dashboard provisioning

**Benefits**:
- No manual Grafana configuration needed
- Reproducible setup

---

#### `go.mod`
**Purpose**: Go module definition and dependencies

**Dependencies**:
- `github.com/IBM/sarama`: Kafka client library
- `github.com/redis/go-redis/v9`: Redis client
- `github.com/prometheus/client_golang`: Prometheus metrics
- `github.com/gorilla/mux`: HTTP router

---

#### `Makefile`
**Purpose**: Build automation and convenience commands

**Available Commands**:
- `make build`: Build all Docker images
- `make up`: Start all services
- `make down`: Stop all services
- `make test`: Run unit tests
- `make logs`: View service logs
- `make clean`: Remove containers and volumes

---

#### `scripts/test-api.sh`
**Purpose**: API testing script

**What it does**:
- Tests health endpoint
- Waits for events to be processed
- Tests feature retrieval for multiple users
- Uses `jq` for JSON formatting

---

## How to Run the Project

### Prerequisites Installation

#### 1. Install Docker
**macOS**:
```bash
# Using Homebrew
brew install --cask docker

# Or download from: https://www.docker.com/products/docker-desktop
```

**Linux (Ubuntu/Debian)**:
```bash
# Update package index
sudo apt-get update

# Install Docker
sudo apt-get install docker.io docker-compose

# Start Docker service
sudo systemctl start docker
sudo systemctl enable docker

# Add user to docker group (optional)
sudo usermod -aG docker $USER
```

**Windows**:
- Download Docker Desktop from: https://www.docker.com/products/docker-desktop
- Install and restart

**Verify Installation**:
```bash
docker --version
docker-compose --version
```

#### 2. Install Go (for local development)
**macOS**:
```bash
brew install go
```

**Linux**:
```bash
sudo apt-get install golang-go
```

**Windows**:
- Download from: https://golang.org/dl/
- Follow installation wizard

**Verify Installation**:
```bash
go version
```

---

### Running with Docker Compose (Recommended)

#### Step 1: Generate Go Dependencies
```bash
cd /Users/liz/ML-Project
go mod tidy
```

This downloads dependencies and generates `go.sum`.

#### Step 2: Start All Services
```bash
# Using Makefile
make up

# Or directly with Docker Compose
docker-compose up -d
```

The `-d` flag runs services in detached mode (background).

#### Step 3: Verify Services are Running
```bash
# Check status
docker-compose ps

# View logs
docker-compose logs -f

# Check specific service
docker-compose logs -f producer
```

#### Step 4: Test the API
Wait 10-15 seconds for services to initialize, then:

```bash
# Health check
curl http://localhost:8080/api/v1/health

# Get features for a user
curl http://localhost:8080/api/v1/features/user/user_0001

# Pretty print with jq
curl -s http://localhost:8080/api/v1/features/user/user_0001 | jq .
```

#### Step 5: Access Monitoring Tools
- **Prometheus**: http://localhost:9090
- **Grafana**: http://localhost:3000 (admin/admin)
- **Producer Metrics**: http://localhost:2112/metrics
- **Aggregator Metrics**: http://localhost:2113/metrics
- **API Metrics**: http://localhost:2114/metrics

#### Step 6: Stop Services
```bash
# Stop but keep data
docker-compose stop

# Stop and remove containers
docker-compose down

# Stop and remove everything including volumes
docker-compose down -v
```

---

### Running Locally (Without Docker)

#### Step 1: Start Infrastructure Services
```bash
# Start only infrastructure (Kafka, Redis, Prometheus, Grafana)
docker-compose up -d redpanda redis prometheus grafana
```

#### Step 2: Run Producer
```bash
cd cmd/producer
go run main.go
```

#### Step 3: Run Aggregator (in new terminal)
```bash
cd cmd/aggregator
go run main.go
```

#### Step 4: Run API (in new terminal)
```bash
cd cmd/api
go run main.go
```

---

### Running Tests

```bash
# Run all tests
go test ./...

# Run with verbose output
go test ./... -v

# Run specific package tests
go test ./pkg/features/... -v

# Run with coverage
go test ./... -cover
```

---

## Concepts Learned

### 1. Event-Driven Architecture
**What**: System design where services communicate via events

**In this project**:
- Producer generates events
- Events flow through Kafka
- Aggregator consumes and processes events
- Services are decoupled

**Benefits**:
- Scalability
- Resilience
- Loose coupling

---

### 2. Stream Processing
**What**: Processing data in real-time as it arrives

**In this project**:
- Events stream continuously from producer
- Aggregator processes events in real-time
- Features computed on-the-fly

**Key Concepts**:
- Consumer groups
- Offset management
- Backpressure handling

---

### 3. Feature Engineering
**What**: Creating ML-ready features from raw data

**In this project**:
- Aggregates: views_1h, clicks_1h, likes_1h, shares_1h
- Computed: avg_duration_1h, engagement_score
- Time-windowed: 1-hour rolling window

**Engagement Score Formula**:
```
engagement_score = views*1 + clicks*2 + likes*3 + shares*5
```

**Why**: Different actions have different importance (shares > likes > clicks > views)

---

### 4. Feature Store Pattern
**What**: Centralized storage for ML features

**In this project**:
- Redis stores computed features
- Key format: `features:user:{user_id}`
- TTL-based expiration (2x window size)
- Low-latency retrieval (<1ms)

**Benefits**:
- Fast feature serving
- Consistent feature access
- Version control for features

---

### 5. Microservices Architecture
**What**: Breaking application into independent services

**In this project**:
- **Producer**: Independent event generation
- **Aggregator**: Independent feature computation
- **API**: Independent feature serving

**Benefits**:
- Independent scaling
- Technology flexibility
- Fault isolation

---

### 6. Observability
**What**: Understanding system behavior through metrics, logs, traces

**In this project**:
- **Metrics**: Prometheus collects metrics
- **Visualization**: Grafana displays dashboards
- **Key Metrics**: Throughput, latency, errors

**Metrics Exposed**:
- Events produced/consumed
- Processing latency
- Redis operation latency
- API request counts and latency
- Error counts

---

### 7. Containerization
**What**: Packaging applications with dependencies

**In this project**:
- Each service in its own container
- Multi-stage Docker builds
- Docker Compose orchestration

**Benefits**:
- Consistent environments
- Easy deployment
- Isolation

---

### 8. Consumer Groups
**What**: Kafka pattern for parallel processing

**In this project**:
- Aggregator uses consumer group: `feature-aggregator`
- Enables horizontal scaling
- Automatic load balancing

**How it works**:
- Multiple aggregator instances can run
- Kafka distributes partitions across instances
- Each instance processes different partitions

---

### 9. Time-Windowed Aggregations
**What**: Computing metrics over fixed time periods

**In this project**:
- 1-hour rolling window
- Events older than 1 hour are discarded
- Features recomputed continuously

**Implementation**:
- Sliding window with cleanup
- Periodic garbage collection
- TTL-based expiration in Redis

---

### 10. Graceful Shutdown
**What**: Cleanly stopping services without data loss

**In this project**:
- Signal handling (SIGINT, SIGTERM)
- Finishing in-flight operations
- Closing connections properly

---

## Docker Setup & Usage

### What is Docker?

**Docker** is a containerization platform that packages applications with all dependencies into containers.

**Key Concepts**:
- **Container**: Lightweight, isolated environment
- **Image**: Template for containers
- **Dockerfile**: Instructions to build images
- **Docker Compose**: Tool to orchestrate multiple containers

---

### Docker Basics

#### View Running Containers
```bash
docker ps
docker-compose ps
```

#### View All Containers (including stopped)
```bash
docker ps -a
```

#### View Logs
```bash
# All services
docker-compose logs -f

# Specific service
docker-compose logs -f producer

# Last 100 lines
docker-compose logs --tail=100 producer
```

#### Execute Commands in Container
```bash
# Access Redis CLI
docker-compose exec redis redis-cli

# Access shell in container
docker-compose exec producer sh
```

#### Rebuild Images
```bash
# Rebuild specific service
docker-compose build producer

# Rebuild all services
docker-compose build

# Rebuild without cache
docker-compose build --no-cache
```

#### Clean Up
```bash
# Stop and remove containers
docker-compose down

# Remove volumes (deletes data)
docker-compose down -v

# Remove images
docker-compose down --rmi all

# Full cleanup
docker system prune -a --volumes
```

---

### Docker Compose Explained

**docker-compose.yml** orchestrates multiple services:

```yaml
services:
  producer:
    build: .                    # Build from Dockerfile
    environment:                # Environment variables
      - KAFKA_BROKERS=redpanda:9092
    depends_on:                 # Service dependencies
      - redpanda
    ports:                      # Port mappings (host:container)
      - "2112:2112"
```

**Key Sections**:
- **services**: Define each service
- **volumes**: Persistent data storage
- **networks**: Service networking (default created automatically)

---

## Kubernetes Setup & Deployment

### What is Kubernetes?

**Kubernetes (K8s)** is a container orchestration platform for managing containerized applications at scale.

**Key Concepts**:
- **Pod**: Smallest deployable unit (contains containers)
- **Deployment**: Manages pod replicas
- **Service**: Network access to pods
- **ConfigMap**: Configuration data
- **Secret**: Sensitive data
- **Namespace**: Virtual cluster isolation

---

### Prerequisites for Kubernetes

#### Option 1: Local Kubernetes (Minikube)
```bash
# Install Minikube
# macOS
brew install minikube

# Linux
curl -LO https://storage.googleapis.com/minikube/releases/latest/minikube-linux-amd64
sudo install minikube-linux-amd64 /usr/local/bin/minikube

# Start Minikube
minikube start

# Verify
kubectl get nodes
```

#### Option 2: Docker Desktop Kubernetes
1. Open Docker Desktop
2. Go to Settings → Kubernetes
3. Enable Kubernetes
4. Click "Apply & Restart"

#### Option 3: Cloud Kubernetes
- **AWS EKS**: Amazon Elastic Kubernetes Service
- **GKE**: Google Kubernetes Engine
- **AKS**: Azure Kubernetes Service

---

### Kubernetes Deployment Files

The Kubernetes manifests are located in the `k8s/` directory. See the individual files for detailed configurations.

---

### Deploying to Kubernetes

#### Step 1: Build and Push Images
```bash
# Build images
docker build -f Dockerfile.producer -t novatech-producer:latest .
docker build -f Dockerfile.aggregator -t novatech-aggregator:latest .
docker build -f Dockerfile.api -t novatech-api:latest .

# For local Kubernetes (Minikube)
eval $(minikube docker-env)
docker build -f Dockerfile.producer -t novatech-producer:latest .
docker build -f Dockerfile.aggregator -t novatech-aggregator:latest .
docker build -f Dockerfile.api -t novatech-api:latest .

# For cloud, tag and push to registry
docker tag novatech-producer:latest your-registry/novatech-producer:latest
docker push your-registry/novatech-producer:latest
```

#### Step 2: Apply Kubernetes Manifests
```bash
# Create namespace
kubectl apply -f k8s/namespace.yaml

# Apply all resources
kubectl apply -f k8s/

# Or apply individually
kubectl apply -f k8s/configmap.yaml
kubectl apply -f k8s/redis-deployment.yaml
kubectl apply -f k8s/producer-deployment.yaml
kubectl apply -f k8s/aggregator-deployment.yaml
kubectl apply -f k8s/api-deployment.yaml
```

#### Step 3: Verify Deployment
```bash
# Check pods
kubectl get pods -n novatech-ml

# Check services
kubectl get services -n novatech-ml

# Check deployments
kubectl get deployments -n novatech-ml

# View logs
kubectl logs -f deployment/producer -n novatech-ml
kubectl logs -f deployment/aggregator -n novatech-ml
kubectl logs -f deployment/api -n novatech-ml
```

#### Step 4: Access Services
```bash
# Port forward to access API locally
kubectl port-forward service/api 8080:8080 -n novatech-ml

# Or get service URL (for LoadBalancer)
kubectl get service api -n novatech-ml
```

#### Step 5: Scale Services
```bash
# Scale producer to 5 replicas
kubectl scale deployment producer --replicas=5 -n novatech-ml

# Scale aggregator to 10 replicas
kubectl scale deployment aggregator --replicas=10 -n novatech-ml
```

---

### Kubernetes Commands Cheat Sheet

```bash
# Get resources
kubectl get pods
kubectl get services
kubectl get deployments
kubectl get configmaps

# Describe resource
kubectl describe pod <pod-name> -n novatech-ml

# View logs
kubectl logs <pod-name> -n novatech-ml
kubectl logs -f deployment/producer -n novatech-ml

# Execute command in pod
kubectl exec -it <pod-name> -n novatech-ml -- sh

# Delete resources
kubectl delete deployment producer -n novatech-ml
kubectl delete -f k8s/

# Apply changes
kubectl apply -f k8s/

# Rollout restart
kubectl rollout restart deployment/producer -n novatech-ml
```

---

## Tool Explanations

### 1. Kafka / Redpanda

**What it is**: Distributed event streaming platform

**Purpose in this project**:
- Message broker for event streaming
- Decouples producer from aggregator
- Enables horizontal scaling

**Key Concepts**:
- **Topic**: Category/feed name (e.g., "user-events")
- **Partition**: Topic split for parallelism
- **Producer**: Sends messages to topics
- **Consumer**: Reads messages from topics
- **Consumer Group**: Multiple consumers working together
- **Offset**: Position in partition

**Why Redpanda over Kafka**:
- No JVM required
- Lower resource usage
- Kafka protocol compatible
- Easier to run locally

**How it's used**:
1. Producer sends events to "user-events" topic
2. Aggregator consumes from "user-events" topic
3. Events are distributed across partitions
4. Multiple aggregators can process in parallel

---

### 2. Redis

**What it is**: In-memory data structure store (key-value database)

**Purpose in this project**:
- Feature store for computed features
- Low-latency feature retrieval (<1ms)
- TTL-based automatic expiration

**Key Concepts**:
- **Key-Value Store**: Simple data model
- **TTL (Time To Live)**: Automatic expiration
- **In-Memory**: Fast but volatile (can persist to disk)

**Data Structure Used**:
```
Key: features:user:user_0001
Value: JSON string with features
TTL: 120 minutes (2x window size)
```

**Why Redis**:
- Extremely fast (sub-millisecond latency)
- Simple API
- Built-in expiration
- Widely used in production

**Redis Commands**:
```bash
# Connect to Redis
docker-compose exec redis redis-cli

# Get a key
GET features:user:user_0001

# List all feature keys
KEYS features:user:*

# Check TTL
TTL features:user:user_0001

# Monitor commands
MONITOR
```

---

### 3. Prometheus

**What it is**: Monitoring and alerting toolkit

**Purpose in this project**:
- Collects metrics from all services
- Stores time-series data
- Provides query language (PromQL)

**Key Concepts**:
- **Metrics**: Numerical measurements over time
- **Scraping**: Pulling metrics from services
- **Time Series**: Data points with timestamps
- **PromQL**: Query language for metrics

**Metrics Collected**:
- `producer_events_produced_total`: Total events produced
- `aggregator_events_consumed_total`: Total events consumed
- `api_requests_total`: Total API requests
- `*_latency_seconds`: Processing latency
- `*_errors_total`: Error counts

**PromQL Examples**:
```promql
# Rate of events produced per second
rate(producer_events_produced_total[5m])

# Average API latency
avg(api_latency_seconds)

# Error rate
rate(aggregator_errors_total[5m])
```

**How it works**:
1. Services expose `/metrics` endpoint
2. Prometheus scrapes endpoints every 15 seconds
3. Metrics stored in time-series database
4. Queried via PromQL or visualized in Grafana

---

### 4. Grafana

**What it is**: Analytics and visualization platform

**Purpose in this project**:
- Visualizes Prometheus metrics
- Creates dashboards for monitoring
- Alerts on thresholds

**Key Concepts**:
- **Dashboard**: Collection of visualizations
- **Panel**: Individual graph/chart
- **DataSource**: Where data comes from (Prometheus)
- **Query**: PromQL queries for data

**Default Setup**:
- Auto-provisioned Prometheus data source
- Ready for dashboard creation

**Creating Dashboards**:
1. Go to http://localhost:3000
2. Login (admin/admin)
3. Create → Dashboard
4. Add panel
5. Select Prometheus data source
6. Write PromQL query
7. Choose visualization type

**Example Queries**:
```promql
# Events per second
rate(producer_events_produced_total[1m])

# API request rate
rate(api_requests_total[1m])

# Average latency
avg(api_latency_seconds)
```

---

### 5. Go (Golang)

**What it is**: Programming language by Google

**Why Go for this project**:
- Excellent concurrency (goroutines)
- Fast compilation
- Great for systems programming
- Strong standard library
- Growing in ML infrastructure

**Key Go Concepts Used**:
- **Goroutines**: Lightweight threads
- **Channels**: Communication between goroutines
- **Structs**: Data structures
- **Interfaces**: Contract definitions
- **Error handling**: Explicit error returns

**Go Modules**:
- `go.mod`: Module definition
- `go.sum`: Dependency checksums
- Dependency management built-in

---

### 6. Docker

**What it is**: Containerization platform

**Purpose in this project**:
- Package each service
- Consistent environments
- Easy deployment
- Isolation between services

**Key Concepts**:
- **Image**: Template for containers
- **Container**: Running instance of image
- **Dockerfile**: Build instructions
- **Docker Compose**: Multi-container orchestration

**Multi-Stage Builds**:
```dockerfile
# Stage 1: Build
FROM golang:1.21-alpine AS builder
# ... compile code

# Stage 2: Runtime
FROM alpine:latest
# ... copy binary only
```

**Benefits**:
- Small final images
- Fast builds
- Security (minimal base images)

---

## Skills Gained

### Technical Skills

#### 1. **Go Programming**
- ✅ Writing production Go code
- ✅ Struct design and JSON marshaling
- ✅ Error handling patterns
- ✅ Concurrency with goroutines
- ✅ HTTP server implementation
- ✅ Testing in Go

#### 2. **Distributed Systems**
- ✅ Microservices architecture
- ✅ Service communication patterns
- ✅ Event-driven design
- ✅ Decoupling strategies
- ✅ Scalability patterns

#### 3. **Stream Processing**
- ✅ Kafka/Redpanda usage
- ✅ Producer/Consumer patterns
- ✅ Consumer groups
- ✅ Offset management
- ✅ Backpressure handling

#### 4. **Feature Engineering**
- ✅ Time-windowed aggregations
- ✅ Feature computation logic
- ✅ Engagement metrics
- ✅ Feature store patterns
- ✅ Real-time feature updates

#### 5. **Data Infrastructure**
- ✅ Redis as feature store
- ✅ Key-value data modeling
- ✅ TTL and expiration
- ✅ Low-latency data access

#### 6. **Observability**
- ✅ Prometheus metrics
- ✅ Instrumentation patterns
- ✅ Grafana dashboards
- ✅ Monitoring best practices
- ✅ Latency tracking

#### 7. **Containerization**
- ✅ Docker image creation
- ✅ Multi-stage builds
- ✅ Docker Compose orchestration
- ✅ Container networking
- ✅ Volume management

#### 8. **Kubernetes**
- ✅ K8s concepts (pods, services, deployments)
- ✅ YAML manifest creation
- ✅ Service discovery
- ✅ Scaling strategies
- ✅ Configuration management

#### 9. **API Design**
- ✅ REST API principles
- ✅ HTTP handlers
- ✅ JSON responses
- ✅ Health checks
- ✅ Error handling

#### 10. **DevOps Practices**
- ✅ Infrastructure as Code
- ✅ Container orchestration
- ✅ Monitoring and alerting
- ✅ Logging strategies
- ✅ Deployment automation

---

### Soft Skills

#### 1. **System Design**
- ✅ Architecture planning
- ✅ Component selection
- ✅ Trade-off analysis
- ✅ Scalability considerations

#### 2. **Problem Solving**
- ✅ Breaking down complex systems
- ✅ Debugging distributed systems
- ✅ Performance optimization
- ✅ Error handling strategies

#### 3. **Documentation**
- ✅ Code documentation
- ✅ Architecture documentation
- ✅ Setup guides
- ✅ API documentation

---

### Industry-Relevant Skills

This project demonstrates skills relevant to:

1. **ML Infrastructure Engineer**
   - Feature stores
   - Real-time processing
   - ML data pipelines

2. **Backend Engineer**
   - Microservices
   - API design
   - Distributed systems

3. **DevOps Engineer**
   - Containerization
   - Orchestration
   - Monitoring

4. **Data Engineer**
   - Stream processing
   - Data pipelines
   - ETL patterns

5. **Cloud Engineer**
   - Cloud-native design
   - Scalability
   - Infrastructure automation

---

## Next Steps & Enhancements

### Immediate Next Steps
1. ✅ Run the project locally
2. ✅ Explore Prometheus metrics
3. ✅ Create Grafana dashboards
4. ✅ Test API endpoints
5. ✅ Review logs and debugging

### Future Enhancements
1. **OpenTelemetry Tracing**
   - Distributed request tracing
   - Performance analysis

2. **Batch Feature Backfilling**
   - Historical data processing
   - Feature versioning

3. **Recommendation Model**
   - Lightweight ML model
   - Consume features from API

4. **Cloud Deployment**
   - AWS EKS / GKE deployment
   - Terraform infrastructure
   - CI/CD pipeline

5. **Advanced Features**
   - Feature versioning
   - A/B testing support
   - Feature monitoring
   - Anomaly detection

---

## Troubleshooting

### Common Issues

#### Services won't start
```bash
# Check Docker is running
docker ps

# Check port conflicts
lsof -i :8080
lsof -i :6379

# View logs
docker-compose logs
```

#### No features returned
```bash
# Check producer is generating events
docker-compose logs producer

# Check aggregator is processing
docker-compose logs aggregator

# Check Redis has data
docker-compose exec redis redis-cli
KEYS features:user:*
```

#### Connection errors
```bash
# Verify services are up
docker-compose ps

# Check network connectivity
docker-compose exec producer ping redpanda
docker-compose exec aggregator ping redis
```

---

## Resources

### Documentation
- [Go Documentation](https://golang.org/doc/)
- [Kafka Documentation](https://kafka.apache.org/documentation/)
- [Redis Documentation](https://redis.io/documentation)
- [Prometheus Documentation](https://prometheus.io/docs/)
- [Grafana Documentation](https://grafana.com/docs/)
- [Docker Documentation](https://docs.docker.com/)
- [Kubernetes Documentation](https://kubernetes.io/docs/)

### Learning Resources
- Go by Example: https://gobyexample.com/
- Kafka Streams: https://kafka.apache.org/documentation/streams/
- Redis University: https://university.redis.com/
- Prometheus Best Practices: https://prometheus.io/docs/practices/

---

## Conclusion

This project provides hands-on experience with:
- ✅ Production-grade ML infrastructure
- ✅ Distributed systems design
- ✅ Real-time data processing
- ✅ Feature engineering
- ✅ Observability and monitoring
- ✅ Containerization and orchestration

**Perfect for**:
- Portfolio projects
- Interview preparation
- Learning distributed systems
- Understanding ML infrastructure
- Building production-ready systems

**Questions?** Review the code, experiment with configurations, and explore the monitoring tools!

---

**Built by Elizabeth Atieno** 🚀



