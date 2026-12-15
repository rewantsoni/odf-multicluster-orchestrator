package utils

import (
	"context"
	"fmt"
	"strings"

	"k8s.io/apimachinery/pkg/types"
	clusterv1 "open-cluster-management.io/api/cluster/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

const (
	// ClusterIDClusterClaimName is the reserved OCM ClusterClaim holding the unique cluster ID
	ClusterIDClusterClaimName = "id.k8s.io"
	// ManagedClusterIDIndexName is the cache field index on the id.k8s.io ClusterClaim value
	ManagedClusterIDIndexName          = "status.clusterClaims.id.k8s.io"
	OdfInfoClusterClaimNamespacedName  = "odfinfo.odf.openshift.io"
	IbmScaleClusterClaimNamespacedName = "scale.spectrum.ibm.com"
)

// SupportedStorageVendorClaims lists all supported storage vendor cluster claim names
var SupportedStorageVendorClaims = []string{
	OdfInfoClusterClaimNamespacedName,
	IbmScaleClusterClaimNamespacedName,
}

// GetClusterID returns the cluster ID (id.k8s.io ClusterClaim) of the named ManagedCluster.
// On OpenShift clusters managed by ACM/MCE this is the ClusterVersion ID.
func GetClusterID(ctx context.Context, c client.Client, clusterName string) (string, error) {
	var managedCluster clusterv1.ManagedCluster
	if err := c.Get(ctx, types.NamespacedName{Name: clusterName}, &managedCluster); err != nil {
		return "", err
	}
	for _, claim := range managedCluster.Status.ClusterClaims {
		if claim.Name == ClusterIDClusterClaimName && claim.Value != "" {
			return claim.Value, nil
		}
	}
	return "", fmt.Errorf("cannot find ClusterClaim %q in ManagedCluster %q status", ClusterIDClusterClaimName, clusterName)
}

// ManagedClusterIDIndexFunc indexes ManagedClusters by their id.k8s.io ClusterClaim value.
// Register it with ManagedClusterIDIndexName on the manager cache (and on fake clients in tests).
func ManagedClusterIDIndexFunc(o client.Object) []string {
	mc, ok := o.(*clusterv1.ManagedCluster)
	if !ok {
		return nil
	}
	for _, claim := range mc.Status.ClusterClaims {
		if claim.Name == ClusterIDClusterClaimName && claim.Value != "" {
			return []string{claim.Value}
		}
	}
	return nil
}

// GetManagedClusterById fetches the ManagedCluster whose id.k8s.io ClusterClaim matches clusterId.
// The client must have ManagedClusterIDIndexName registered.
func GetManagedClusterById(ctx context.Context, c client.Client, clusterId string) (*clusterv1.ManagedCluster, error) {
	if clusterId == "" {
		return nil, fmt.Errorf("cluster ID must not be empty")
	}

	managedClusterList := &clusterv1.ManagedClusterList{}
	if err := c.List(ctx, managedClusterList, client.MatchingFields{ManagedClusterIDIndexName: clusterId}); err != nil {
		return nil, fmt.Errorf("failed to list managed clusters: %v", err)
	}

	switch len(managedClusterList.Items) {
	case 0:
		return nil, fmt.Errorf("managed cluster with ID %s not found", clusterId)
	case 1:
		return &managedClusterList.Items[0], nil
	default:
		return nil, fmt.Errorf("found %d managed clusters with ID %s, expected exactly one", len(managedClusterList.Items), clusterId)
	}
}

// GetNamespacedNameFromClusterClaim extracts a namespaced name from a specific ClusterClaim
func GetNamespacedNameFromClusterClaim(managedCluster *clusterv1.ManagedCluster, claimName string) (types.NamespacedName, error) {
	clusterClaims := managedCluster.Status.ClusterClaims
	for _, claim := range clusterClaims {
		if claim.Name == claimName {
			namespacedName := strings.Split(claim.Value, "/")
			if len(namespacedName) != 2 {
				return types.NamespacedName{}, fmt.Errorf("invalid format for namespaced name claim %q: expected 'namespace/name', got '%s'", claimName, claim.Value)
			}
			return types.NamespacedName{Namespace: namespacedName[0], Name: namespacedName[1]}, nil
		}
	}

	return types.NamespacedName{}, fmt.Errorf("cannot find ClusterClaim %q in ManagedCluster status", claimName)
}

// GetAllStorageVendorConfigMaps returns a map of cluster claim name to ConfigMap namespaced name
// for all supported storage vendors that have claims in the ManagedCluster
func GetAllStorageVendorConfigMaps(managedCluster *clusterv1.ManagedCluster) map[string]types.NamespacedName {
	result := make(map[string]types.NamespacedName)

	for _, claimName := range SupportedStorageVendorClaims {
		if nsName, err := GetNamespacedNameFromClusterClaim(managedCluster, claimName); err == nil {
			result[claimName] = nsName
		}
	}

	return result
}

// HasClusterClaim checks if a ManagedCluster has a specific cluster claim
func HasClusterClaim(mc *clusterv1.ManagedCluster, claimName string) bool {
	claims := mc.Status.ClusterClaims
	for _, claim := range claims {
		if claim.Name == claimName {
			return true
		}
	}
	return false
}

// HasRequiredODFKey checks if the ManagedCluster has the ODF cluster claim
func HasRequiredODFKey(mc *clusterv1.ManagedCluster) bool {
	return HasClusterClaim(mc, OdfInfoClusterClaimNamespacedName)
}

// HasRequiredIbmScaleKey checks if the ManagedCluster has the IBM Storage Scale cluster claim
func HasRequiredIbmScaleKey(mc *clusterv1.ManagedCluster) bool {
	return HasClusterClaim(mc, IbmScaleClusterClaimNamespacedName)
}

// HasRequiredStorageVendorKey checks if the ManagedCluster has any supported storage vendor cluster claim
func HasRequiredStorageVendorKey(mc *clusterv1.ManagedCluster) bool {
	for _, claimName := range SupportedStorageVendorClaims {
		if HasClusterClaim(mc, claimName) {
			return true
		}
	}
	return false
}
