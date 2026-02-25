/*
Copyright 2026.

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

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/intstr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	logf "sigs.k8s.io/controller-runtime/pkg/log"

	appsv1alpha1 "operator/api/v1alpha1"
)

// DemoAppReconciler reconciles a DemoApp object
type DemoAppReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=apps.demo.local,resources=demoapps,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=apps.demo.local,resources=demoapps/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=apps.demo.local,resources=demoapps/finalizers,verbs=update
// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=services,verbs=get;list;watch;create;update;patch;delete

// Reconcile ensures the cluster state matches the desired DemoApp spec.
// It creates/updates a Deployment and a Service for each DemoApp resource.
func (r *DemoAppReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := logf.FromContext(ctx)

	// 1. Fetch the DemoApp custom resource
	demoApp := &appsv1alpha1.DemoApp{}
	if err := r.Get(ctx, req.NamespacedName, demoApp); err != nil {
		if errors.IsNotFound(err) {
			log.Info("DemoApp resource not found — probably deleted")
			return ctrl.Result{}, nil
		}
		return ctrl.Result{}, err
	}

	// 2. Set defaults
	image := demoApp.Spec.Image
	if image == "" {
		image = "vtrhh/hello-world-app"
	}
	replicas := int32(1)
	if demoApp.Spec.Replicas != nil {
		replicas = *demoApp.Spec.Replicas
	}
	port := demoApp.Spec.Port
	if port == 0 {
		port = 80
	}

	// 3. Create or update the Deployment
	deployment := &appsv1.Deployment{}
	deploymentName := types.NamespacedName{Name: demoApp.Name, Namespace: demoApp.Namespace}

	err := r.Get(ctx, deploymentName, deployment)
	if err != nil && errors.IsNotFound(err) {
		// Build a new Deployment
		deployment = r.buildDeployment(demoApp, image, replicas, port)
		if err := controllerutil.SetControllerReference(demoApp, deployment, r.Scheme); err != nil {
			return ctrl.Result{}, err
		}
		log.Info("Creating Deployment", "name", deployment.Name)
		if err := r.Create(ctx, deployment); err != nil {
			return ctrl.Result{}, err
		}
	} else if err != nil {
		return ctrl.Result{}, err
	} else {
		// Update existing Deployment if needed
		updated := false
		if deployment.Spec.Replicas == nil || *deployment.Spec.Replicas != replicas {
			deployment.Spec.Replicas = &replicas
			updated = true
		}
		containers := deployment.Spec.Template.Spec.Containers
		if len(containers) > 0 && containers[0].Image != image {
			deployment.Spec.Template.Spec.Containers[0].Image = image
			updated = true
		}
		if updated {
			log.Info("Updating Deployment", "name", deployment.Name)
			if err := r.Update(ctx, deployment); err != nil {
				return ctrl.Result{}, err
			}
		}
	}

	// 4. Create or update the Service
	service := &corev1.Service{}
	serviceName := types.NamespacedName{Name: fmt.Sprintf("%s-svc", demoApp.Name), Namespace: demoApp.Namespace}

	err = r.Get(ctx, serviceName, service)
	if err != nil && errors.IsNotFound(err) {
		service = r.buildService(demoApp, port)
		if err := controllerutil.SetControllerReference(demoApp, service, r.Scheme); err != nil {
			return ctrl.Result{}, err
		}
		log.Info("Creating Service", "name", service.Name)
		if err := r.Create(ctx, service); err != nil {
			return ctrl.Result{}, err
		}
	} else if err != nil {
		return ctrl.Result{}, err
	} else {
		// Update existing Service if the target port changed
		currentTarget := service.Spec.Ports[0].TargetPort.IntVal
		if len(service.Spec.Ports) > 0 && currentTarget != port {
			service.Spec.Ports[0].TargetPort = intstr.FromInt32(port)
			log.Info("Updating Service", "name", service.Name, "targetPort", port)
			if err := r.Update(ctx, service); err != nil {
				return ctrl.Result{}, err
			}
		}
	}

	// 5. Update status — read back the Deployment to get available replicas
	if err := r.Get(ctx, deploymentName, deployment); err == nil {
		demoApp.Status.AvailableReplicas = deployment.Status.AvailableReplicas
		if err := r.Status().Update(ctx, demoApp); err != nil {
			log.Error(err, "Failed to update DemoApp status")
			return ctrl.Result{}, err
		}
	}

	log.Info("Reconcile complete", "name", demoApp.Name)
	return ctrl.Result{}, nil
}

// buildDeployment creates a Deployment object for the given DemoApp.
func (r *DemoAppReconciler) buildDeployment(app *appsv1alpha1.DemoApp, image string, replicas int32, port int32) *appsv1.Deployment {
	labels := map[string]string{
		"app.kubernetes.io/name":       app.Name,
		"app.kubernetes.io/managed-by": "demoapp-operator",
	}

	return &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      app.Name,
			Namespace: app.Namespace,
			Labels:    labels,
		},
		Spec: appsv1.DeploymentSpec{
			Replicas: &replicas,
			Selector: &metav1.LabelSelector{
				MatchLabels: labels,
			},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Labels: labels,
				},
				Spec: corev1.PodSpec{
					Containers: []corev1.Container{
						{
							Name:  "app",
							Image: image,
							Ports: []corev1.ContainerPort{
								{
									ContainerPort: port,
									Protocol:      corev1.ProtocolTCP,
								},
							},
						},
					},
				},
			},
		},
	}
}

// buildService creates a ClusterIP Service for the given DemoApp.
func (r *DemoAppReconciler) buildService(app *appsv1alpha1.DemoApp, port int32) *corev1.Service {
	labels := map[string]string{
		"app.kubernetes.io/name":       app.Name,
		"app.kubernetes.io/managed-by": "demoapp-operator",
	}

	return &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      fmt.Sprintf("%s-svc", app.Name),
			Namespace: app.Namespace,
			Labels:    labels,
		},
		Spec: corev1.ServiceSpec{
			Selector: labels,
			Ports: []corev1.ServicePort{
				{
					Port:       port,
					TargetPort: intstr.FromInt32(port),
					Protocol:   corev1.ProtocolTCP,
				},
			},
			Type: corev1.ServiceTypeClusterIP,
		},
	}
}

// SetupWithManager sets up the controller with the Manager.
// It watches DemoApp resources and also owns Deployments and Services
// so that changes to those child resources trigger reconciliation.
func (r *DemoAppReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&appsv1alpha1.DemoApp{}).
		Owns(&appsv1.Deployment{}).
		Owns(&corev1.Service{}).
		Named("demoapp").
		Complete(r)
}
