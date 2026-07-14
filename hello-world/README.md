# Hello World Server

A simple Go HTTP "Hello, World!" server that's dockerized and designed to run on a k3s cluster with MetalLB and Cilium network policies.

## Project Structure

```
.
├── main.go                    # Go HTTP server
├── go.mod                     # Go module definition
├── Dockerfile                 # Multi-stage Docker build
├── Makefile                   # Build automation
└── helm/
    └── hes/
        ├── Chart.yaml         # Helm chart metadata
        ├── values.yaml        # Configurable values
        └── templates/
            ├── deployment.yaml
            ├── service.yaml
            ├── ciliumnetworkpolicy.yaml
            └── NOTES.txt
```

## Prerequisites

- Go 1.21+ (for local development)
- Docker (for building container images)
- k3s cluster with MetalLB and Cilium
- Helm 3.x

## Local Development

### Run the Go server locally

```bash
go run main.go
```

The server will start on port 8080. Test it:

```bash
curl http://localhost:8080/
curl http://localhost:8080/health
```

## Build with Makefile

The project includes a Makefile for common operations:

```bash
# Show all available targets
make help

# Build Docker image
make docker-build

# Save Docker image to tar file
make docker-save

# Load Docker image from tar file
make docker-load

# Package Helm chart
make helm-package

# Load image into k3s (requires sudo)
make k3s-load

# Install Helm chart
make helm-install

# Build everything (docker-save + helm-package)
make all

# Clean generated files
make clean
```

## Docker Build & Run

### Build the Docker image

```bash
docker build -t hello-world-server:1.0.0 .
# or
make docker-build
```

### Run the container locally

```bash
docker run -p 8080:8080 hello-world-server:1.0.0
```

Test it:

```bash
curl http://localhost:8080/
curl http://localhost:8080/health
```

## Kubernetes Deployment

### Load the image into k3s

For k3s, you can load the image directly:

```bash
# Build and save the image
docker save hello-world-server:1.0.0 -o hello-world-server.tar

# Import into k3s (requires sudo)
sudo k3s ctr images import hello-world-server.tar
```

Or use a local registry:

```bash
# Tag for local registry
docker tag hello-world-server:1.0.0 localhost:5000/hello-world-server:1.0.0

# Push to local registry
docker push localhost:5000/hello-world-server:1.0.0
```

### Deploy with Helm

```bash
# Install the chart
helm install hes ./helm/hes

# Or with custom values
helm install hes ./helm/hes \
  --set replicaCount=1 \
  --set service.type=NodePort
```

### Verify deployment

```bash
# Check pods
kubectl get pods -l app=hello-world

# Check service
kubectl get svc hes-hello-world

# Check CiliumNetworkPolicy
kubectl get ciliumnetworkpolicy hes-hello-world
```

### Test the deployed service

```bash
# Get the service IP (MetalLB assigned)
SERVICE_IP=$(kubectl get svc hes-hello-world -o jsonpath='{.status.loadBalancer.ingress[0].ip}')

# Test the endpoints
curl http://${SERVICE_IP}/
curl http://${SERVICE_IP}/health

# Check the X-Served-By header
curl -I http://${SERVICE_IP}/
```

## Configuration

### Helm Values

| Parameter | Description | Default |
|-----------|-------------|---------|
| `replicaCount` | Number of replicas | `2` |
| `image.repository` | Image repository | `hello-world-server` |
| `image.tag` | Image tag | `1.0.0` |
| `image.pullPolicy` | Image pull policy | `IfNotPresent` |
| `service.type` | Service type | `LoadBalancer` |
| `service.port` | Service port | `80` |
| `service.targetPort` | Container port | `8080` |
| `service.annotations` | MetalLB annotations | `metallb.io/address-pool`, `metallb.io/loadBalancerIPs` |
| `resources.requests.cpu` | CPU request | `100m` |
| `resources.requests.memory` | Memory request | `128Mi` |
| `resources.limits.cpu` | CPU limit | `500m` |
| `resources.limits.memory` | Memory limit | `256Mi` |
| `networkPolicy.enabled` | Enable Cilium network policy | `true` |
| `networkPolicy.allowAllIngress` | Allow all ingress traffic | `true` |
| `networkPolicy.allowAllEgress` | Allow all egress traffic | `true` |

### MetalLB Configuration

The service is exposed via MetalLB with a fixed IP:

```yaml
service:
  type: LoadBalancer
  port: 80
  targetPort: 8080
  annotations:
    metallb.io/address-pool: metallb-pax-pool
    metallb.io/loadBalancerIPs: "172.23.7.128"
```

To customize the IP address:

```bash
helm install hes ./helm/hes \
  --set service.annotations."metallb\.io/loadBalancerIPs"="172.23.7.129"
```

### Override values example

```bash
helm install hes ./helm/hes \
  --set replicaCount=3 \
  --set service.type=NodePort \
  --set resources.requests.memory=256Mi
```

## Cleanup

```bash
# Uninstall the Helm release
helm uninstall hes

# Delete the Docker image
docker rmi hello-world-server:1.0.0
```

## Endpoints

| Endpoint | Description |
|----------|-------------|
| `/` | Returns "Hello, World!" with `X-Served-By` header showing pod/node info |
| `/health` | Health check endpoint, returns "OK" |

## Response Headers

The server includes an `X-Served-By` header in responses when running in Kubernetes:

```
X-Served-By: hes-hello-world-abc123 (node: k3s-node-1)
```

This is useful for identifying which pod is serving requests during testing.

## Features

- **MetalLB Integration**: Service exposed via LoadBalancer with fixed IP assignment
- **Cilium Network Policy**: Network security with allow-all ingress/egress (configurable)
- **Health Probes**: Readiness and liveness probes for Kubernetes orchestration
- **Resource Limits**: Configurable CPU and memory requests/limits
