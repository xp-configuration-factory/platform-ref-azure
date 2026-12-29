package main

import (
	"k8s.io/utils/ptr"

	"github.com/crossplane/function-sdk-go/resource"

	platformazurev1alpha1 "dev.upbound.io/models/io/upbound/platform/azure/v1alpha1"
)

// aks is the AKS cluster with its nodes. It finds the network by the id that both
// have.
type aks struct{}

func (aks) Validate(in *input) error {
	return required(missing("spec.parameters.nodes.count", in.nodeCount))
}

func (aks) Build(in *input) (built, error) {
	meta := metadata(keyAKS)
	meta.Labels = &map[string]string{clusterIDLabel: in.id}

	count := *in.nodeCount
	if count == 0 {
		count = 1
	}

	resources, err := toComposedResources(map[resource.Name]any{
		keyAKS: &platformazurev1alpha1.AKS{
			APIVersion: ptr.To(platformazurev1alpha1.AKSApiVersionazurePlatformUpboundIoV1Alpha1),
			Kind:       ptr.To(platformazurev1alpha1.AKSKindAKS),
			Metadata:   meta,
			Spec: &platformazurev1alpha1.AKSSpec{Parameters: &platformazurev1alpha1.AKSSpecParameters{
				ID:                 ptr.To(in.id),
				Region:             ptr.To(in.region),
				ManagementPolicies: policies[platformazurev1alpha1.AKSSpecParametersManagementPoliciesItem](in.parameters),
				ProviderConfigName: ptr.To(in.providerConfigName),
				Version:            ptr.To(platformazurev1alpha1.AKSSpecParametersVersion(in.version)),
				Nodes: &platformazurev1alpha1.AKSSpecParametersNodes{
					Count:        ptr.To(count),
					InstanceType: ptr.To(in.instanceType),
				},
			}},
		},
	})
	return built{resources: resources}, err
}
