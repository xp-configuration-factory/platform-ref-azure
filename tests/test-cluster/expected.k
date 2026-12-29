"""
What the function composes for a Cluster, as plain maps: the expectations of the tests in main.k.

They are maps and not models, because a model adds its own defaults to an expectation without showing them,
and can't carry the expression keys that assert what must be absent.
"""

# The map has these keys and no others. A key in parentheses is an expression that the test evaluates.
only = lambda fields: {str:} -> {str:} {
    fields | {"(sort(keys(@)))" = sorted([key for key in fields])}
}

# The composition resource name is the resource's identity: with another one, Crossplane deletes the resource
# of a running Cluster and creates a new one. It is the same as the name, and both are fixed.
_metadata = lambda name: str -> {str:} {
    {
        name = name
        annotations = {"crossplane.io/composition-resource-name" = name}
        "(annotations.\"crossplane.io/external-name\" == null)" = True
    }
}

network = lambda id: str, parameters: {str:} -> {str:} {
    {
        apiVersion = "azure.platform.upbound.io/v1alpha1"
        kind = "Network"
        metadata = _metadata("composite-network-aks")
        spec.parameters = only({
            id = id
            addressRange = "10.1.0.0/16"
            generalSubnetRange = "10.1.1.0/24"
            databaseSubnets = [only({addressRange = "10.1.2.0/24", serviceType = "mysql"})]
            **parameters
        })
    }
}

aks = lambda id: str, parameters: {str:} -> {str:} {
    {
        apiVersion = "azure.platform.upbound.io/v1alpha1"
        kind = "AKS"
        metadata = {
            labels = {"aks.azure.platform.upbound.io/cluster-id" = id}
            **_metadata("composite-cluster-aks")
        }
        spec.parameters = only({
            id = id
            **parameters
        })
    }
}

oss = lambda id: str, managementPolicies: [str], prometheusVersion: str -> {str:} {
    {
        apiVersion = "observe.platform.upbound.io/v1alpha1"
        kind = "Oss"
        metadata = _metadata("composite-observability-oss")
        spec.parameters = only({
            id = id
            managementPolicies = managementPolicies
            operators = only({prometheus = only({version = prometheusVersion})})
        })
    }
}

# The Oss of a Cluster that names no Prometheus version. It gets none, so that its own API decides.
ossWithoutVersion = lambda id: str, managementPolicies: [str] -> {str:} {
    {
        apiVersion = "observe.platform.upbound.io/v1alpha1"
        kind = "Oss"
        metadata = _metadata("composite-observability-oss")
        spec.parameters = {
            id = id
            managementPolicies = managementPolicies
            "(operators.prometheus.version == null)" = True
        }
    }
}

# Its ProviderConfig is the one that the AKS names after the id, not the Cluster's providerConfigName.
flux = lambda id: str, managementPolicies: [str], fluxVersion: str, fluxSyncVersion: str, git: {str:} -> {str:} {
    {
        apiVersion = "gitops.platform.upbound.io/v1alpha1"
        kind = "Flux"
        metadata = _metadata("composite-flux")
        spec.parameters = only({
            providerConfigName = id
            managementPolicies = managementPolicies
            operators = only({
                flux = only({version = fluxVersion})
                fluxSync = only({version = fluxSyncVersion})
            })
            source = only({git = git})
        })
    }
}

_composed = lambda apiVersion: str, kind: str -> {str:} {
    only({
        apiVersion = apiVersion
        kind = kind
        resourceSelector = only({matchControllerRef = True})
    })
}

# These keep the AKS until its users are deleted, and then repeat a deletion that they refused. The label is on the
# Release of an App that has it. The namespace is the Cluster's: Crossplane puts every composed resource there, whatever
# the function sets.
usages = lambda namespace: str -> [{str:}] {
    _users = {
        "usage-aks-by-flux" = _composed("gitops.platform.upbound.io/v1alpha1", "Flux")
        "usage-aks-by-oss" = _composed("observe.platform.upbound.io/v1alpha1", "Oss")
        "usage-aks-by-arbitrary-labeled-release" = only({
            apiVersion = "helm.m.crossplane.io/v1beta1"
            kind = "Release"
            resourceSelector = only({
                matchLabels = only({"platform.upbound.io/deletion-ordering" = "enabled"})
            })
        })
    }
    [
        {
            apiVersion = "protection.crossplane.io/v1beta1"
            kind = "Usage"
            metadata = {namespace = namespace, **_metadata(usage)}
            spec = only({
                replayDeletion = True
                of = _composed("azure.platform.upbound.io/v1alpha1", "AKS")
                by = user
            })
        }
        for usage, user in _users
    ]
}

# The Cluster itself. Its resourceRefs list everything that is composed, so a resource too many fails here.
cluster = lambda name: str -> {str:} {
    {
        apiVersion = "azure.platformref.upbound.io/v1alpha1"
        kind = "Cluster"
        metadata.name = name
        spec.crossplane.resourceRefs = [
            {apiVersion = "azure.platform.upbound.io/v1alpha1", kind = "AKS", name = "composite-cluster-aks"}
            {apiVersion = "azure.platform.upbound.io/v1alpha1", kind = "Network", name = "composite-network-aks"}
            {apiVersion = "gitops.platform.upbound.io/v1alpha1", kind = "Flux", name = "composite-flux"}
            {apiVersion = "observe.platform.upbound.io/v1alpha1", kind = "Oss", name = "composite-observability-oss"}
            {apiVersion = "protection.crossplane.io/v1beta1", kind = "Usage", name = "usage-aks-by-arbitrary-labeled-release"}
            {apiVersion = "protection.crossplane.io/v1beta1", kind = "Usage", name = "usage-aks-by-flux"}
            {apiVersion = "protection.crossplane.io/v1beta1", kind = "Usage", name = "usage-aks-by-oss"}
        ]
    }
}
