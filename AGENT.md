# Agent Guide: Linkerd Outbound Drop Investigation

This document provides guidance for LLM agents working on the Linkerd Outbound Drop Investigation project.

## Project Context

This project is designed to reproduce and investigate outbound traffic failures in Linkerd-proxied Kubernetes workloads. The goal is to understand failure modes related to Linkerd control plane operations, specifically the destination service.

## Project Structure

### Key Directories

- **`deployment/`**: Contains Helm charts and values files for all Kubernetes deployments
  - Each service has its own subdirectory with `chart/` and `values/` subdirectories
  - Infrastructure components (linkerd, vector) are also in this directory
  - Linkerd has multiple values files for different upgrade scenarios (`values.yaml`, `values_*.yaml`)

- **`internal/`**: Contains source code for all application services
  - Each service has its own subdirectory with implementation code and Dockerfile
  - Services: client, server, and 6 downstream services (http/https/grpc variants)

- **Root files**:
  - `README.md`: Main project documentation (technical case study format)
  - `Makefile`: Build, push, install, and upgrade commands
  - `version.yaml`: Service version definitions

## Service Architecture

### Request Flow

1. **Traffic Generator** → HTTP request to Client service
2. **Client Service** → Generates trace ID → gRPC request to Server service
3. **Server Service** → Makes parallel requests to 6 downstream services:
   - http-server-p1-skip-port (HTTP, skip proxy)
   - http-server-p2-proxy-port (HTTP, proxied)
   - https-server-p3-skip-port (HTTPS, skip proxy)
   - https-server-p4-proxy-port (HTTPS, proxied)
   - grpc-server-p5-skip-port (gRPC, skip proxy)
   - grpc-server-p6-proxy-port (gRPC, proxied)

### Key Concepts

- **Skip Ports**: Ports configured to bypass Linkerd proxy (using `config.linkerd.io/skip-outbound-ports` annotation)
- **Proxy Ports**: Ports that go through Linkerd proxy (default behavior)
- **Trace ID**: Unique identifier propagated through all requests for log correlation

## Makefile Commands

The Makefile supports both individual and bulk operations:

### Build Commands
- `make build [component]`: Build Docker image(s)
  - Without component: builds all services
  - With component: builds specific service (e.g., `make build client`)

### Push Commands
- `make push [component]`: Push Docker image(s) to registry
  - Without component: pushes all services
  - With component: pushes specific service

### Install Commands
- `make install [component]`: Install Helm chart(s)
  - Without component: installs all services
  - With component: installs specific service
- `make install-linkerd [SCENARIO=<scenario>]`: Install Linkerd control plane
  - Without SCENARIO: uses `values.yaml` (functional configuration)
  - With SCENARIO: uses `values_<scenario>.yaml` (e.g., `SCENARIO=invalid_nodepool_destination`)
- `make install-vector`: Install Vector agent

### Upgrade Commands
- `make upgrade [component]`: Upgrade Helm chart(s)
  - Without component: upgrades all services
  - With component: upgrades specific service
- `make upgrade-linkerd-destination [SCENARIO=<scenario>]`: Upgrade Linkerd destination deployment
  - Without SCENARIO: uses `values.yaml` (functional configuration)
  - With SCENARIO: uses `values_<scenario>.yaml` to test specific failure scenarios

### Utility Commands
- `make status`: Show pod and Linkerd status
- `make logs`: Show logs from client and server pods
- `make start-traffic`: Start sending requests every 5 seconds

## Version Management

Service versions are defined in `version.yaml`. The Makefile reads versions from this file when building and pushing images. Update versions in `version.yaml` when releasing new versions.

## Development Guidelines

### When Adding New Services

1. Create directory structure:
   - `internal/[service-name]/` with Dockerfile and source code
   - `deployment/[service-name]/chart/` with Helm chart templates
   - `deployment/[service-name]/values/values.yaml` with default values

2. Update Makefile:
   - Add service name to `SERVICES` variable
   - Ensure build/push/install/upgrade targets work

3. Update version.yaml:
   - Add service version entry

### When Modifying Existing Services

1. Update source code in `internal/[service-name]/`
2. Update Helm charts if deployment configuration changes
3. Update version in `version.yaml` if releasing new version
4. Test with `make build [service]` and `make install [service]`

### Linkerd Configuration

- Linkerd proxy injection is controlled via `linkerd.io/inject: enabled` annotation
- Skip ports are configured via `config.linkerd.io/skip-outbound-ports` annotation
- Debug logging is enabled via Linkerd install flags (`proxy.logLevel=debug`)

### Linkerd Upgrade Scenarios

The project supports multiple Linkerd values files for testing different upgrade scenarios:

- **`deployment/linkerd/values.yaml`**: Default functional configuration used during installation
- **`deployment/linkerd/values_invalid_nodepool_destination.yaml`**: Scenario where destination service fails to start after upgrade
- **`deployment/linkerd/values_*.yaml`**: Additional scenario files can be added

When installing or upgrading Linkerd, specify the scenario using the `SCENARIO` variable:
- `make install-linkerd` - uses `values.yaml`
- `make install-linkerd SCENARIO=invalid_nodepool_destination` - uses `values_invalid_nodepool_destination.yaml`
- `make upgrade-linkerd-destination SCENARIO=invalid_nodepool_destination` - upgrades with specific scenario

The Makefile automatically resolves `SCENARIO` to the corresponding `values_<scenario>.yaml` file.

### Log Collection

- Vector agent collects logs from all pods
- Logs are stored locally (or in MinIO if configured)
- Trace IDs enable correlation across services
- Logs are compressed (gzip) and organized by service and timestamp

## Common Tasks

### Building and Deploying a Single Service

```bash
# Build
make build client

# Push
make push client

# Install
make install client
```

### Updating Service Code

1. Modify code in `internal/[service]/`
2. Update version in `version.yaml`
3. Build: `make build [service]`
4. Push: `make push [service]`
5. Upgrade: `make upgrade [service]`

### Testing Changes

1. Build and push updated service
2. Upgrade deployment: `make upgrade [service]`
3. Monitor logs: `kubectl logs -f deployment/[service]`
4. Check status: `make status`

### Debugging Issues

1. Check pod status: `kubectl get pods`
2. View logs: `kubectl logs [pod-name]`
3. Check Linkerd status: `linkerd check`
4. View Linkerd proxy logs: `kubectl logs [pod-name] -c linkerd-proxy`
5. Check Vector logs: `kubectl logs -n vector-system -l app=vector-agent`

## Important Notes

- **Registry Configuration**: Update `REGISTRY` variable in Makefile to match your container registry
- **Namespace**: Default namespace is `default`, configurable via `NAMESPACE` variable
- **Linkerd Version**: Set in `version.yaml` and Makefile `LINKERD_VERSION`
- **Resource Limits**: All services use minimal resources (50Mi memory, 50m CPU)
- **Port Numbers**: Each service uses specific ports (see values.yaml files)

## Testing the Reproduction Scenario

1. **Establish Baseline**: Deploy all services and verify they work
2. **Generate Traffic**: Run `make start-traffic` to send requests every 5s
3. **Monitor**: Watch logs and metrics for normal operation
4. **Trigger Upgrade**: 
   - Normal upgrade: `make upgrade-linkerd-destination`
   - Failure scenario: `make upgrade-linkerd-destination SCENARIO=invalid_nodepool_destination`
5. **Observe**: Monitor for traffic failures during/after upgrade
6. **Analyze**: Correlate logs using trace IDs to understand failure patterns

### Creating New Upgrade Scenarios

To add a new upgrade scenario:

1. Create `deployment/linkerd/values_<scenario-name>.yaml`
2. Configure the scenario-specific Linkerd values (e.g., invalid node selectors, resource constraints)
3. Test with: `make upgrade-linkerd-destination SCENARIO=<scenario-name>`
4. Document the scenario purpose in the values file comments

## File Naming Conventions

- Service names use kebab-case: `http-server-p1-skip-port`
- Chart directories: `chart/` (not `charts/`)
- Values files: `values/values.yaml` (not just `values.yaml` at root)
- Dockerfiles: `Dockerfile` in each service's `internal/` directory

## Questions to Consider

When working on this project, consider:

1. How does trace ID propagation work across services?
2. What happens to requests during Linkerd destination service upgrades?
3. How do skip ports differ from proxied ports in failure scenarios?
4. What observability data is needed to diagnose the issue?
5. How can we correlate application logs with Linkerd proxy logs?

## References

- See `README.md` for detailed project documentation
- Linkerd documentation: https://linkerd.io/
- Vector documentation: https://vector.dev/docs/
- Kubernetes documentation: https://kubernetes.io/docs/
