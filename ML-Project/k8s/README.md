# Kubernetes Deployment Guide

This directory contains Kubernetes manifests for deploying the NovaTech ML Feature Platform.

## Files Overview

- `namespace.yaml`: Creates the `novatech-ml` namespace
- `configmap.yaml`: Application configuration (environment variables)
- `redis-deployment.yaml`: Redis feature store
- `redpanda-deployment.yaml`: Kafka-compatible message broker
- `producer-deployment.yaml`: Producer service
- `aggregator-deployment.yaml`: Aggregator service
- `api-deployment.yaml`: API service

## Prerequisites

1. **Kubernetes cluster** (one of):
   - Minikube (local)
   - Docker Desktop Kubernetes
   - Cloud Kubernetes (EKS, GKE, AKS)

2. **kubectl** installed and configured

3. **Docker images** built (see build instructions below)

## Quick Start

### 1. Build Docker Images

```bash
# Build images
docker build -f Dockerfile.producer -t novatech-producer:latest .
docker build -f Dockerfile.aggregator -t novatech-aggregator:latest .
docker build -f Dockerfile.api -t novatech-api:latest .

# For Minikube, use Minikube's Docker daemon
eval $(minikube docker-env)
docker build -f Dockerfile.producer -t novatech-producer:latest .
docker build -f Dockerfile.aggregator -t novatech-aggregator:latest .
docker build -f Dockerfile.api -t novatech-api:latest .
```

### 2. Deploy to Kubernetes

```bash
# Create namespace
kubectl apply -f k8s/namespace.yaml

# Deploy all services
kubectl apply -f k8s/

# Or deploy individually
kubectl apply -f k8s/configmap.yaml
kubectl apply -f k8s/redis-deployment.yaml
kubectl apply -f k8s/redpanda-deployment.yaml
kubectl apply -f k8s/producer-deployment.yaml
kubectl apply -f k8s/aggregator-deployment.yaml
kubectl apply -f k8s/api-deployment.yaml
```

### 3. Verify Deployment

```bash
# Check all resources
kubectl get all -n novatech-ml

# Check pods
kubectl get pods -n novatech-ml

# Check services
kubectl get services -n novatech-ml

# View logs
kubectl logs -f deployment/producer -n novatech-ml
kubectl logs -f deployment/aggregator -n novatech-ml
kubectl logs -f deployment/api -n novatech-ml
```

### 4. Access Services

#### For LoadBalancer (Cloud):
```bash
# Get external IP
kubectl get service api -n novatech-ml

# Access API
curl http://<EXTERNAL-IP>:8080/api/v1/health
```

#### For NodePort (Local/Minikube):
```bash
# Get node IP
minikube ip

# Access API
curl http://$(minikube ip):30080/api/v1/health
```

#### Port Forwarding (Any cluster):
```bash
# Forward API port
kubectl port-forward service/api 8080:8080 -n novatech-ml

# Access locally
curl http://localhost:8080/api/v1/health
```

## Scaling

```bash
# Scale producer
kubectl scale deployment producer --replicas=5 -n novatech-ml

# Scale aggregator
kubectl scale deployment aggregator --replicas=10 -n novatech-ml

# Scale API
kubectl scale deployment api --replicas=3 -n novatech-ml
```

## Updating Configuration

```bash
# Edit ConfigMap
kubectl edit configmap app-config -n novatech-ml

# Restart deployments to pick up changes
kubectl rollout restart deployment/producer -n novatech-ml
kubectl rollout restart deployment/aggregator -n novatech-ml
kubectl rollout restart deployment/api -n novatech-ml
```

## Monitoring

### View Metrics Endpoints

```bash
# Port forward metrics ports
kubectl port-forward deployment/producer 2112:2112 -n novatech-ml
kubectl port-forward deployment/aggregator 2113:2113 -n novatech-ml
kubectl port-forward deployment/api 2114:2114 -n novatech-ml

# Access metrics
curl http://localhost:2112/metrics
curl http://localhost:2113/metrics
curl http://localhost:2114/metrics
```

## Troubleshooting

### Pods not starting
```bash
# Describe pod for details
kubectl describe pod <pod-name> -n novatech-ml

# Check events
kubectl get events -n novatech-ml --sort-by='.lastTimestamp'
```

### Image pull errors
```bash
# Verify images exist
docker images | grep novatech

# For Minikube, ensure using Minikube's Docker
eval $(minikube docker-env)
docker images | grep novatech
```

### Connection issues
```bash
# Test service connectivity
kubectl run -it --rm debug --image=busybox --restart=Never -n novatech-ml -- sh

# Inside debug pod:
wget -O- http://redis:6379
wget -O- http://redpanda:9092
```

## Cleanup

```bash
# Delete all resources
kubectl delete -f k8s/

# Delete namespace (removes everything)
kubectl delete namespace novatech-ml
```

## Production Considerations

For production deployments, consider:

1. **Persistent Volumes**: Replace `emptyDir` with PersistentVolumeClaims for Redis and Redpanda
2. **Resource Limits**: Adjust based on workload
3. **High Availability**: Increase replicas and use StatefulSets for stateful services
4. **Secrets**: Use Kubernetes Secrets for sensitive data (passwords, API keys)
5. **Ingress**: Add Ingress controller for external access
6. **Monitoring**: Deploy Prometheus and Grafana in Kubernetes
7. **Logging**: Set up centralized logging (e.g., ELK stack)
8. **Network Policies**: Implement network policies for security
9. **Service Mesh**: Consider Istio or Linkerd for advanced traffic management
10. **Helm Charts**: Package as Helm chart for easier deployment

## Example: Production Redis with Persistent Volume

```yaml
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: redis-pvc
  namespace: novatech-ml
spec:
  accessModes:
    - ReadWriteOnce
  resources:
    requests:
      storage: 10Gi
```

Then update `redis-deployment.yaml` to use the PVC instead of `emptyDir`.



