package main

import (
	"k8s.io/utils/ptr"

	"github.com/crossplane/function-sdk-go/resource"

	metav1 "dev.upbound.io/models/io/k8s/meta/v1"
)

// The composition resource names, which are the metadata.name as well. Renaming
// one deletes the live resource and creates another: for the AKS, the cluster
// with everything on it.
const (
	keyNetwork resource.Name = "composite-network-aks"
	keyAKS     resource.Name = "composite-cluster-aks"
	keyOss     resource.Name = "composite-observability-oss"
	keyFlux    resource.Name = "composite-flux"

	keyUsageAKSByFlux           resource.Name = "usage-aks-by-flux"
	keyUsageAKSByOss            resource.Name = "usage-aks-by-oss"
	keyUsageAKSByLabeledRelease resource.Name = "usage-aks-by-arbitrary-labeled-release"
)

const (
	clusterIDLabel = "aks.azure.platform.upbound.io/cluster-id"

	// deletionOrderingLabel marks the Releases that a Usage selects.
	deletionOrderingLabel = "platform.upbound.io/deletion-ordering"
	deletionOrderingOn    = "enabled"
)

// metadata names a composed resource after its composition resource name.
func metadata(name resource.Name) *metav1.ObjectMeta {
	return &metav1.ObjectMeta{Name: ptr.To(string(name))}
}
