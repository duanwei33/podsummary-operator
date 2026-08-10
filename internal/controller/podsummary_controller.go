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
	"time"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/equality"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	log "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	statsv1alpha1 "github.com/duanwei33/podsummary-operator/api/v1alpha1"
)

// PodSummaryReconciler reconciles a PodSummary object
type PodSummaryReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=stats.example.com,resources=podsummaries,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=stats.example.com,resources=podsummaries/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=stats.example.com,resources=podsummaries/finalizers,verbs=update
// +kubebuilder:rbac:groups="",resources=pods,verbs=get;list;watch

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the cluster closer to the desired state.
// TODO(user): Modify the Reconcile function to compare the state specified by
// the PodSummary object against the actual cluster state, and then
// perform operations to make the cluster state reflect the state specified by
// the user.
//
// For more details, check Reconcile and its Result here:
// - https://pkg.go.dev/sigs.k8s.io/controller-runtime@v0.24.1/pkg/reconcile

func (r *PodSummaryReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	logger.Info("Reconciling PodSummary", "name", req.NamespacedName)

	// 1. Fetch the PodSummary instance
	var summary statsv1alpha1.PodSummary
	if err := r.Get(ctx, req.NamespacedName, &summary); err != nil {
		if apierrors.IsNotFound(err) {
			logger.Info("PodSummary not found, skipping", "name", req.NamespacedName)
			return ctrl.Result{}, nil
		}
		return ctrl.Result{}, err
	}

	// 2. Build the label selector
	listOpts := []client.ListOption{}
	if summary.Spec.LabelSelector != nil {
		selector, err := metav1.LabelSelectorAsSelector(summary.Spec.LabelSelector)
		if err != nil {
			logger.Error(err, "invalid label selector")
			return ctrl.Result{}, nil
		}
		listOpts = append(listOpts, client.MatchingLabelsSelector{Selector: selector})
	}

	// 3. Retrieve Pods from the client cache (informer)
	var allPods []corev1.Pod
	if len(summary.Spec.TargetNamespaces) > 0 {
		for _, ns := range summary.Spec.TargetNamespaces {
			var nsPodList corev1.PodList
			nsOpts := append(listOpts, client.InNamespace(ns))
			if err := r.List(ctx, &nsPodList, nsOpts...); err != nil {
				return ctrl.Result{}, err
			}
			allPods = append(allPods, nsPodList.Items...)
		}
	} else {
		var podList corev1.PodList
		if err := r.List(ctx, &podList, listOpts...); err != nil {
			return ctrl.Result{}, err
		}
		allPods = podList.Items
	}

	// 4. Tally the Pod phase counts
	newStatus := calculateStats(allPods)
	newStatus.LastUpdated = metav1.Now()

	logger.Info("Computed Pod summary",
		"name", req.NamespacedName,
		"total", newStatus.TotalPods,
		"running", newStatus.RunningPods,
		"pending", newStatus.PendingPods,
		"failed", newStatus.FailedPods,
		"succeeded", newStatus.SucceededPods)

	// 5. Skip the status update if nothing changed
	if !equality.Semantic.DeepEqual(summary.Status, newStatus) {
		summary.Status = newStatus
		if err := r.Status().Update(ctx, &summary); err != nil {
			logger.Error(err, "failed to update PodSummary status")
			return ctrl.Result{}, err
		}
		logger.Info("Updated PodSummary status", "name", req.NamespacedName)
	} else {
		logger.Info("PodSummary status unchanged, skip update", "name", req.NamespacedName)
	}

	// 6. Handle periodic requeue
	if summary.Spec.RefreshInterval != "" {
		if d, err := time.ParseDuration(summary.Spec.RefreshInterval); err == nil {
			return ctrl.Result{RequeueAfter: d}, nil
		}
	}

	return ctrl.Result{}, nil
}

// calculateStats aggregates the Pod phase counts
func calculateStats(pods []corev1.Pod) statsv1alpha1.PodSummaryStatus {
	var status statsv1alpha1.PodSummaryStatus
	status.TotalPods = int32(len(pods))

	for _, pod := range pods {
		switch pod.Status.Phase {
		case corev1.PodRunning:
			status.RunningPods++
		case corev1.PodPending:
			status.PendingPods++
		case corev1.PodFailed:
			status.FailedPods++
		case corev1.PodSucceeded:
			status.SucceededPods++
		}
	}
	return status
}

// SetupWithManager registers the controller with the Manager
func (r *PodSummaryReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&statsv1alpha1.PodSummary{}).
		Watches(&corev1.Pod{}, handler.EnqueueRequestsFromMapFunc(r.podToPodSummaries)).
		Complete(r)
}

// podToPodSummaries maps a changed Pod to all PodSummary objects so the
// summary is recomputed whenever any watched Pod changes phase.
func (r *PodSummaryReconciler) podToPodSummaries(ctx context.Context, obj client.Object) []reconcile.Request {
	var list statsv1alpha1.PodSummaryList
	if err := r.List(ctx, &list); err != nil {
		log.FromContext(ctx).Error(err, "failed to list PodSummary for pod event")
		return nil
	}

	requests := make([]reconcile.Request, 0, len(list.Items))
	for _, item := range list.Items {
		requests = append(requests, reconcile.Request{
			NamespacedName: client.ObjectKey{Namespace: item.Namespace, Name: item.Name},
		})
	}
	return requests
}
