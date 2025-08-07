# Development Guide

This guide explains how to develop, test, and run the Hello World operator.

## Prerequisites

- Go 1.24.0+
- Docker (for building images)
- kubectl
- Access to a Kubernetes cluster (for testing)
- operator-sdk CLI

## Project Structure

```
operator/
├── api/v1/              # API definitions (CRDs, types)
│   ├── greeting_types.go
│   └── groupversion_info.go
├── cmd/                 # Main application entry point
│   └── main.go
├── config/              # Kubernetes manifests
│   ├── crd/            # Custom Resource Definitions
│   ├── manager/        # Operator deployment
│   ├── rbac/           # Role-based access control
│   └── samples/        # Example custom resources
├── internal/controller/ # Controller logic
│   └── greeting_controller.go
└── test/               # Test utilities
```

## Development Workflow

### 1. Make Changes to API Types

Edit `api/v1/greeting_types.go` to add new fields or modify existing ones.

After making changes, regenerate the code:

```bash
make generate
make manifests
```

### 2. Update Controller Logic

Edit `internal/controller/greeting_controller.go` to implement your business logic.

The controller follows this pattern:
1. Fetch the custom resource
2. Reconcile desired state (create/update child resources)
3. Update status
4. Return result

### 3. Test Your Changes

Run unit tests:
```bash
make test
```

Build the operator:
```bash
make build
```

### 4. Run Locally for Testing

Install CRDs in your cluster:
```bash
make install
```

Run the operator locally (connects to your current kubectl context):
```bash
make run
```

In another terminal, apply a sample:
```bash
kubectl apply -f config/samples/hello_v1_greeting.yaml
```

Check the results:
```bash
# See the custom resource
kubectl get greetings

# See the created ConfigMap
kubectl get configmaps

# Check the greeting message
kubectl get configmap greeting-sample-greeting -o yaml
```

## Testing

### Unit Tests

Located in `internal/controller/greeting_controller_test.go`.

The test suite uses:
- **Ginkgo**: BDD testing framework
- **Gomega**: Assertion library
- **envtest**: Provides a real Kubernetes API server for testing

Run tests:
```bash
make test
```

### Integration Testing

1. Deploy to a real cluster:
```bash
# Build and push image
make docker-build docker-push IMG=<your-registry>/hello-operator:latest

# Deploy operator
make deploy IMG=<your-registry>/hello-operator:latest

# Apply samples
kubectl apply -k config/samples/

# Verify
kubectl get greetings
kubectl get configmaps
```

2. Clean up:
```bash
kubectl delete -k config/samples/
make undeploy
```

## Debugging

### Local Debugging

1. Set breakpoints in your IDE
2. Run with debugger attached:
```bash
make run
```

### Cluster Debugging

1. Check operator logs:
```bash
kubectl logs -n hello-operator-system deployment/hello-operator-controller-manager
```

2. Check resource status:
```bash
kubectl describe greeting greeting-sample
```

3. Check events:
```bash
kubectl get events --sort-by=.metadata.creationTimestamp
```

## Common Development Tasks

### Adding New Fields

1. Update `GreetingSpec` or `GreetingStatus` in `greeting_types.go`
2. Run `make generate manifests`
3. Update controller logic to handle new fields
4. Update tests
5. Test locally with `make run`

### Adding RBAC Permissions

Add kubebuilder annotations to your controller:

```go
// +kubebuilder:rbac:groups="",resources=secrets,verbs=get;list;watch;create;update;patch;delete
```

Then run `make manifests` to update RBAC manifests.

### Adding Validation

Add validation tags to your types:

```go
type GreetingSpec struct {
    // +kubebuilder:validation:Required
    // +kubebuilder:validation:MinLength=1
    Message string `json:"message"`
}
```

## Performance Considerations

1. **Efficient Reconciliation**: Only update resources when necessary
2. **Rate Limiting**: Use appropriate controller rate limiting
3. **Resource Cleanup**: Use owner references for automatic cleanup
4. **Status Updates**: Batch status updates when possible

## Security Best Practices

1. **Minimal RBAC**: Grant only necessary permissions
2. **Input Validation**: Validate all user inputs
3. **Secure Communication**: Use TLS for webhook communications
4. **Container Security**: Use minimal base images and non-root users
