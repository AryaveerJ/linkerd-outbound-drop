# Reproducing Linkerd Outbound Traffic Failures: A Case Study

## Introduction

Service mesh technologies like Linkerd provide powerful capabilities for observability, security, and traffic management in Kubernetes environments. However, understanding failure modes and edge cases is crucial for production reliability. This project documents a systematic approach to reproducing and investigating outbound traffic failures in Linkerd-proxied workloads.

## The Problem

In a production Kubernetes environment, we observed a critical incident where workloads with Linkerd-proxy sidecars experienced complete outbound traffic failures. All HTTP and HTTPS requests from affected pods began timing out, persisting for approximately 40 minutes before automatically recovering. The application pods themselves remained healthy, indicating the issue resided in the infrastructure layer—specifically the service mesh or Kubernetes networking.

### Incident Characteristics

- **Symptom**: Complete outbound HTTP/HTTPS request timeouts from Linkerd-proxied pods
- **Duration**: ~40 minutes of sustained failures
- **Recovery**: Automatic recovery without manual intervention
- **Workaround**: Temporarily bypassing Linkerd proxy for specific ports resolved the issue
- **Notable Detail**: One affected request was an HTTPS call to CloudFront CDN (serving S3 content), transferring 200KB with an expected completion time under 5 seconds

### Hypothesis

The incident pattern suggested potential issues with:

1. **Linkerd Destination Service**: The control plane component responsible for service discovery and routing decisions
2. **Linkerd Control Plane Degradation**: Temporary loss of connectivity or configuration updates
3. **Proxy State Management**: Linkerd proxy potentially losing routing information or connection state
4. **Control Plane Upgrade Impact**: Correlation with Linkerd control plane component updates

## Investigation Approach

To systematically investigate this issue, we designed a controlled test environment that:

1. **Reproduces the traffic pattern**: Simulates realistic request flows through multiple services
2. **Tests different proxy configurations**: Compares behavior with and without Linkerd proxy involvement
3. **Monitors control plane changes**: Observes system behavior during Linkerd component upgrades
4. **Collects comprehensive observability data**: Captures logs, metrics, and traces for analysis

## Architecture

### Test Environment Design

The test environment consists of a multi-service application that exercises various traffic patterns:

```
┌─────────────────────────────────────────────────────────────┐
│                    Traffic Generator                         │
│              (HTTP requests every 5 seconds)                 │
└──────────────────────┬──────────────────────────────────────┘
                       │
                       ▼
┌─────────────────────────────────────────────────────────────┐
│                      Client Service                          │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  HTTP Server                                          │   │
│  │  - Receives HTTP trigger requests                    │   │
│  │  - Generates distributed trace ID                    │   │
│  │  - Initiates gRPC request to Server service          │   │
│  └──────────────────────────────────────────────────────┘   │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  linkerd-proxy (sidecar)                             │   │
│  └──────────────────────────────────────────────────────┘   │
└──────────────────────┬──────────────────────────────────────┘
                       │ gRPC (proxied)
                       ▼
┌─────────────────────────────────────────────────────────────┐
│                      Server Service                          │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  gRPC Server                                          │   │
│  │  - Receives gRPC request with trace ID               │   │
│  │  - Makes parallel requests to 6 downstream services  │   │
│  └──────────────────────────────────────────────────────┘   │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  linkerd-proxy (sidecar)                             │   │
│  └──────────────────────────────────────────────────────┘   │
└───┬──────────────────────────────────────────────────────┬──┘
    │                                                        │
    │                                                        │
    ▼              ▼              ▼              ▼          ▼
┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐
│ HTTP P1  │  │ HTTP P2  │  │ HTTPS P3 │  │ HTTPS P4 │  │ gRPC P5  │  │ gRPC P6  │
│ (skip)   │  │ (proxy)  │  │ (skip)   │  │ (proxy)  │  │ (skip)   │  │ (proxy)  │
└──────────┘  └──────────┘  └──────────┘  └──────────┘  └──────────┘  └──────────┘
```

### Service Matrix

The downstream services are designed to test different scenarios:

| Service | Protocol | Linkerd Proxy | Purpose |
|---------|----------|---------------|---------|
| http-server-p1-skip-port | HTTP | Disabled (skip port) | Baseline HTTP without proxy |
| http-server-p2-proxy-port | HTTP | Enabled | HTTP through Linkerd proxy |
| https-server-p3-skip-port | HTTPS | Disabled (skip port) | Baseline HTTPS without proxy |
| https-server-p4-proxy-port | HTTPS | Enabled | HTTPS through Linkerd proxy |
| grpc-server-p5-skip-port | gRPC | Disabled (skip port) | Baseline gRPC without proxy |
| grpc-server-p6-proxy-port | gRPC | Enabled | gRPC through Linkerd proxy |

This design allows us to:
- Compare behavior between proxied and non-proxied traffic
- Test multiple protocols (HTTP, HTTPS, gRPC)
- Isolate whether failures are proxy-specific or infrastructure-wide
- Correlate failures with specific service types

### Infrastructure Components

- **Kubernetes Cluster**: Minikube for local development and testing
- **Service Mesh**: Linkerd stable-2.14.2 with debug logging enabled
- **Observability**: Vector agent for log collection and aggregation
- **Storage**: Local directory for logs
## Reproduction Strategy

### Phase 1: Baseline Establishment

1. **Deploy Infrastructure**
   - Install Linkerd control plane with debug logging
   - Deploy Vector agent for log collection
   - Configure log storage (local directory or MinIO)

2. **Deploy Application Services**
   - Deploy client service (HTTP server)
   - Deploy server service (gRPC server)
   - Deploy all 6 downstream services
   - Verify Linkerd proxy injection on all pods

3. **Validate Baseline**
   - Verify all services are healthy
   - Confirm all request paths are working
   - Establish baseline metrics and success rates
   - Validate trace ID propagation across services

### Phase 2: Traffic Generation

- **Pattern**: Send HTTP requests to client service every 5 seconds
- **Flow**: Client → Server (gRPC) → 6 downstream services (parallel)
- **Observability**: Each request includes a trace ID for end-to-end correlation
- **Monitoring**: Track success rates, latencies, and error patterns

### Phase 3: Control Plane Upgrade Test

Once baseline stability is confirmed:

1. **Trigger Upgrade**: Upgrade the `linkerd-destination` deployment
   - Use default functional configuration: `make upgrade-linkerd-destination`
   - Or test specific failure scenarios: `make upgrade-linkerd-destination SCENARIO=invalid_nodepool_destination`
2. **Monitor Traffic**: Observe request success/failure patterns during upgrade
3. **Capture Data**: Collect logs, metrics, and error patterns
4. **Analyze Correlation**: Determine if upgrade correlates with traffic failures

#### Available Upgrade Scenarios

- **Default (functional)**: Uses `values.yaml` - normal upgrade path
- **Invalid Node Pool Destination**: Uses `values_invalid_nodepool_destination.yaml` - simulates destination service failure
- **Custom Scenarios**: Add additional `values_<scenario>.yaml` files to test other failure modes

### Phase 4: Analysis and Correlation

- Correlate application logs with Linkerd proxy debug logs using trace IDs
- Identify failure patterns and timing relative to control plane events
- Compare behavior with production incident characteristics
- Document findings and potential root causes

## Project Structure

```
linkerd-outbound-drop/
├── README.md                          # This document
├── AGENT.md                           # Guide for LLM agents working on this project
├── Makefile                           # Build, push, install, upgrade commands
├── version.yaml                       # Service version definitions
│
├── deployment/
│   ├── linkerd/
│   │   ├── charts/                    # Linkerd Helm charts
│   │   ├── values.yaml                # Linkerd values with debug logging (functional)
│   │   ├── values_invalid_nodepool_destination.yaml  # Scenario: destination won't come up after upgrade
│   │   └── values_*.yaml              # Other upgrade scenario configurations
│   │
│   ├── vector/
│   │   ├── chart/                     # Vector Helm chart
│   │   └── values.yaml                # Vector configuration
│   │
│   ├── client/
│   │   ├── chart/                     # Client Helm chart
│   │   └── values.yaml                # Client deployment values
│   │
│   ├── server/
│   │   ├── chart/                     # Server Helm chart
│   │   └── values.yaml                # Server deployment values
│   │
│   └── [6 downstream services]/
│       ├── chart/
│       └── values.yaml
│
└── internal/
    ├── client/                        # Client service implementation
    ├── server/                        # Server service implementation
    └── [6 downstream services]/      # Downstream service implementations
```

## Resource Requirements

All services are configured with minimal resources to enable cost-effective testing:

- **Memory**: 50Mi per pod
- **CPU**: 50m per pod

## Prerequisites

- Minikube installed
- kubectl configured to connect to Minikube
- Docker installed and configured
- Helm 3.x installed
- Linkerd CLI installed
- Vector CLI (optional, for local testing)

## Complete Deployment Guide

This section provides a step-by-step guide to start Minikube, deploy all services, and trigger traffic generation.

### Step 1: Start Minikube

Start Minikube with the required mount configuration:

```bash
minikube start --mount --mount-string="$HOME/tools/local/minikube/data:/var/data"
```

This command:
- Starts Minikube with mount support enabled
- Mounts your local directory `$HOME/tools/local/minikube/data` to `/var/data` inside the Minikube VM
- Allows persistent storage for logs and data collection

**Verify Minikube is running:**
```bash
minikube status
kubectl get nodes
```

### Step 2: Build and Push Services

Build all services:

```bash
# Build all services
make build

# Or build specific services
make build component=client
make build component=server
```

Push images to your container registry or load into Minikube:

```bash
# Load images into Minikube (recommended for local development)
make push LOAD_MINIKUBE=true

# Or push to a container registry
make push IMAGE_REGISTRY=your-registry

# Or push specific service
make push component=client LOAD_MINIKUBE=true
```

### Step 3: Deploy Infrastructure

Install Linkerd control plane:

```bash
# Install Linkerd control plane (uses values.yaml by default)
make install-linkerd

# Or install with specific scenario values file
make install-linkerd SCENARIO=invalid_nodepool_destination
```

**Optional:** Install Vector for log collection:

```bash
make install component=vector
```

**Verify infrastructure is ready:**
```bash
kubectl get pods -n linkerd
linkerd check

# If Vector is installed
kubectl get pods -n vector-system
```

### Step 4: Deploy Application Services

Deploy all application services:

```bash
# Install all services individually
make install component=client
make install component=server
make install component=http-server-p1-skip-port
make install component=http-server-p2-proxy-port
make install component=https-server-p3-skip-port
make install component=https-server-p4-proxy-port
make install component=grpc-server-p5-skip-port
make install component=grpc-server-p6-proxy-port
```

**Verify services are running:**
```bash
kubectl get pods
kubectl get svc
```

Wait for all pods to be in `Running` state and verify Linkerd proxy injection:
```bash
kubectl get pods -o wide
linkerd check
```

### Step 5: Test Control Plane Upgrade (Optional)

After establishing a stable baseline, test control plane upgrades:

```bash
# Upgrade Linkerd destination service (uses values.yaml by default)
make upgrade-linkerd-destination

# Or upgrade with specific failure scenario
make upgrade-linkerd-destination SCENARIO=invalid_nodepool_destination
```

Monitor traffic patterns during the upgrade to observe any failures or disruptions.

### Stopping the Environment

To stop Minikube:

```bash
minikube stop
```

This gracefully stops the Minikube cluster while preserving its state. You can restart it later with the same `minikube start` command.

To uninstall components:

```bash
# Uninstall Vector (if installed)
make clean component=vector

# Uninstall services
make clean component=client
make clean component=server
# ... etc for other services
```

To completely remove the cluster:

```bash
minikube delete
```

## Quick Start

### 1. Build Services

Build all services or individual components:

```bash
# Build all services
make build

# Build specific service
make build component=client
make build component=server
```

### 2. Push Images

Push images to your container registry or load into Minikube:

```bash
# Load all services into Minikube (recommended for local development)
make push LOAD_MINIKUBE=true

# Push all services to container registry
make push IMAGE_REGISTRY=your-registry

# Push specific service
make push component=client LOAD_MINIKUBE=true
```

### 3. Install Infrastructure

```bash
# Install Linkerd control plane (uses values.yaml by default)
make install-linkerd

# Install Linkerd with specific scenario values file
make install-linkerd SCENARIO=invalid_nodepool_destination

# Optional: Install Vector for log collection
make install component=vector
```

### 4. Deploy Application Services

```bash
# Install specific services
make install component=client
make install component=server
make install component=http-server-p1-skip-port
make install component=http-server-p2-proxy-port
make install component=https-server-p3-skip-port
make install component=https-server-p4-proxy-port
make install component=grpc-server-p5-skip-port
make install component=grpc-server-p6-proxy-port
```

### 5. Test Control Plane Upgrade

After establishing a stable baseline:

```bash
# Upgrade Linkerd destination service (uses values.yaml by default)
make upgrade-linkerd-destination

# Upgrade Linkerd destination with specific scenario
# This simulates conditions where destination service fails to come up
make upgrade-linkerd-destination SCENARIO=invalid_nodepool_destination

# Other scenarios can be tested similarly
make upgrade-linkerd-destination SCENARIO=<scenario-name>
```

#### Linkerd Upgrade Scenarios

The project includes multiple Linkerd values files to test different upgrade scenarios:

- **`values.yaml`**: Functional configuration used during initial installation. This is the default and represents a healthy Linkerd setup.

- **`values_invalid_nodepool_destination.yaml`**: Simulates a scenario where the Linkerd destination service fails to start after upgrade (e.g., due to invalid node pool configuration or resource constraints). This helps test how traffic behaves when the control plane component is unavailable.

- **Additional scenarios**: Other scenario files can be added to test various failure modes and edge cases.

To use a specific scenario during upgrade, specify the `SCENARIO` variable. The Makefile will automatically use `values_<scenario>.yaml` from the `deployment/linkerd/` directory.

## Monitoring and Observability

### Log Collection

- **Vector Agent**: Collects logs from all pods
- **Storage**: Local directory (optionally MinIO)
- **Format**: Compressed logs organized by service and timestamp
- **Trace Correlation**: Logs include trace IDs for end-to-end request tracking

### Metrics

- **Linkerd Metrics**: Available via `linkerd viz` dashboard
- **Kubernetes Events**: Monitor via `kubectl get events -w`
- **Application Metrics**: Service-specific metrics via application logs

### Debug Logging

Linkerd proxy debug logs are enabled to capture detailed routing and connection information. These logs are collected alongside application logs for correlation.

## Expected Outcomes

This investigation aims to:

1. **Reproduce the Issue**: Successfully trigger outbound traffic failures under controlled conditions
2. **Identify Root Cause**: Determine the specific conditions that lead to failures
3. **Understand Recovery**: Document how and why automatic recovery occurs
4. **Validate Hypotheses**: Test whether control plane upgrades correlate with failures
5. **Inform Solutions**: Provide data to guide fixes and monitoring improvements

## Key Learnings

Through this investigation, we expect to gain insights into:

- Linkerd proxy behavior during control plane transitions
- Failure modes and recovery mechanisms in service mesh environments
- The importance of observability in debugging infrastructure issues
- Best practices for testing service mesh reliability

## Contributing

This project serves as both an investigation tool and a learning resource. Contributions that improve reproducibility, observability, or documentation are welcome.

## References

- [Linkerd Documentation](https://linkerd.io/)
- [Linkerd Destination Service](https://linkerd.io/2.14/reference/architecture/#destination)
- [Vector Documentation](https://vector.dev/docs/)
