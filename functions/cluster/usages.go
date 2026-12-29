package main

import (
	"k8s.io/utils/ptr"

	"github.com/crossplane/function-sdk-go/resource"

	protectionv1beta1 "dev.upbound.io/models/io/crossplane/protection/v1beta1"
	platformazurev1alpha1 "dev.upbound.io/models/io/upbound/platform/azure/v1alpha1"
	gitopsv1alpha1 "dev.upbound.io/models/io/upbound/platform/gitops/v1alpha1"
	observev1alpha1 "dev.upbound.io/models/io/upbound/platform/observe/v1alpha1"
)

// usages order the deletion of the cluster: they refuse the deletion of the AKS
// while something in it is in use. They are composed from the start and find
// both sides by selector.
type usages struct{ noValidate }

func (usages) Build(in *input) (built, error) {
	resources, err := toComposedResources(map[resource.Name]any{
		keyUsageAKSByFlux:           aksUsage(in, keyUsageAKSByFlux, composedBy(string(gitopsv1alpha1.FluxAPIVersiongitopsPlatformUpboundIoV1Alpha1), "Flux")),
		keyUsageAKSByOss:            aksUsage(in, keyUsageAKSByOss, composedBy(string(observev1alpha1.OssAPIVersionobservePlatformUpboundIoV1Alpha1), "Oss")),
		keyUsageAKSByLabeledRelease: aksUsage(in, keyUsageAKSByLabeledRelease, labeledRelease()),
	})
	if err != nil {
		return built{}, err
	}
	// The XR's readiness doesn't wait for this one: a Usage isn't ready while its
	// selector finds nothing, and there may never be a labeled Release.
	resources[keyUsageAKSByLabeledRelease].Ready = resource.ReadyTrue
	return built{resources: resources}, nil
}

// aksUsage keeps the AKS that this XR composes until by is gone.
func aksUsage(in *input, name resource.Name, by *protectionv1beta1.UsageSpecBy) *protectionv1beta1.Usage {
	meta := metadata(name)
	meta.Namespace = ptr.To(in.namespace)
	return &protectionv1beta1.Usage{
		APIVersion: ptr.To(protectionv1beta1.UsageAPIVersionprotectionCrossplaneIoV1Beta1),
		Kind:       ptr.To(protectionv1beta1.UsageKindUsage),
		Metadata:   meta,
		Spec: &protectionv1beta1.UsageSpec{
			// Repeats a refused deletion as soon as the last Usage is gone.
			ReplayDeletion: ptr.To(true),
			Of: &protectionv1beta1.UsageSpecOf{
				APIVersion:       ptr.To(string(platformazurev1alpha1.AKSApiVersionazurePlatformUpboundIoV1Alpha1)),
				Kind:             ptr.To(string(platformazurev1alpha1.AKSKindAKS)),
				ResourceSelector: &protectionv1beta1.UsageSpecOfResourceSelector{MatchControllerRef: ptr.To(true)},
			},
			By: by,
		},
	}
}

// composedBy selects the resource of a kind that this XR composes.
func composedBy(apiVersion, kind string) *protectionv1beta1.UsageSpecBy {
	return &protectionv1beta1.UsageSpecBy{
		APIVersion:       ptr.To(apiVersion),
		Kind:             ptr.To(kind),
		ResourceSelector: &protectionv1beta1.UsageSpecByResourceSelector{MatchControllerRef: ptr.To(true)},
	}
}

// labeledRelease selects a Helm Release in the XR's namespace that has the
// deletion-ordering label.
func labeledRelease() *protectionv1beta1.UsageSpecBy {
	return &protectionv1beta1.UsageSpecBy{
		APIVersion: ptr.To("helm.m.crossplane.io/v1beta1"),
		Kind:       ptr.To("Release"),
		ResourceSelector: &protectionv1beta1.UsageSpecByResourceSelector{
			MatchLabels: &map[string]string{deletionOrderingLabel: deletionOrderingOn},
		},
	}
}
