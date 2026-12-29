package main

import (
	"context"
	"encoding/json"
	"maps"
	"slices"
	"testing"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/testing/protocmp"

	"github.com/crossplane/function-sdk-go/logging"
	fnv1 "github.com/crossplane/function-sdk-go/proto/v1"
	"github.com/crossplane/function-sdk-go/resource"
)

// The composition tests cover what each parameter renders and when the XR is
// ready. These cover what they can't reach: an XR without the XRD's defaults,
// fatal results, and what earlier pipeline steps desire.

// all are composed from the start.
var all = []string{
	"composite-cluster-aks", "composite-flux", "composite-network-aks", "composite-observability-oss",
	"usage-aks-by-arbitrary-labeled-release", "usage-aks-by-flux", "usage-aks-by-oss",
}

func mustResource(t *testing.T, v any) *fnv1.Resource {
	t.Helper()
	bs, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return &fnv1.Resource{Resource: resource.MustStructJSON(string(bs))}
}

// bareParameters are those the XRD requires. The XRD would default others.
func bareParameters() map[string]any {
	return map[string]any{
		"id":     "shop",
		"region": "northeurope",
		"nodes":  map[string]any{"count": 3},
		"gitops": map[string]any{"git": map[string]any{"url": "https://example.com/r", "ref": map[string]any{}}},
	}
}

func xr(t *testing.T, spec map[string]any) *fnv1.Resource {
	t.Helper()
	return mustResource(t, map[string]any{
		"apiVersion": "azure.platformref.upbound.io/v1alpha1",
		"kind":       "Cluster",
		"metadata":   map[string]any{"name": "payments", "namespace": "team-a"},
		"spec":       spec,
	})
}

func run(t *testing.T, req *fnv1.RunFunctionRequest) *fnv1.RunFunctionResponse {
	t.Helper()
	rsp, err := (&Function{log: logging.NewNopLogger()}).RunFunction(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	return rsp
}

func messages(rsp *fnv1.RunFunctionResponse) []string {
	var msgs []string
	for _, r := range rsp.GetResults() {
		msgs = append(msgs, r.GetSeverity().String()+": "+r.GetMessage())
	}
	return msgs
}

func composedNames(rsp *fnv1.RunFunctionResponse) []string {
	return slices.Sorted(maps.Keys(rsp.GetDesired().GetResources()))
}

// The function's own output, before Crossplane adds to it.
func TestIdentityAndReadiness(t *testing.T) {
	rsp := run(t, &fnv1.RunFunctionRequest{Observed: &fnv1.State{
		Composite: xr(t, map[string]any{"parameters": bareParameters()}),
	}})
	if m := messages(rsp); len(m) != 0 {
		t.Fatalf("results: want none, got %q", m)
	}
	if diff := cmp.Diff(all, composedNames(rsp)); diff != "" {
		t.Fatalf("composed resources (-want +got):\n%s", diff)
	}
	for name, r := range rsp.GetDesired().GetResources() {
		want := map[string]any{"name": name}
		ready := fnv1.Ready_READY_UNSPECIFIED
		switch name {
		case "composite-cluster-aks":
			want["labels"] = map[string]any{"aks.azure.platform.upbound.io/cluster-id": "shop"}
		case "usage-aks-by-flux", "usage-aks-by-oss":
			want["namespace"] = "team-a"
		case "usage-aks-by-arbitrary-labeled-release":
			want["namespace"] = "team-a"
			ready = fnv1.Ready_READY_TRUE
		}
		if diff := cmp.Diff(want, r.GetResource().AsMap()["metadata"]); diff != "" {
			t.Errorf("%s: metadata (-want +got):\n%s", name, diff)
		}
		if r.GetReady() != ready {
			t.Errorf("%s: ready: want %s, got %s", name, ready, r.GetReady())
		}
	}
}

// Without the XRD's defaults the function fills them in, except for the version of
// Prometheus: that is left out, never null.
func TestDefaults(t *testing.T) {
	want := func() map[string]any {
		policies := []any{"*"}
		return map[string]any{
			"composite-network-aks": map[string]any{
				"id": "shop", "region": "northeurope", "managementPolicies": policies, "providerConfigName": "default",
				"addressRange": "10.1.0.0/16", "generalSubnetRange": "10.1.1.0/24",
				"databaseSubnets": []any{map[string]any{"addressRange": "10.1.2.0/24", "serviceType": "mysql"}},
			},
			"composite-cluster-aks": map[string]any{
				"id": "shop", "region": "northeurope", "managementPolicies": policies, "providerConfigName": "default",
				"version": "1.34", "nodes": map[string]any{"count": float64(3), "instanceType": "Standard_B2s"},
			},
			"composite-observability-oss": map[string]any{
				"id": "shop", "managementPolicies": policies,
				"operators": map[string]any{"prometheus": map[string]any{}},
			},
			"composite-flux": map[string]any{
				"managementPolicies": policies, "providerConfigName": "shop",
				"operators": map[string]any{
					"flux":     map[string]any{"version": "2.10.6"},
					"fluxSync": map[string]any{"version": "1.7.2"},
				},
				"source": map[string]any{"git": map[string]any{
					"url": "https://example.com/r", "ref": map[string]any{}, "path": "/", "interval": "5m0s", "timeout": "60s",
				}},
			},
		}
	}
	cases := map[string]struct {
		set    map[string]any // over the bare parameters
		adjust func(want map[string]any)
	}{
		"OnlyRequired":            {},
		"EmptyOperators":          {set: map[string]any{"operators": map[string]any{}}},
		"OperatorsWithoutVersion": {set: map[string]any{"operators": map[string]any{"flux": map[string]any{}, "fluxSync": map[string]any{}, "prometheus": map[string]any{}}}},
		"EmptyValues":             {set: map[string]any{"managementPolicies": []any{}, "providerConfigName": ""}},
		"NoNodes": {
			set: map[string]any{"nodes": map[string]any{"count": 0}},
			adjust: func(want map[string]any) {
				want["composite-cluster-aks"].(map[string]any)["nodes"] = map[string]any{"count": float64(1), "instanceType": "Standard_B2s"}
			},
		},
		"OnlyPrometheus": {
			set: map[string]any{"operators": map[string]any{"prometheus": map[string]any{"version": "60.2.0"}}},
			adjust: func(want map[string]any) {
				want["composite-observability-oss"].(map[string]any)["operators"] = map[string]any{"prometheus": map[string]any{"version": "60.2.0"}}
			},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			p := bareParameters()
			maps.Copy(p, tc.set)
			rsp := run(t, &fnv1.RunFunctionRequest{Observed: &fnv1.State{Composite: xr(t, map[string]any{"parameters": p})}})
			if m := messages(rsp); len(m) != 0 {
				t.Fatalf("results: want none, got %q", m)
			}
			w := want()
			if tc.adjust != nil {
				tc.adjust(w)
			}
			got := map[string]any{}
			for name := range w {
				got[name] = rsp.GetDesired().GetResources()[name].GetResource().AsMap()["spec"].(map[string]any)["parameters"]
			}
			if diff := cmp.Diff(w, got); diff != "" {
				t.Errorf("parameters (-want +got):\n%s", diff)
			}
		})
	}
}

// Nothing is composed from an incomplete XR, and what earlier steps desire stays
// as it was.
func TestMissingParameters(t *testing.T) {
	// with sets a parameter, or removes it when the value is nil.
	with := func(name string, value any) map[string]any {
		p := bareParameters()
		if value == nil {
			delete(p, name)
		} else {
			p[name] = value
		}
		return map[string]any{"parameters": p}
	}
	git := func(v map[string]any) map[string]any { return with("gitops", map[string]any{"git": v}) }
	const noGit = "required but not set: spec.parameters.gitops.git.url, spec.parameters.gitops.git.ref"

	cases := map[string]struct {
		spec map[string]any
		want string
	}{
		"Parameters":     {map[string]any{}, "required but not set: spec.parameters"},
		"NullParameters": {map[string]any{"parameters": nil}, "required but not set: spec.parameters"},
		"Everything":     {map[string]any{"parameters": map[string]any{}}, "required but not set: spec.parameters.id, spec.parameters.region"},
		"ID":             {with("id", nil), "required but not set: spec.parameters.id"},
		"Region":         {with("region", nil), "required but not set: spec.parameters.region"},
		"Nodes":          {with("nodes", nil), "required but not set: spec.parameters.nodes.count"},
		"Count":          {with("nodes", map[string]any{"instanceType": "Standard_D2s_v5"}), "required but not set: spec.parameters.nodes.count"},
		"Gitops":         {with("gitops", nil), noGit},
		"Git":            {with("gitops", map[string]any{}), noGit},
		"URL":            {git(map[string]any{"ref": map[string]any{}}), "required but not set: spec.parameters.gitops.git.url"},
		"Ref":            {git(map[string]any{"url": "https://example.com/r"}), "required but not set: spec.parameters.gitops.git.ref"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			earlier := func() *fnv1.State {
				return &fnv1.State{Resources: map[string]*fnv1.Resource{
					"earlier": mustResource(t, map[string]any{"apiVersion": "v1", "kind": "ConfigMap"}),
				}}
			}
			rsp := run(t, &fnv1.RunFunctionRequest{Observed: &fnv1.State{Composite: xr(t, tc.spec)}, Desired: earlier()})
			if diff := cmp.Diff([]string{"SEVERITY_FATAL: " + tc.want}, messages(rsp)); diff != "" {
				t.Errorf("results (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(earlier(), rsp.GetDesired(), protocmp.Transform()); diff != "" {
				t.Errorf("desired state (-want +got):\n%s", diff)
			}
		})
	}
}

// What earlier pipeline steps desire is added to, never replaced.
func TestEarlierStepsAreKept(t *testing.T) {
	earlier := map[string]any{"status": map[string]any{"earlier": "kept"}}
	rsp := run(t, &fnv1.RunFunctionRequest{
		Observed: &fnv1.State{Composite: xr(t, map[string]any{"parameters": bareParameters()})},
		Desired: &fnv1.State{
			Composite: mustResource(t, earlier),
			Resources: map[string]*fnv1.Resource{"a-config-map": mustResource(t, map[string]any{"apiVersion": "v1", "kind": "ConfigMap"})},
		},
	})
	if m := messages(rsp); len(m) != 0 {
		t.Fatalf("results: want none, got %q", m)
	}
	if diff := cmp.Diff(append([]string{"a-config-map"}, all...), composedNames(rsp)); diff != "" {
		t.Errorf("composed resources (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(earlier, rsp.GetDesired().GetComposite().GetResource().AsMap()); diff != "" {
		t.Errorf("desired composite resource (-want +got):\n%s", diff)
	}
}

func TestSameResourceTwiceIsAnError(t *testing.T) {
	_, err := compose(&input{parameters: &parameters{}}, []component{network{}, network{}}, nil)
	want := "more than one component builds the resource composite-network-aks"
	if err == nil || err.Error() != want {
		t.Errorf("error: want %q, got %v", want, err)
	}
}
