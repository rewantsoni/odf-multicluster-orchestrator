package utils

import (
	"context"
	"fmt"

	extv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// Optional CRDs that decide which controllers and caches the manager sets up at startup.
const (
	ClusterVersionCrdName = "clusterversions.config.openshift.io"
	ConsolePluginCrdName  = "consoleplugins.console.openshift.io"
	TLSProfileCrdName     = "tlsprofiles.ocs.openshift.io"
)

// GetAvailableCRDNames returns the names of all CRDs installed in the cluster.
// Use an uncached client: it runs before the manager cache is started.
func GetAvailableCRDNames(ctx context.Context, cl client.Client) (map[string]bool, error) {
	crdList := &metav1.PartialObjectMetadataList{}
	crdList.SetGroupVersionKind(extv1.SchemeGroupVersion.WithKind("CustomResourceDefinitionList"))
	if err := cl.List(ctx, crdList); err != nil {
		return nil, fmt.Errorf("error listing CRDs: %w", err)
	}
	available := make(map[string]bool, len(crdList.Items))
	for i := range crdList.Items {
		available[crdList.Items[i].Name] = true
	}
	return available, nil
}
