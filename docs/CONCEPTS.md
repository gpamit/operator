# Kubernetes Operator Concepts

This document explains the key concepts demonstrated in the Hello World operator.

## What is a Kubernetes Operator?

A Kubernetes Operator is a method of packaging, deploying, and managing a Kubernetes application. It uses the Kubernetes API to automate tasks that would typically require human intervention.

## Core Components

### 1. Custom Resource Definition (CRD)

The CRD defines a new resource type in Kubernetes. In our case, we define the `Greeting` resource:

```yaml
apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: greetings.hello.example.com
spec:
  group: hello.example.com
  versions:
  - name: v1
    served: true
    storage: true
    schema:
      openAPIV3Schema:
        # ... schema definition
```

### 2. Custom Resource (CR)

A Custom Resource is an instance of your CRD. For example:

```yaml
apiVersion: hello.example.com/v1
kind: Greeting
metadata:
  name: my-greeting
spec:
  name: "World"
  message: "Hello from Kubernetes!"
  language: "english"
```

### 3. Controller

The controller contains the business logic that watches for changes to custom resources and ensures the desired state matches the actual state.

#### Reconciliation Loop

The controller follows this pattern:

1. **Watch**: Monitor for changes to Greeting resources
2. **Get**: Fetch the current state of the resource
3. **Compare**: Check if actual state matches desired state
4. **Act**: Create/update/delete resources as needed
5. **Update Status**: Report back the current state

#### Our Controller Logic

```go
func (r *GreetingReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
    // 1. Fetch the Greeting resource
    // 2. Create/update ConfigMap with greeting message
    // 3. Update Greeting status
    // 4. Return result
}
```

## Operator Patterns

### 1. Declarative API

Users declare what they want (the desired state) rather than how to achieve it:
- **Desired**: "I want a greeting for Alice in Spanish"
- **Operator**: Figures out how to create the ConfigMap with the correct message

### 2. Controller Pattern

The controller continuously reconciles the desired state with the actual state:
- If ConfigMap doesn't exist → Create it
- If ConfigMap exists but is wrong → Update it
- If Greeting is deleted → ConfigMap is automatically deleted (via owner references)

### 3. Status Updates

The operator updates the resource status to reflect the current state:

```yaml
status:
  configMapName: "my-greeting-greeting"
  ready: true
  lastUpdated: "2025-08-05T10:30:00Z"
```

## Benefits of Operators

1. **Automation**: Reduces manual operational tasks
2. **Consistency**: Ensures consistent deployment and management
3. **Self-healing**: Automatically corrects drift from desired state
4. **Domain Knowledge**: Encodes operational expertise in code
5. **Kubernetes Native**: Uses standard Kubernetes APIs and patterns

## Best Practices Demonstrated

1. **Owner References**: Ensures child resources are cleaned up when parent is deleted
2. **Status Updates**: Provides visibility into the operator's work
3. **Proper RBAC**: Grants only necessary permissions
4. **Error Handling**: Gracefully handles failures and retries
5. **Idempotent Operations**: Safe to run multiple times

## Next Steps

To extend this operator, you could:

1. Add validation webhooks to ensure valid input
2. Add defaulting webhooks to set default values
3. Support more complex resources (Deployments, Services, etc.)
4. Add metrics and monitoring
5. Implement backup and restore functionality
