
import models.io.upbound.dev.meta.v1alpha1 as metav1alpha1
import models.io.upbound.platform.azure.v1alpha1 as platformazurev1alpha1
import models.io.upbound.platform.gitops.v1alpha1 as gitopsv1alpha1
import models.io.upbound.platform.observe.v1alpha1 as observev1alpha1
import models.io.crossplane.protection.v1beta1 as protectionv1beta1
import expected

_items = [
    metav1alpha1.CompositionTest{
        metadata.name: "test-cluster"
        spec = {
            assertResources: [
                # Network for Azure networking
                platformazurev1alpha1.Network{
                    metadata.name: "composite-network-aks"
                    spec = {
                        parameters = {
                            id: "platform-ref-azure-cluster"
                            region: "westus"
                            managementPolicies: ["*"]
                            providerConfigName: "default"
                            addressRange: "10.1.0.0/16"
                            generalSubnetRange: "10.1.1.0/24"
                            databaseSubnets: [
                                {
                                    addressRange: "10.1.2.0/24"
                                    serviceType: "mysql"
                                }
                            ]
                        }
                    }
                },
                # AKS for Azure Kubernetes Service
                platformazurev1alpha1.AKS{
                    metadata = {
                        name: "composite-cluster-aks"
                        labels = {
                            "aks.azure.platform.upbound.io/cluster-id": "platform-ref-azure-cluster"
                        }
                    }
                    spec = {
                        parameters = {
                            id: "platform-ref-azure-cluster"
                            region: "westus"
                            managementPolicies: ["*"]
                            providerConfigName: "default"
                            version: "1.34"
                            nodes = {
                                count: 1
                                instanceType: "Standard_B2s"
                            }
                        }
                    }
                },
                # Oss for observability stack
                observev1alpha1.Oss{
                    metadata.name: "composite-observability-oss"
                    spec = {
                        parameters = {
                            managementPolicies: ["*"]
                            id: "platform-ref-azure-cluster"
                            operators = {
                                prometheus = {
                                    version: "52.1.0"
                                }
                            }
                        }
                    }
                },
                # Flux for GitOps
                gitopsv1alpha1.Flux{
                    metadata.name: "composite-flux"
                    spec = {
                        parameters = {
                            managementPolicies: ["*"]
                            providerConfigName: "platform-ref-azure-cluster"
                            operators = {
                                flux = {
                                    version: "2.10.6"
                                }
                                fluxSync = {
                                    version: "1.7.2"
                                }
                            }
                            source = {
                                git = {
                                    url: "https://github.com/upbound/configuration-gitops-flux"
                                    ref = {
                                        name: "refs/heads/main"
                                    }
                                    interval: "5m0s"
                                    timeout: "60s"
                                    path: "./tests/fixtures/flux-sync"
                                }
                            }
                        }
                    }
                },
                # Usage resources for deletion ordering (typed models)
                protectionv1beta1.Usage{
                    metadata = {
                        name: "usage-aks-by-flux"
                        namespace: "default"
                    }
                    spec = {
                        replayDeletion: True
                        by = {
                            apiVersion: "gitops.platform.upbound.io/v1alpha1"
                            kind: "Flux"
                            resourceSelector = {
                                matchControllerRef: True
                            }
                        }
                        of = {
                            apiVersion: "azure.platform.upbound.io/v1alpha1"
                            kind: "AKS"
                            resourceSelector = {
                                matchControllerRef: True
                            }
                        }
                    }
                },
                protectionv1beta1.Usage{
                    metadata = {
                        name: "usage-aks-by-oss"
                        namespace: "default"
                    }
                    spec = {
                        replayDeletion: True
                        by = {
                            apiVersion: "observe.platform.upbound.io/v1alpha1"
                            kind: "Oss"
                            resourceSelector = {
                                matchControllerRef: True
                            }
                        }
                        of = {
                            apiVersion: "azure.platform.upbound.io/v1alpha1"
                            kind: "AKS"
                            resourceSelector = {
                                matchControllerRef: True
                            }
                        }
                    }
                },
                protectionv1beta1.Usage{
                    metadata = {
                        name: "usage-aks-by-arbitrary-labeled-release"
                        namespace: "default"
                    }
                    spec = {
                        replayDeletion: True
                        by = {
                            apiVersion: "helm.m.crossplane.io/v1beta1"
                            kind: "Release"
                            resourceSelector = {
                                matchLabels = {
                                    "platform.upbound.io/deletion-ordering": "enabled"
                                }
                            }
                        }
                        of = {
                            apiVersion: "azure.platform.upbound.io/v1alpha1"
                            kind: "AKS"
                            resourceSelector = {
                                matchControllerRef: True
                            }
                        }
                    }
                }
            ]
            compositionPath: "apis/clusters/composition.yaml"
            xrPath: "examples/cluster-xr.yaml"
            xrdPath: "apis/clusters/definition.yaml"
            timeoutSeconds: 120
            validate: False
        }
    }
]

# The tests below set what the example doesn't. Their expectations are in expected.k. The name of each Cluster differs
# from its id.

_name = "the-name"
_id = "the-id"

# A Cluster with the parameters that the XRD requires and those given.
_xr = lambda namespace: str, parameters: {str:} -> {str:} {
    {
        apiVersion = "azure.platformref.upbound.io/v1alpha1"
        kind = "Cluster"
        metadata = {name = _name, namespace = namespace}
        spec.parameters = {
            id = _id
            region = "northeurope"
            nodes.count = 3
            gitops.git = {url = "https://example.com/git/repo", ref = {}}
            **parameters
        }
    }
}

_test = lambda name: str, xr: {str:}, observed: [{str:}], assertions: [{str:}] -> any {
    metav1alpha1.CompositionTest{
        metadata.name: "test-cluster-" + name
        spec = {
            assertResources: assertions
            observedResources: observed
            compositionPath: "apis/clusters/composition.yaml"
            xr: xr
            xrdPath: "apis/clusters/definition.yaml"
            timeoutSeconds: 120
            validate: False
        }
    }
}

# What the Network and the AKS of such a Cluster get when it sets no other parameter.
_defaultCommon = {
    managementPolicies = ["*"]
    providerConfigName = "default"
    region = "northeurope"
}

_aksWithNodes = lambda count: int, instanceType: str -> {str:} {
    expected.aks(_id, {
        version = "1.34"
        nodes = expected.only({count = count, instanceType = instanceType})
        **_defaultCommon
    })
}

_defaultGit = expected.only({
    interval = "5m0s"
    timeout = "60s"
    path = "/"
    url = "https://example.com/git/repo"
    ref = expected.only({})
})

_fluxWithVersions = lambda fluxVersion: str, fluxSyncVersion: str -> {str:} {
    expected.flux(_id, ["*"], fluxVersion, fluxSyncVersion, _defaultGit)
}

_defaultResources = [
    expected.network(_id, _defaultCommon)
    _aksWithNodes(3, "Standard_B2s")
    expected.oss(_id, ["*"], "52.1.0")
    _fluxWithVersions("2.10.6", "1.7.2")
] + expected.usages("default")

# Every parameter with a value that is neither a default nor the example's, in another namespace.
_otherCommon = {
    managementPolicies = ["Observe"]
    providerConfigName = "other"
    region = "westeurope"
}

_parameterTests = [
    _test("every-parameter", _xr("team-a", {
        version = "1.33"
        nodes = {count = 5, instanceType = "Standard_D4s_v5"}
        operators = {
            flux.version = "2.11.0"
            fluxSync.version = "1.8.0"
            prometheus.version = "60.2.0"
        }
        gitops.git = {
            interval = "7m0s"
            timeout = "90s"
            url = "ssh://git@example.com/fleet"
            path = "/clusters/prod"
            ref.name = "refs/tags/v1.2.3"
        }
        **_otherCommon
    }), [], [
        expected.network(_id, _otherCommon)
        expected.aks(_id, {
            version = "1.33"
            nodes = expected.only({count = 5, instanceType = "Standard_D4s_v5"})
            **_otherCommon
        })
        expected.oss(_id, ["Observe"], "60.2.0")
        expected.flux(_id, ["Observe"], "2.11.0", "1.8.0", expected.only({
            interval = "7m0s"
            timeout = "90s"
            url = "ssh://git@example.com/fleet"
            path = "/clusters/prod"
            ref = expected.only({name = "refs/tags/v1.2.3"})
        }))
    ] + expected.usages("team-a"))
    # The defaults of the XRD fill in the rest. Nothing is observed, and everything is composed.
    _test("only-required", _xr("default", {}), [], [expected.cluster(_name)] + _defaultResources)
    _test("empty-values", _xr("default", {
        managementPolicies = []
        providerConfigName = ""
        nodes = {count = 0, instanceType = "Standard_D2s_v5"}
    }), [], [
        expected.network(_id, _defaultCommon)
        _aksWithNodes(1, "Standard_D2s_v5")
        expected.oss(_id, ["*"], "52.1.0")
        _fluxWithVersions("2.10.6", "1.7.2")
    ])
]

# The XRD's default for operators applies only to a Cluster that has none. Of a Cluster that names some, the Flux gets
# the same versions as by default for what is missing, and the Oss gets no version.
_operatorsTests = [
    _test("only-prometheus", _xr("default", {operators.prometheus.version = "60.2.0"}), [], [
        expected.oss(_id, ["*"], "60.2.0")
        _fluxWithVersions("2.10.6", "1.7.2")
    ])
    _test("only-flux", _xr("default", {operators.flux.version = "2.11.0"}), [], [
        expected.ossWithoutVersion(_id, ["*"])
        _fluxWithVersions("2.11.0", "1.7.2")
    ])
    _test("empty-operators", _xr("default", {operators = {}}), [], [
        expected.ossWithoutVersion(_id, ["*"])
        _fluxWithVersions("2.10.6", "1.7.2")
    ])
]

# An observed resource. It counts only with the name, the namespace and the composition resource name.
_observed = lambda resource: {str:}, ready: str -> {str:} {
    {
        apiVersion = resource.apiVersion
        kind = resource.kind
        metadata = {
            name = resource.metadata.name
            namespace = "default"
            annotations = {"crossplane.io/composition-resource-name" = resource.metadata.name}
        }
        status.conditions = [
            {type = "Synced", status = "True", reason = "ReconcileSuccess", lastTransitionTime = "2025-08-13T22:30:00Z"}
            {type = "Ready", status = ready, reason = "Test", lastTransitionTime = "2025-08-13T22:30:00Z"}
        ]
    }
}

# With everything observed, the same is composed, and the Cluster is ready when its resources are, except for the Usage
# of a labeled Release, which it doesn't wait for. The message counts those it waits for: three by name and three more,
# so none of the six is ready without being observed so.
_labeledRelease = "usage-aks-by-arbitrary-labeled-release"

_observedTests = [
    _test("all-ready", _xr("default", {}), [_observed(r, "True") for r in _defaultResources], [
        expected.cluster(_name) | {
            status = {"(conditions[?type == 'Ready'] | [0].status)" = "True"}
        }
    ] + _defaultResources)
    # No App has the label: its Usage is composed and finds no Release, which leaves it without a condition Ready.
    _test("no-labeled-release", _xr("default", {}), [
        _observed(r, "True") for r in _defaultResources if r.metadata.name != _labeledRelease
    ], [
        expected.cluster(_name) | {
            status = {"(conditions[?type == 'Ready'] | [0].status)" = "True"}
        }
    ] + _defaultResources)
    _test("not-ready", _xr("default", {}), [
        _observed(r, "True" if r.metadata.name == _labeledRelease else "False") for r in _defaultResources
    ], [
        expected.cluster(_name) | {
            status = {
                "(conditions[?type == 'Ready'] | [0].status)" = "False"
                "(conditions[?type == 'Ready'] | [0].message)" = "Unready resources: composite-cluster-aks, composite-flux, composite-network-aks, and 3 more"
            }
        }
    ])
]

items = _items + _parameterTests + _operatorsTests + _observedTests
