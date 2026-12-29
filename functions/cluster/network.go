package main

import (
	"k8s.io/utils/ptr"

	"github.com/crossplane/function-sdk-go/resource"

	platformazurev1alpha1 "dev.upbound.io/models/io/upbound/platform/azure/v1alpha1"
)

// network is the virtual network with a subnet for the nodes and one for MySQL
// databases.
type network struct{ noValidate }

func (network) Build(in *input) (built, error) {
	resources, err := toComposedResources(map[resource.Name]any{
		keyNetwork: &platformazurev1alpha1.Network{
			APIVersion: ptr.To(platformazurev1alpha1.NetworkAPIVersionazurePlatformUpboundIoV1Alpha1),
			Kind:       ptr.To(platformazurev1alpha1.NetworkKindNetwork),
			Metadata:   metadata(keyNetwork),
			Spec: &platformazurev1alpha1.NetworkSpec{Parameters: &platformazurev1alpha1.NetworkSpecParameters{
				ID:                 ptr.To(in.id),
				Region:             ptr.To(in.region),
				ManagementPolicies: policies[platformazurev1alpha1.NetworkSpecParametersManagementPoliciesItem](in.parameters),
				ProviderConfigName: ptr.To(in.providerConfigName),
				AddressRange:       ptr.To("10.1.0.0/16"),
				GeneralSubnetRange: ptr.To("10.1.1.0/24"),
				DatabaseSubnets: &[]platformazurev1alpha1.NetworkSpecParametersDatabaseSubnetsItem{{
					AddressRange: ptr.To("10.1.2.0/24"),
					ServiceType:  ptr.To(platformazurev1alpha1.NetworkSpecParametersDatabaseSubnetsItemServiceTypemysql),
				}},
			}},
		},
	})
	return built{resources: resources}, err
}
