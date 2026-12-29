package main

import (
	"strings"

	"k8s.io/utils/ptr"

	"github.com/crossplane/crossplane-runtime/v2/pkg/fieldpath"
	"github.com/crossplane/function-sdk-go/errors"
	"github.com/crossplane/function-sdk-go/resource/composite"

	clusterv1alpha1 "dev.upbound.io/models/io/upbound/platformref/azure/v1alpha1"
)

// The API's defaults, for an XR that reaches the function without them.
const (
	defaultProviderConfigName = "default"
	defaultManagementPolicy   = "*"
	defaultVersion            = "1.34"
	defaultInstanceType       = "Standard_B2s"
)

// parameters are the XR's spec.parameters. What is nil isn't set.
type parameters struct {
	id                 string
	region             string
	providerConfigName string   // of the Azure resources, never empty
	managementPolicies []string // never empty

	version      string // of Kubernetes
	nodeCount    *int
	instanceType string

	fluxVersion       *string
	fluxSyncVersion   *string
	prometheusVersion *string
	git               clusterv1alpha1.ClusterSpecParametersGitopsGit
}

// parseParameters checks what more than one component needs. The rest is up to
// the component that needs it.
func parseParameters(xr *composite.Unstructured) (*parameters, error) {
	var in *clusterv1alpha1.ClusterSpecParameters
	if err := xr.GetValueInto("spec.parameters", &in); err != nil && !fieldpath.IsNotFound(err) {
		return nil, errors.Wrap(err, "cannot read spec.parameters")
	}
	if in == nil {
		return nil, required("spec.parameters")
	}
	if err := required(
		missing("spec.parameters.id", in.ID),
		missing("spec.parameters.region", in.Region),
	); err != nil {
		return nil, err
	}

	nodes := ptr.Deref(in.Nodes, clusterv1alpha1.ClusterSpecParametersNodes{})
	operators := ptr.Deref(in.Operators, clusterv1alpha1.ClusterSpecParametersOperators{})
	p := &parameters{
		id:                 *in.ID,
		region:             *in.Region,
		providerConfigName: ptr.Deref(in.ProviderConfigName, ""),
		version:            string(ptr.Deref(in.Version, defaultVersion)),
		nodeCount:          nodes.Count,
		instanceType:       ptr.Deref(nodes.InstanceType, defaultInstanceType),
		fluxVersion:        ptr.Deref(operators.Flux, clusterv1alpha1.ClusterSpecParametersOperatorsFlux{}).Version,
		fluxSyncVersion:    ptr.Deref(operators.FluxSync, clusterv1alpha1.ClusterSpecParametersOperatorsFluxSync{}).Version,
		prometheusVersion:  ptr.Deref(operators.Prometheus, clusterv1alpha1.ClusterSpecParametersOperatorsPrometheus{}).Version,
		git: ptr.Deref(ptr.Deref(in.Gitops, clusterv1alpha1.ClusterSpecParametersGitops{}).Git,
			clusterv1alpha1.ClusterSpecParametersGitopsGit{}),
	}
	if p.providerConfigName == "" {
		p.providerConfigName = defaultProviderConfigName
	}
	for _, m := range ptr.Deref(in.ManagementPolicies, nil) {
		p.managementPolicies = append(p.managementPolicies, string(m))
	}
	if len(p.managementPolicies) == 0 {
		p.managementPolicies = []string{defaultManagementPolicy}
	}
	return p, nil
}

// policies converts the management policies to a model's enum type.
func policies[T ~string](p *parameters) *[]T {
	out := make([]T, len(p.managementPolicies))
	for i, m := range p.managementPolicies {
		out[i] = T(m)
	}
	return &out
}

// missing is the path of a field that isn't set, and empty for one that is.
func missing[T any](path string, value *T) string {
	if value == nil {
		return path
	}
	return ""
}

// required is an error that names the paths that aren't empty, or nil when all
// are.
func required(paths ...string) error {
	var names []string
	for _, p := range paths {
		if p != "" {
			names = append(names, p)
		}
	}
	if len(names) == 0 {
		return nil
	}
	return errors.Errorf("required but not set: %s", strings.Join(names, ", "))
}
