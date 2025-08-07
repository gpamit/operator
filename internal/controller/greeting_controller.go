/*
Copyright 2025.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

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

// GreetingReconciler reconciles a Greeting object
type GreetingReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=hello.example.com,resources=greetings,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=hello.example.com,resources=greetings/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=hello.example.com,resources=greetings/finalizers,verbs=update
// +kubebuilder:rbac:groups="",resources=configmaps,verbs=get;list;watch;create;update;patch;delete

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the cluster closer to the desired state.
// This function will:
// 1. Fetch the Greeting custom resource
// 2. Create or update a ConfigMap with the greeting message
// 3. Update the Greeting status
func (r *GreetingReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := logf.FromContext(ctx)

	// Fetch the Greeting instance
	greeting := &hellov1.Greeting{}
	err := r.Get(ctx, req.NamespacedName, greeting)
	if err != nil {
		if errors.IsNotFound(err) {
			// Request object not found, could have been deleted after reconcile request.
			log.Info("Greeting resource not found. Ignoring since object must be deleted")
			return ctrl.Result{}, nil
		}
		// Error reading the object - requeue the request.
		log.Error(err, "Failed to get Greeting")
		return ctrl.Result{}, err
	}

	// Define a new ConfigMap object
	configMap, err := r.configMapForGreeting(greeting)
	if err != nil {
		log.Error(err, "Failed to define new ConfigMap resource for Greeting")
		return ctrl.Result{}, err
	}

	// Set Greeting instance as the owner and controller
	if err := controllerutil.SetControllerReference(greeting, configMap, r.Scheme); err != nil {
		log.Error(err, "Failed to set controller reference for ConfigMap")
		return ctrl.Result{}, err
	}

	// Check if this ConfigMap already exists
	found := &corev1.ConfigMap{}
	err = r.Get(ctx, types.NamespacedName{Name: configMap.Name, Namespace: configMap.Namespace}, found)
	if err != nil && errors.IsNotFound(err) {
		log.Info("Creating a new ConfigMap", "ConfigMap.Namespace", configMap.Namespace, "ConfigMap.Name", configMap.Name)
		err = r.Create(ctx, configMap)
		if err != nil {
			log.Error(err, "Failed to create new ConfigMap", "ConfigMap.Namespace", configMap.Namespace, "ConfigMap.Name", configMap.Name)
			return ctrl.Result{}, err
		}
		// ConfigMap created successfully - update status and return
		return r.updateStatus(ctx, greeting, configMap.Name, true)
	} else if err != nil {
		log.Error(err, "Failed to get ConfigMap")
		return ctrl.Result{}, err
	}

	// ConfigMap already exists - update it if needed
	if !r.configMapMatches(found, configMap) {
		log.Info("Updating existing ConfigMap", "ConfigMap.Namespace", found.Namespace, "ConfigMap.Name", found.Name)
		found.Data = configMap.Data
		err = r.Update(ctx, found)
		if err != nil {
			log.Error(err, "Failed to update ConfigMap", "ConfigMap.Namespace", found.Namespace, "ConfigMap.Name", found.Name)
			return ctrl.Result{}, err
		}
	}

	// Update status
	return r.updateStatus(ctx, greeting, configMap.Name, true)
}

// configMapForGreeting returns a ConfigMap object for the given Greeting
func (r *GreetingReconciler) configMapForGreeting(greeting *hellov1.Greeting) (*corev1.ConfigMap, error) {
	// Create the greeting message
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

// buildGreetingMessage constructs the greeting message based on language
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

// configMapMatches checks if the existing ConfigMap matches the desired state
func (r *GreetingReconciler) configMapMatches(existing, desired *corev1.ConfigMap) bool {
	return existing.Data["greeting"] == desired.Data["greeting"] &&
		existing.Data["name"] == desired.Data["name"] &&
		existing.Data["language"] == desired.Data["language"]
}

// updateStatus updates the Greeting status
func (r *GreetingReconciler) updateStatus(ctx context.Context, greeting *hellov1.Greeting, configMapName string, ready bool) (ctrl.Result, error) {
	greeting.Status.ConfigMapName = configMapName
	greeting.Status.Ready = ready
	greeting.Status.LastUpdated = time.Now().Format(time.RFC3339)

	if err := r.Status().Update(ctx, greeting); err != nil {
		return ctrl.Result{}, err
	}

	return ctrl.Result{}, nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *GreetingReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&hellov1.Greeting{}).
		Owns(&corev1.ConfigMap{}).
		Named("greeting").
		Complete(r)
}
