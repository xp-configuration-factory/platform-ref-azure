package main

import (
	"k8s.io/utils/ptr"

	"github.com/crossplane/function-sdk-go/resource"

	observev1alpha1 "dev.upbound.io/models/io/upbound/platform/observe/v1alpha1"
)

// oss is Prometheus and Grafana.
type oss struct{ noValidate }

func (oss) Build(in *input) (built, error) {
	resources, err := toComposedResources(map[resource.Name]any{
		keyOss: &observev1alpha1.Oss{
			APIVersion: ptr.To(observev1alpha1.OssAPIVersionobservePlatformUpboundIoV1Alpha1),
			Kind:       ptr.To(observev1alpha1.OssKindOss),
			Metadata:   metadata(keyOss),
			Spec: &observev1alpha1.OssSpec{Parameters: &observev1alpha1.OssSpecParameters{
				ID:                 ptr.To(in.id),
				ManagementPolicies: policies[observev1alpha1.OssSpecParametersManagementPoliciesItem](in.parameters),
				Operators: &observev1alpha1.OssSpecParametersOperators{
					// Left out when the XR names none, so that the Oss runs the version
					// of its own API. A default here could downgrade a running stack.
					Prometheus: &observev1alpha1.OssSpecParametersOperatorsPrometheus{Version: in.prometheusVersion},
				},
			}},
		},
	})
	return built{resources: resources}, err
}
