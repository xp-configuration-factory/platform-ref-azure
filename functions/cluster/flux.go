package main

import (
	"k8s.io/utils/ptr"

	"github.com/crossplane/function-sdk-go/resource"

	gitopsv1alpha1 "dev.upbound.io/models/io/upbound/platform/gitops/v1alpha1"
)

// What the Flux gets for a value that the XR doesn't set.
const (
	defaultFluxVersion     = "2.10.6"
	defaultFluxSyncVersion = "1.7.2"
	defaultGitInterval     = "5m0s"
	defaultGitTimeout      = "60s"
	defaultGitPath         = "/"
)

// flux is Flux and the Git repository it syncs to the cluster.
type flux struct{}

func (flux) Validate(in *input) error {
	return required(
		missing("spec.parameters.gitops.git.url", in.git.URL),
		missing("spec.parameters.gitops.git.ref", in.git.Ref),
	)
}

func (flux) Build(in *input) (built, error) {
	resources, err := toComposedResources(map[resource.Name]any{
		keyFlux: &gitopsv1alpha1.Flux{
			APIVersion: ptr.To(gitopsv1alpha1.FluxAPIVersiongitopsPlatformUpboundIoV1Alpha1),
			Kind:       ptr.To(gitopsv1alpha1.FluxKindFlux),
			Metadata:   metadata(keyFlux),
			Spec: &gitopsv1alpha1.FluxSpec{Parameters: &gitopsv1alpha1.FluxSpecParameters{
				ManagementPolicies: policies[gitopsv1alpha1.FluxSpecParametersManagementPoliciesItem](in.parameters),
				// The ProviderConfig that the AKS names after the id: Flux runs in the
				// cluster, not in Azure.
				ProviderConfigName: ptr.To(in.id),
				Operators: &gitopsv1alpha1.FluxSpecParametersOperators{
					Flux:     &gitopsv1alpha1.FluxSpecParametersOperatorsFlux{Version: ptr.To(ptr.Deref(in.fluxVersion, defaultFluxVersion))},
					FluxSync: &gitopsv1alpha1.FluxSpecParametersOperatorsFluxSync{Version: ptr.To(ptr.Deref(in.fluxSyncVersion, defaultFluxSyncVersion))},
				},
				Source: &gitopsv1alpha1.FluxSpecParametersSource{Git: &gitopsv1alpha1.FluxSpecParametersSourceGit{
					URL:      in.git.URL,
					Ref:      &gitopsv1alpha1.FluxSpecParametersSourceGitRef{Name: in.git.Ref.Name},
					Path:     ptr.To(ptr.Deref(in.git.Path, defaultGitPath)),
					Interval: ptr.To(ptr.Deref(in.git.Interval, defaultGitInterval)),
					Timeout:  ptr.To(ptr.Deref(in.git.Timeout, defaultGitTimeout)),
				}},
			}},
		},
	})
	return built{resources: resources}, err
}
