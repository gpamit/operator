# Code Walkthrough - Line by Line Analysis

This document walks through the key code files and explains what each section does.

## File 1: `api/v1/greeting_types.go`

### Package Declaration and Imports
```go
package v1

import (
    metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)
```
- **Purpose**: Defines the API version (v1) of our custom resource
- **Import**: `metav1` provides standard Kubernetes metadata types

### Spec Structure
```go
type GreetingSpec struct {
    // Message is the greeting message to display
    Message string `json:"message"`

    // Name is the name of the person to greet
    Name string `json:"name"`

    // Language specifies the language for the greeting (optional)
    Language string `json:"language,omitempty"`
}
```
- **Purpose**: Defines the desired state that users specify
- **JSON Tags**: Required for JSON serialization/deserialization
- **`omitempty`**: Field is optional, omitted from JSON if empty
- **Comments**: Appear in generated OpenAPI schema

### Status Structure
```go
type GreetingStatus struct {
    // ConfigMapName is the name of the ConfigMap created for this greeting
    ConfigMapName string `json:"configMapName,omitempty"`

    // Ready indicates if the greeting ConfigMap has been created successfully
    Ready bool `json:"ready,omitempty"`

    // LastUpdated is the timestamp when the resource was last updated
    LastUpdated string `json:"lastUpdated,omitempty"`
}
```
- **Purpose**: Represents the observed/actual state of the resource
- **Read-only**: Users shouldn't modify status; only the controller updates it
- **Observability**: Provides feedback about what the operator has done

### Main Resource Type
```go
// +kubebuilder:object:root=true
// +kubebuilder:subresource:status

type Greeting struct {
    metav1.TypeMeta   `json:",inline"`
    metav1.ObjectMeta `json:"metadata,omitempty"`

    Spec   GreetingSpec   `json:"spec,omitempty"`
    Status GreetingStatus `json:"status,omitempty"`
}
```
- **Kubebuilder Annotations**:
  - `+kubebuilder:object:root=true`: This is a top-level Kubernetes resource
  - `+kubebuilder:subresource:status`: Enable status subresource (allows separate status updates)
- **TypeMeta**: Contains `apiVersion` and `kind`
- **ObjectMeta**: Standard Kubernetes metadata (name, namespace, labels, etc.)
- **JSON Inline**: `TypeMeta` fields are flattened into the parent JSON

### List Type
```go
// +kubebuilder:object:root=true

type GreetingList struct {
    metav1.TypeMeta `json:",inline"`
    metav1.ListMeta `json:"metadata,omitempty"`
    Items           []Greeting `json:"items"`
}
```
- **Purpose**: Represents a collection of Greeting resources
- **Required**: Kubernetes API conventions require a List type for each resource

### Scheme Registration
```go
func init() {
    SchemeBuilder.Register(&Greeting{}, &GreetingList{})
}
```
- **Purpose**: Registers our types with the Kubernetes scheme
- **Automatic**: Called when package is imported
- **Effect**: Allows controller-runtime to serialize/deserialize our types

## File 2: `internal/controller/greeting_controller.go`

### Package and Imports
```go
package controller

import (
    "context"
    "fmt"
    "time"

    corev1 "k8s.io/api/core/v1"
    "k8s.io/apimachinery/pkg/api/errors"
    metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
    "k8s.io/apimachinery/pkg/runtime"
    "k8s.io/apimachinery/pkg/types"
    ctrl "sigs.k8s.io/controller-runtime"
    "sigs.k8s.io/controller-runtime/pkg/client"
    "sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
    logf "sigs.k8s.io/controller-runtime/pkg/log"

    hellov1 "github.com/example/hello-operator/api/v1"
)
```
- **Key Imports**:
  - `corev1`: Standard Kubernetes API types (ConfigMap, Pod, etc.)
  - `errors`: Kubernetes API error handling
  - `ctrl`: Controller-runtime framework
  - `hellov1`: Our custom API types

### Reconciler Structure
```go
type GreetingReconciler struct {
    client.Client
    Scheme *runtime.Scheme
}
```
- **Embedded Client**: Provides methods like `Get()`, `Create()`, `Update()`
- **Scheme**: Knows how to convert between Go structs and Kubernetes API objects
- **No State**: Controllers should be stateless; all state is in Kubernetes

### RBAC Annotations
```go
// +kubebuilder:rbac:groups=hello.example.com,resources=greetings,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=hello.example.com,resources=greetings/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=hello.example.com,resources=greetings/finalizers,verbs=update
// +kubebuilder:rbac:groups="",resources=configmaps,verbs=get;list;watch;create;update;patch;delete
```
- **Code Generation**: These generate RBAC manifests in `config/rbac/`
- **Principle of Least Privilege**: Only grants necessary permissions
- **Status Subresource**: Separate permissions for status updates
- **Core Group**: `""` means core Kubernetes API group (for ConfigMaps)

### Reconcile Function - Step by Step

#### Step 1: Resource Fetching
```go
func (r *GreetingReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
    log := logf.FromContext(ctx)

    // Fetch the Greeting instance
    greeting := &hellov1.Greeting{}
    err := r.Get(ctx, req.NamespacedName, greeting)
    if err != nil {
        if errors.IsNotFound(err) {
            log.Info("Greeting resource not found. Ignoring since object must be deleted")
            return ctrl.Result{}, nil
        }
        log.Error(err, "Failed to get Greeting")
        return ctrl.Result{}, err
    }
```
- **Context**: Carries request metadata, timeouts, cancellation
- **NamespacedName**: Kubernetes resource identifier (namespace + name)
- **Error Handling**:
  - `IsNotFound`: Resource was deleted, nothing to do
  - Other errors: Something's wrong, requeue

#### Step 2: Desired State Definition
```go
    // Define a new ConfigMap object
    configMap, err := r.configMapForGreeting(greeting)
    if err != nil {
        log.Error(err, "Failed to define new ConfigMap resource for Greeting")
        return ctrl.Result{}, err
    }
```
- **Idempotent**: Same input always produces same output
- **Pure Function**: No side effects, just calculates desired state

#### Step 3: Owner Reference
```go
    // Set Greeting instance as the owner and controller
    if err := controllerutil.SetControllerReference(greeting, configMap, r.Scheme); err != nil {
        log.Error(err, "Failed to set controller reference for ConfigMap")
        return ctrl.Result{}, err
    }
```
- **Garbage Collection**: Child deleted when parent is deleted
- **Ownership**: Establishes parent-child relationship
- **Scheme**: Needed to determine if parent can own child

#### Step 4: Current State Check
```go
    // Check if this ConfigMap already exists
    found := &corev1.ConfigMap{}
    err = r.Get(ctx, types.NamespacedName{Name: configMap.Name, Namespace: configMap.Namespace}, found)
    if err != nil && errors.IsNotFound(err) {
        // ConfigMap doesn't exist, create it
    } else if err != nil {
        // Unexpected error
        return ctrl.Result{}, err
    }
    // ConfigMap exists, check if update needed
```
- **Three-Way Comparison**: Desired vs Current vs Last Applied
- **Error Types**: Distinguish between "not found" and "real error"

#### Step 5a: Resource Creation
```go
        log.Info("Creating a new ConfigMap", "ConfigMap.Namespace", configMap.Namespace, "ConfigMap.Name", configMap.Name)
        err = r.Create(ctx, configMap)
        if err != nil {
            log.Error(err, "Failed to create new ConfigMap")
            return ctrl.Result{}, err
        }
        return r.updateStatus(ctx, greeting, configMap.Name, true)
```
- **Structured Logging**: Key-value pairs for better observability
- **Early Return**: Don't continue if creation succeeds
- **Status Update**: Immediately reflect the new state

#### Step 5b: Resource Update
```go
    // ConfigMap already exists - update it if needed
    if !r.configMapMatches(found, configMap) {
        log.Info("Updating existing ConfigMap")
        found.Data = configMap.Data
        err = r.Update(ctx, found)
        if err != nil {
            log.Error(err, "Failed to update ConfigMap")
            return ctrl.Result{}, err
        }
    }
```
- **Efficiency**: Only update if content actually changed
- **Minimal Update**: Only change the Data field, preserve metadata

### Helper Functions

#### ConfigMap Builder
```go
func (r *GreetingReconciler) configMapForGreeting(greeting *hellov1.Greeting) (*corev1.ConfigMap, error) {
    message := r.buildGreetingMessage(greeting.Spec)

    configMap := &corev1.ConfigMap{
        ObjectMeta: metav1.ObjectMeta{
            Name:      greeting.Name + "-greeting",
            Namespace: greeting.Namespace,
        },
        Data: map[string]string{
            "greeting": message,
            "name":     greeting.Spec.Name,
            "language": greeting.Spec.Language,
        },
    }

    return configMap, nil
}
```
- **Naming Convention**: `{parent-name}-greeting`
- **Same Namespace**: Child inherits parent's namespace
- **Data Structure**: String-to-string map (ConfigMap requirement)

#### Message Builder
```go
func (r *GreetingReconciler) buildGreetingMessage(spec hellov1.GreetingSpec) string {
    var prefix string

    switch spec.Language {
    case "spanish":
        prefix = "¡Hola"
    case "french":
        prefix = "Bonjour"
    case "german":
        prefix = "Guten Tag"
    case "italian":
        prefix = "Ciao"
    case "japanese":
        prefix = "こんにちは"
    default:
        prefix = "Hello"
    }

    if spec.Name != "" {
        return fmt.Sprintf("%s %s! %s", prefix, spec.Name, spec.Message)
    }
    return fmt.Sprintf("%s! %s", prefix, spec.Message)
}
```
- **Business Logic**: Core functionality of our operator
- **Internationalization**: Multi-language support
- **Default Handling**: Falls back to English if language unknown

#### Comparison Function
```go
func (r *GreetingReconciler) configMapMatches(existing, desired *corev1.ConfigMap) bool {
    return existing.Data["greeting"] == desired.Data["greeting"] &&
        existing.Data["name"] == desired.Data["name"] &&
        existing.Data["language"] == desired.Data["language"]
}
```
- **Field-by-Field**: Compare only what we care about
- **Ignore Metadata**: Don't compare timestamps, resource versions, etc.
- **Boolean Logic**: Short-circuit evaluation for efficiency

#### Status Update
```go
func (r *GreetingReconciler) updateStatus(ctx context.Context, greeting *hellov1.Greeting, configMapName string, ready bool) (ctrl.Result, error) {
    greeting.Status.ConfigMapName = configMapName
    greeting.Status.Ready = ready
    greeting.Status.LastUpdated = time.Now().Format(time.RFC3339)

    if err := r.Status().Update(ctx, greeting); err != nil {
        return ctrl.Result{}, err
    }

    return ctrl.Result{}, nil
}
```
- **Status Subresource**: Uses `.Status().Update()` instead of `.Update()`
- **RFC3339**: Standard timestamp format for Kubernetes
- **Atomic**: Status update is separate from spec updates

### Controller Setup
```go
func (r *GreetingReconciler) SetupWithManager(mgr ctrl.Manager) error {
    return ctrl.NewControllerManagedBy(mgr).
        For(&hellov1.Greeting{}).
        Owns(&corev1.ConfigMap{}).
        Named("greeting").
        Complete(r)
}
```
- **Builder Pattern**: Fluent API for configuration
- **Primary Watch**: `For()` watches Greeting resources
- **Secondary Watch**: `Owns()` watches ConfigMaps owned by Greetings
- **Controller Name**: Used in logs and metrics

## File 3: `cmd/main.go`

### Initialization
```go
var (
    scheme   = runtime.NewScheme()
    setupLog = ctrl.Log.WithName("setup")
)

func init() {
    utilruntime.Must(clientgoscheme.AddToScheme(scheme))
    utilruntime.Must(hellov1.AddToScheme(scheme))
}
```
- **Global Scheme**: Registry of all known API types
- **Must()**: Panics if scheme registration fails (fail-fast)
- **Multiple Schemes**: Core Kubernetes types + our custom types

### Manager Creation
```go
mgr, err := ctrl.NewManager(ctrl.GetConfigOrDie(), ctrl.Options{
    Scheme:                 scheme,
    Metrics:                metricsServerOptions,
    WebhookServer:          webhookServer,
    HealthProbeBindAddress: probeAddr,
    LeaderElection:         enableLeaderElection,
    LeaderElectionID:       "3dd8bc2e.example.com",
})
```
- **GetConfigOrDie()**: Auto-discovers cluster connection (kubeconfig, in-cluster, etc.)
- **Leader Election**: Prevents multiple operator instances from conflicting
- **Health Probes**: Kubernetes liveness/readiness checks
- **Metrics**: Prometheus-compatible metrics server

### Controller Registration
```go
if err = (&controller.GreetingReconciler{
    Client: mgr.GetClient(),
    Scheme: mgr.GetScheme(),
}).SetupWithManager(mgr); err != nil {
    setupLog.Error(err, "unable to create controller", "controller", "Greeting")
    os.Exit(1)
}
```
- **Dependency Injection**: Manager provides client and scheme
- **Setup**: Registers watches and handlers
- **Fail Fast**: Exit if controller setup fails

### Startup
```go
if err := mgr.Start(ctrl.SetupSignalHandler()); err != nil {
    setupLog.Error(err, "problem running manager")
    os.Exit(1)
}
```
- **Signal Handler**: Graceful shutdown on SIGTERM/SIGINT
- **Blocking Call**: Runs until signal received
- **Event Loop**: Manager starts all controllers and serves metrics/webhooks

## Key Programming Patterns

### 1. Reconciliation Loop
```
Current State → Desired State → Actions → Updated Current State → Repeat
```

### 2. Error Handling Strategy
```
Temporary Error → Requeue with backoff
Permanent Error → Log and skip
Success → Don't requeue
```

### 3. Idempotency
```
Apply(State, Action) = Same Result (regardless of how many times called)
```

### 4. Declarative vs Imperative
```
Declarative: "I want a Spanish greeting for Alice"
Imperative: "Create ConfigMap with specific content"
```

This code walkthrough shows how each piece contributes to the overall operator functionality.
