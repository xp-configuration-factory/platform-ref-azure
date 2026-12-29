package main

import (
	"fmt"
	"maps"
	"slices"
)

const (
	clusterAPIVersion    = "azure.platformref.upbound.io/v1alpha1"
	azureAPIVersion      = "azure.platform.upbound.io/v1alpha1"
	observeAPIVersion    = "observe.platform.upbound.io/v1alpha1"
	gitopsAPIVersion     = "gitops.platform.upbound.io/v1alpha1"
	protectionAPIVersion = "protection.crossplane.io/v1beta1"

	resourceNameAnnotation = "crossplane.io/composition-resource-name"
	externalNameAnnotation = "crossplane.io/external-name"

	labeledReleaseUsage = "usage-aks-by-arbitrary-labeled-release"

	// exactKeys lists every key an object has. A key in parentheses is an expression that the test evaluates.
	exactKeys = "(sort(keys(@)))"
)

// An object is a resource, or a part of one, as a plain map: unlike the typed models it can carry an expression key.
type object = map[string]any

// exactly expects these fields and no others.
func exactly(fields object) object {
	// An empty list for no fields: a nil one would be written as null, which no list of keys equals.
	keys := slices.AppendSeq([]string{}, maps.Keys(fields))
	slices.Sort(keys)
	return merge(fields, object{exactKeys: keys})
}

// merge returns the fields of all objects. For a field in more than one, the last one's value is used.
func merge(objects ...object) object {
	out := object{}
	for _, o := range objects {
		maps.Copy(out, o)
	}
	return out
}

// metadata is that of a resource without an external name. The composition resource name is the resource's identity: with
// another one, Crossplane deletes the resource of a running Cluster and creates a new one. It is the same as the name, and both
// are fixed. The expression stands beside the annotations: inside them it would turn off the match on the composition resource
// name.
func metadata(name string) object {
	return object{
		"name":        name,
		"annotations": object{resourceNameAnnotation: name},
		fmt.Sprintf("(annotations.%q == null)", externalNameAnnotation): true,
	}
}

// The four composed XRs. Their parameters are those given, those that are the same for every Cluster or come from its id, and no
// others.

func network(id string, parameters object) object {
	return object{
		"apiVersion": azureAPIVersion,
		"kind":       "Network",
		"metadata":   metadata("composite-network-aks"),
		"spec": object{"parameters": exactly(merge(object{
			"id":                 id,
			"addressRange":       "10.1.0.0/16",
			"generalSubnetRange": "10.1.1.0/24",
			"databaseSubnets":    []object{exactly(object{"addressRange": "10.1.2.0/24", "serviceType": "mysql"})},
		}, parameters))},
	}
}

func aks(id string, parameters object) object {
	return object{
		"apiVersion": azureAPIVersion,
		"kind":       "AKS",
		"metadata": merge(metadata("composite-cluster-aks"), object{
			"labels": object{"aks.azure.platform.upbound.io/cluster-id": id},
		}),
		"spec": object{"parameters": exactly(merge(object{"id": id}, parameters))},
	}
}

func oss(id, managementPolicy, prometheusVersion string) object {
	return ossWithParameters(exactly(object{
		"id":                 id,
		"managementPolicies": []string{managementPolicy},
		"operators":          exactly(object{"prometheus": operator(prometheusVersion)}),
	}))
}

// ossWithoutVersion is the Oss of a Cluster that names no Prometheus version. It gets none, so that its own API decides.
func ossWithoutVersion(id, managementPolicy string) object {
	return ossWithParameters(object{
		"id":                                     id,
		"managementPolicies":                     []string{managementPolicy},
		"(operators.prometheus.version == null)": true,
	})
}

func ossWithParameters(parameters object) object {
	return object{
		"apiVersion": observeAPIVersion,
		"kind":       "Oss",
		"metadata":   metadata("composite-observability-oss"),
		"spec":       object{"parameters": parameters},
	}
}

// flux has the ProviderConfig that the AKS names after the id, not the Cluster's providerConfigName.
func flux(id, managementPolicy, fluxVersion, fluxSyncVersion string, git object) object {
	return object{
		"apiVersion": gitopsAPIVersion,
		"kind":       "Flux",
		"metadata":   metadata("composite-flux"),
		"spec": object{"parameters": exactly(object{
			"providerConfigName": id,
			"managementPolicies": []string{managementPolicy},
			"operators": exactly(object{
				"flux":     operator(fluxVersion),
				"fluxSync": operator(fluxSyncVersion),
			}),
			"source": exactly(object{"git": git}),
		})},
	}
}

func operator(version string) object {
	return exactly(object{"version": version})
}

// gitSource is what a Flux syncs, from the reference given.
func gitSource(url, path, interval, timeout string, ref object) object {
	return exactly(object{
		"url":      url,
		"path":     path,
		"interval": interval,
		"timeout":  timeout,
		"ref":      exactly(ref),
	})
}

// usages keep the AKS until its users are deleted, and then repeat a deletion that they refused. The label is on the Release of
// an App that has it. The namespace is the Cluster's: Crossplane puts every composed resource there, whatever the function sets.
func usages(namespace string) []object {
	composed := func(apiVersion, kind string) object {
		return exactly(object{
			"apiVersion":       apiVersion,
			"kind":             kind,
			"resourceSelector": exactly(object{"matchControllerRef": true}),
		})
	}
	usage := func(name string, by object) object {
		return object{
			"apiVersion": protectionAPIVersion,
			"kind":       "Usage",
			"metadata":   merge(metadata(name), object{"namespace": namespace}),
			"spec": exactly(object{
				"replayDeletion": true,
				"of":             composed(azureAPIVersion, "AKS"),
				"by":             by,
			}),
		}
	}
	return []object{
		usage("usage-aks-by-flux", composed(gitopsAPIVersion, "Flux")),
		usage("usage-aks-by-oss", composed(observeAPIVersion, "Oss")),
		usage(labeledReleaseUsage, exactly(object{
			"apiVersion": "helm.m.crossplane.io/v1beta1",
			"kind":       "Release",
			"resourceSelector": exactly(object{
				"matchLabels": exactly(object{"platform.upbound.io/deletion-ordering": "enabled"}),
			}),
		})),
	}
}

// cluster is the Cluster itself. Its resourceRefs list everything that is composed, so a resource too many fails here.
func cluster(name string) object {
	ref := func(apiVersion, kind, name string) object {
		return object{"apiVersion": apiVersion, "kind": kind, "name": name}
	}
	return object{
		"apiVersion": clusterAPIVersion,
		"kind":       "Cluster",
		"metadata":   object{"name": name},
		"spec": object{"crossplane": object{"resourceRefs": []object{
			// In the order in which Crossplane writes them
			ref(azureAPIVersion, "AKS", "composite-cluster-aks"),
			ref(azureAPIVersion, "Network", "composite-network-aks"),
			ref(gitopsAPIVersion, "Flux", "composite-flux"),
			ref(observeAPIVersion, "Oss", "composite-observability-oss"),
			ref(protectionAPIVersion, "Usage", labeledReleaseUsage),
			ref(protectionAPIVersion, "Usage", "usage-aks-by-flux"),
			ref(protectionAPIVersion, "Usage", "usage-aks-by-oss"),
		}}},
	}
}
