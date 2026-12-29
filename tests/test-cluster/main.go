// Package main generates the composition tests of Cluster.
//
// They pin the identity, the name and the spec of the resources the function composes, and when the Cluster is ready. A field
// nobody expects fails them too.
package main

import (
	"fmt"
	"os"
	"slices"

	"sigs.k8s.io/yaml"

	metav1alpha1 "dev.upbound.io/models/io/upbound/dev/meta/v1alpha1"
)

// The Cluster of every test but the one of the example.
const (
	clusterName = "the-name"
	clusterID   = "the-id"
)

func main() {
	cases := slices.Concat(
		[]testCase{example()},
		parameterCases(),
		operatorsCases(),
		observedCases(),
	)
	tests := make([]metav1alpha1.CompositionTest, 0, len(cases))
	for _, c := range cases {
		tests = append(tests, c.build())
	}
	out, err := yaml.Marshal(map[string]any{"items": tests})
	if err != nil {
		fmt.Fprintf(os.Stderr, "encoding YAML: %v\n", err)
		os.Exit(1)
	}
	fmt.Print(string(out))
}

// example renders the shipped example.
func example() testCase {
	const id = "platform-ref-azure-cluster"
	common := object{
		"managementPolicies": []string{"*"},
		"providerConfigName": "default",
		"region":             "westus",
	}
	git := gitSource("https://github.com/upbound/configuration-gitops-flux", "./tests/fixtures/flux-sync", "5m0s", "60s",
		object{"name": "refs/heads/main"})
	return testCase{
		name:   "test-cluster",
		xrPath: "examples/cluster-xr.yaml",
		expected: append([]object{
			network(id, common),
			aks(id, merge(common, object{"version": "1.34", "nodes": nodes(1, "Standard_B2s")})),
			oss(id, "*", "52.1.0"),
			flux(id, "*", "2.10.6", "1.7.2", git),
		}, usages("default")...),
	}
}

// What a Cluster made by clusterXR composes when it sets no other parameter: the defaults of the XRD.

func defaultCommon() object {
	return object{
		"managementPolicies": []string{"*"},
		"providerConfigName": "default",
		"region":             "northeurope",
	}
}

func defaultResources() []object {
	return append([]object{
		network(clusterID, defaultCommon()),
		aksWithNodes(3, "Standard_B2s"),
		oss(clusterID, "*", "52.1.0"),
		fluxWithVersions("2.10.6", "1.7.2"),
	}, usages("default")...)
}

func aksWithNodes(count int, instanceType string) object {
	return aks(clusterID, merge(defaultCommon(), object{"version": "1.34", "nodes": nodes(count, instanceType)}))
}

func nodes(count int, instanceType string) object {
	return exactly(object{"count": count, "instanceType": instanceType})
}

func fluxWithVersions(fluxVersion, fluxSyncVersion string) object {
	return flux(clusterID, "*", fluxVersion, fluxSyncVersion,
		gitSource("https://example.com/git/repo", "/", "5m0s", "60s", nil))
}

func parameterCases() []testCase {
	otherCommon := object{
		"managementPolicies": []string{"Observe"},
		"providerConfigName": "other",
		"region":             "westeurope",
	}
	return []testCase{
		{
			// Every parameter with a value that is neither a default nor the example's, in another namespace
			name: "test-cluster-every-parameter",
			xr: clusterXR("team-a", merge(otherCommon, object{
				"version": "1.33",
				"nodes":   object{"count": 5, "instanceType": "Standard_D4s_v5"},
				"operators": object{
					"flux":       object{"version": "2.11.0"},
					"fluxSync":   object{"version": "1.8.0"},
					"prometheus": object{"version": "60.2.0"},
				},
				"gitops": object{"git": object{
					"interval": "7m0s",
					"timeout":  "90s",
					"url":      "ssh://git@example.com/fleet",
					"path":     "/clusters/prod",
					"ref":      object{"name": "refs/tags/v1.2.3"},
				}},
			})),
			expected: append([]object{
				network(clusterID, otherCommon),
				aks(clusterID, merge(otherCommon, object{"version": "1.33", "nodes": nodes(5, "Standard_D4s_v5")})),
				oss(clusterID, "Observe", "60.2.0"),
				flux(clusterID, "Observe", "2.11.0", "1.8.0",
					gitSource("ssh://git@example.com/fleet", "/clusters/prod", "7m0s", "90s", object{"name": "refs/tags/v1.2.3"})),
			}, usages("team-a")...),
		},
		{
			// The defaults of the XRD fill in the rest. Nothing is observed, and everything is composed.
			name:     "test-cluster-only-required",
			xr:       clusterXR("default", nil),
			expected: append([]object{cluster(clusterName)}, defaultResources()...),
		},
		{
			name: "test-cluster-empty-values",
			xr: clusterXR("default", object{
				"managementPolicies": []string{},
				"providerConfigName": "",
				"nodes":              object{"count": 0, "instanceType": "Standard_D2s_v5"},
			}),
			expected: []object{
				network(clusterID, defaultCommon()),
				aksWithNodes(1, "Standard_D2s_v5"),
				oss(clusterID, "*", "52.1.0"),
				fluxWithVersions("2.10.6", "1.7.2"),
			},
		},
	}
}

// operatorsCases: the XRD's default for operators applies only to a Cluster that has none. Of a Cluster that names some, the
// Flux gets the same versions as by default for what is missing, and the Oss gets no version.
func operatorsCases() []testCase {
	return []testCase{
		{
			name: "test-cluster-only-prometheus",
			xr:   clusterXR("default", object{"operators": object{"prometheus": object{"version": "60.2.0"}}}),
			expected: []object{
				oss(clusterID, "*", "60.2.0"),
				fluxWithVersions("2.10.6", "1.7.2"),
			},
		},
		{
			name: "test-cluster-only-flux",
			xr:   clusterXR("default", object{"operators": object{"flux": object{"version": "2.11.0"}}}),
			expected: []object{
				ossWithoutVersion(clusterID, "*"),
				fluxWithVersions("2.11.0", "1.7.2"),
			},
		},
		{
			name: "test-cluster-empty-operators",
			xr:   clusterXR("default", object{"operators": object{}}),
			expected: []object{
				ossWithoutVersion(clusterID, "*"),
				fluxWithVersions("2.10.6", "1.7.2"),
			},
		},
	}
}

// observedCases: with everything observed, the same is composed, and the Cluster is ready when its resources are, except for
// the Usage of a labeled Release, which it doesn't wait for. The message counts those it waits for: three by name and three
// more, so none of the six is ready without being observed so.
func observedCases() []testCase {
	var allReady, noLabeledRelease, notReady []object
	for _, r := range defaultResources() {
		allReady = append(allReady, observed(r, "True"))
		if r["metadata"].(object)["name"] == labeledReleaseUsage {
			notReady = append(notReady, observed(r, "True"))
			continue
		}
		noLabeledRelease = append(noLabeledRelease, observed(r, "True"))
		notReady = append(notReady, observed(r, "False"))
	}
	clusterWithStatus := func(status object) object {
		return merge(cluster(clusterName), object{"status": status})
	}
	ready := object{"(conditions[?type == 'Ready'] | [0].status)": "True"}

	return []testCase{
		{
			name:     "test-cluster-all-ready",
			xr:       clusterXR("default", nil),
			observed: allReady,
			expected: append([]object{clusterWithStatus(ready)}, defaultResources()...),
		},
		{
			// No App has the label: its Usage is composed and finds no Release, which leaves it without a condition Ready
			name:     "test-cluster-no-labeled-release",
			xr:       clusterXR("default", nil),
			observed: noLabeledRelease,
			expected: append([]object{clusterWithStatus(ready)}, defaultResources()...),
		},
		{
			name:     "test-cluster-not-ready",
			xr:       clusterXR("default", nil),
			observed: notReady,
			expected: []object{clusterWithStatus(object{
				"(conditions[?type == 'Ready'] | [0].status)":  "False",
				"(conditions[?type == 'Ready'] | [0].message)": "Unready resources: composite-cluster-aks, composite-flux, composite-network-aks, and 3 more",
			})},
		},
	}
}
