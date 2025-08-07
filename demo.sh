#!/bin/bash

# Demo script for Hello World Kubernetes Operator
# This script demonstrates the basic functionality of the operator

set -e

echo "🎯 Hello World Kubernetes Operator Demo"
echo "========================================"

# Check if operator is running
echo "1. Checking if operator is running..."
if ! pgrep -f "cmd/main.go\|bin/manager" > /dev/null; then
    echo "⚠️  Operator not running. Please start it with 'make run' in another terminal."
    echo "   Then run this demo script again."
    exit 1
fi
echo "✅ Operator is running"

# Create English greeting
echo ""
echo "2. Creating English greeting..."
cat <<EOF | kubectl apply -f -
apiVersion: hello.example.com/v1
kind: Greeting
metadata:
  name: demo-english
spec:
  name: "Alice"
  message: "Welcome to Kubernetes Operators!"
  language: "english"
EOF

# Wait a moment for reconciliation
sleep 2

# Show the greeting resource
echo ""
echo "3. Checking the Greeting resource:"
kubectl get greeting demo-english -o yaml | grep -A 10 "spec:"
kubectl get greeting demo-english -o yaml | grep -A 10 "status:"

# Show the created ConfigMap
echo ""
echo "4. Checking the created ConfigMap:"
kubectl get configmap demo-english-greeting -o yaml | grep -A 5 "data:"

# Create Spanish greeting
echo ""
echo "5. Creating Spanish greeting..."
cat <<EOF | kubectl apply -f -
apiVersion: hello.example.com/v1
kind: Greeting
metadata:
  name: demo-spanish
spec:
  name: "María"
  message: "¡Bienvenida a los Operadores de Kubernetes!"
  language: "spanish"
EOF

sleep 2

echo ""
echo "6. Checking Spanish ConfigMap:"
kubectl get configmap demo-spanish-greeting -o yaml | grep -A 5 "data:"

# Create Japanese greeting
echo ""
echo "7. Creating Japanese greeting..."
cat <<EOF | kubectl apply -f -
apiVersion: hello.example.com/v1
kind: Greeting
metadata:
  name: demo-japanese
spec:
  name: "田中さん"
  message: "Kubernetesオペレーターへようこそ！"
  language: "japanese"
EOF

sleep 2

echo ""
echo "8. Checking Japanese ConfigMap:"
kubectl get configmap demo-japanese-greeting -o yaml | grep -A 5 "data:"

# Show all greetings
echo ""
echo "9. All Greeting resources:"
kubectl get greetings

echo ""
echo "10. All related ConfigMaps:"
kubectl get configmaps | grep greeting

# Update a greeting
echo ""
echo "11. Updating English greeting message..."
kubectl patch greeting demo-english --type='merge' -p='{"spec":{"message":"Updated message - Operators are awesome!"}}'

sleep 2

echo ""
echo "12. Checking updated ConfigMap:"
kubectl get configmap demo-english-greeting -o yaml | grep -A 5 "data:"

# Cleanup
echo ""
echo "13. Cleaning up demo resources..."
kubectl delete greeting demo-english demo-spanish demo-japanese

echo ""
echo "✅ Demo completed successfully!"
echo ""
echo "🎉 Key takeaways:"
echo "   • Operators watch for custom resource changes"
echo "   • Controllers automatically create/update managed resources"
echo "   • Multiple languages are supported through the language field"
echo "   • Status is updated to reflect the current state"
echo "   • Resources are automatically cleaned up when deleted"
