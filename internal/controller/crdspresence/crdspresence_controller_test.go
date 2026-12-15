//go:build unit
// +build unit

package crdspresence

import (
	"context"
	"log/slog"
	"testing"

	"github.com/red-hat-storage/odf-multicluster-orchestrator/pkg/utils"

	"github.com/stretchr/testify/assert"
	extv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

func crd(name string) client.Object {
	return &extv1.CustomResourceDefinition{ObjectMeta: metav1.ObjectMeta{Name: name, UID: types.UID("uid-" + name)}}
}

func TestCrdsPresenceReconcile(t *testing.T) {
	scheme := runtime.NewScheme()
	assert.NoError(t, extv1.AddToScheme(scheme))

	allPresent := map[string]bool{
		utils.ClusterVersionCrdName: true,
		utils.ConsolePluginCrdName:  true,
	}

	cases := []struct {
		name         string
		atStart      map[string]bool
		inCluster    []client.Object
		wantShutdown bool
	}{
		{
			name:      "all present at start and now",
			atStart:   allPresent,
			inCluster: []client.Object{crd(utils.ClusterVersionCrdName), crd(utils.ConsolePluginCrdName)},
		},
		{
			name:    "none present at start and now",
			atStart: map[string]bool{},
		},
		{
			name:         "CRD installed after start",
			atStart:      map[string]bool{},
			inCluster:    []client.Object{crd(utils.ConsolePluginCrdName)},
			wantShutdown: true,
		},
		{
			name:         "CRD removed after start",
			atStart:      allPresent,
			inCluster:    []client.Object{crd(utils.ClusterVersionCrdName)},
			wantShutdown: true,
		},
		{
			name:      "TLSProfile CRD does not restart (dynamic watch)",
			atStart:   allPresent,
			inCluster: []client.Object{crd(utils.ClusterVersionCrdName), crd(utils.ConsolePluginCrdName), crd(utils.TLSProfileCrdName)},
		},
		{
			name:      "unrelated CRD does not matter",
			atStart:   map[string]bool{},
			inCluster: []client.Object{crd("foo.example.com")},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			shutdown := false
			r := &CrdsPresenceReconciler{
				Client:            fake.NewClientBuilder().WithScheme(scheme).WithObjects(c.inCluster...).Build(),
				Logger:            slog.Default(),
				AvailableCrds:     c.atStart,
				ShutdownContainer: func() { shutdown = true },
			}
			_, err := r.Reconcile(context.TODO(), ctrl.Request{})
			assert.NoError(t, err)
			assert.Equal(t, c.wantShutdown, shutdown)
		})
	}
}
