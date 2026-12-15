/*
Copyright 2026 Red Hat Data Foundation.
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

package crdspresence

import (
	"context"
	"log/slog"
	"slices"

	"github.com/red-hat-storage/odf-multicluster-orchestrator/pkg/utils"

	extv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/predicate"
)

// CrdsWatchedForPresenceRestart lists the CRDs whose presence decides, at startup, which
// controllers and caches the manager sets up (see internal/controller/manager.go).
// If one of them is installed or removed later, the process restarts to pick up the change.
var CrdsWatchedForPresenceRestart = []string{
	utils.ClusterVersionCrdName,
	utils.ConsolePluginCrdName,
}

// CrdsPresenceReconciler shuts the manager down when the presence of a watched CRD
// no longer matches what was found at startup, so the container restarts.
type CrdsPresenceReconciler struct {
	client.Client
	Logger            *slog.Logger
	AvailableCrds     map[string]bool
	ShutdownContainer func()
}

// +kubebuilder:rbac:groups=apiextensions.k8s.io,resources=customresourcedefinitions,verbs=get;list;watch

func (r *CrdsPresenceReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		Named("CrdsPresence").
		For(
			&extv1.CustomResourceDefinition{},
			builder.WithPredicates(
				predicate.NewPredicateFuncs(func(obj client.Object) bool {
					return slices.Contains(CrdsWatchedForPresenceRestart, obj.GetName())
				}),
				utils.EventTypePredicate(true, false, true, false),
			),
			builder.OnlyMetadata,
		).
		Complete(r)
}

func (r *CrdsPresenceReconciler) Reconcile(ctx context.Context, _ ctrl.Request) (ctrl.Result, error) {
	for _, name := range CrdsWatchedForPresenceRestart {
		crd := &metav1.PartialObjectMetadata{}
		crd.SetGroupVersionKind(extv1.SchemeGroupVersion.WithKind("CustomResourceDefinition"))
		crd.Name = name
		if err := r.Get(ctx, client.ObjectKeyFromObject(crd), crd); client.IgnoreNotFound(err) != nil {
			r.Logger.Error("Failed to get CRD", "CRD", name, "error", err)
			return ctrl.Result{}, err
		}
		presentNow := crd.UID != ""
		if r.AvailableCrds[name] != presentNow {
			r.Logger.Info("CRD presence changed, restarting the container",
				"CRD", name,
				"presentAtStart", r.AvailableCrds[name],
				"presentNow", presentNow,
			)
			r.ShutdownContainer()
			return ctrl.Result{}, nil
		}
	}
	return ctrl.Result{}, nil
}
