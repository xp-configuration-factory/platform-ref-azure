# Azure Reference Platform

This repository contains a reference Azure Platform Configuration for
[Crossplane](https://crossplane.io/) built with [Upbound DevEx](https://docs.upbound.io/devex/). It's a great starting point for building
internal cloud platforms with Azure and offer a self-service API to your internal
development teams.

This platform offers APIs for setting up fully configured AKS clusters
with secure networking, stateful cloud services (MySQL and PostgreSQL databases) that can securely
connect to the AKS clusters, an Observability Stack, and a GitOps
System. All these components are built using cloud service tools from
the [Official Upbound Family Azure Provider](https://marketplace.upbound.io/providers/upbound/provider-family-azure).
App deployments can securely connect to the infrastructure they need using secrets
distributed directly to the app namespace.

## Architecture

This platform uses **Upbound DevEx** with:
- **Embedded Go Function**: A pipeline-mode composition with an embedded Go function ([functions/cluster](functions/cluster/)) instead of external patch-and-transform
- **Test-Driven Development**: Composition tests ([tests/test-cluster](tests/test-cluster/)) and an e2e test ([tests/e2etest-azure-platform](tests/e2etest-azure-platform/)), written in Go
- **Strong Typing**: Go models, generated from the API schemas, for type-safe resource definitions
- **Modern Workflow**: `up project build`, `up test run`, and `up composition render` commands

## Overview

This reference platform outlines a specialized API for generating an AKS cluster
([Cluster](apis/clusters/definition.yaml)) that composes XRs from these configurations:

* [upbound-configuration-azure-network](https://github.com/upbound/configuration-azure-network)
* [upbound-configuration-azure-aks](https://github.com/upbound/configuration-azure-aks)
* [upbound-configuration-observability-oss](https://github.com/upbound/configuration-observability-oss)
* [upbound-configuration-gitops-flux](https://github.com/upbound/configuration-gitops-flux)

Two more configurations are installed with the platform. The `Cluster` doesn't compose
their XRs; you create them next to it:

* [upbound-configuration-azure-database](https://github.com/upbound/configuration-azure-database): `SQLInstance`, a MySQL or PostgreSQL database
* [upbound-configuration-app](https://github.com/upbound/configuration-app): `App`, an application in the cluster

All of these APIs are namespaced XRs.

```mermaid
graph LR;
    MyApp(App: my-app)---MyCluster(Cluster: my-cluster);
    MyApp---MyDB(SQLInstance: my-db);
    MyDB---MyCluster;
    MyCluster---XRD1(XRD: Cluster);
    MyDB---XRD2(XRD: SQLInstance);
    MyApp---XRD3(XRD: App);
		subgraph Configuration:upbound/platform-ref-azure;
	    XRD1---Composition(Network, AKS, Oss, Flux);
	    XRD2---Composition2(Composition for MySQL);
	    XRD3---Composition3(Composition);
		end
		subgraph Provider:upbound/provider-family-azure
	    Composition---Network.MRs(MRs: ResourceGroup, VirtualNetwork, Subnet);
	    Composition---AKS.MRs(MRs: KubernetesCluster);
	    Composition2---MySQL.MRs(MRs: FlexibleServer, FlexibleDatabase, PrivateDNSZone, PrivateDNSZoneVirtualNetworkLink);
		end
		subgraph Provider:upbound/provider-helm
	    Composition---Helm.MRs(MRs: Release);
	    Composition3---Helm.MRs;
		end
		subgraph Provider:upbound/provider-kubernetes
	    Composition---Kubernetes.MRs(MRs: Object);
	    Composition3---Kubernetes.MRs;
		end

style MyApp color:#000,fill:#D68A82,stroke:#000,stroke-width:2px
style MyCluster color:#000,fill:#D68A82,stroke:#000,stroke-width:2px
style MyDB color:#000,fill:#D68A82,stroke:#000,stroke-width:2px
style Configuration:upbound/platform-ref-azure fill:#f1d16d,opacity:0.3
style Provider:upbound/provider-family-azure fill:#81CABB,opacity:0.3
style Provider:upbound/provider-helm fill:#81CABB,opacity:0.3
style Provider:upbound/provider-kubernetes fill:#81CABB,opacity:0.3
style XRD1 color:#000,fill:#f1d16d,stroke:#000,stroke-width:2px,stroke-dasharray: 5 5
style XRD2 color:#000,fill:#f1d16d,stroke:#000,stroke-width:2px,stroke-dasharray: 5 5
style XRD3 color:#000,fill:#f1d16d,stroke:#000,stroke-width:2px,stroke-dasharray: 5 5
style Composition color:#000,fill:#f1d16d,stroke:#000,stroke-width:2px
style Composition2 color:#000,fill:#f1d16d,stroke:#000,stroke-width:2px
style Composition3 color:#000,fill:#f1d16d,stroke:#000,stroke-width:2px

style Network.MRs color:#000,fill:#81CABB,stroke:#000,stroke-width:2px
style AKS.MRs color:#000,fill:#81CABB,stroke:#000,stroke-width:2px
style MySQL.MRs color:#000,fill:#81CABB,stroke:#000,stroke-width:2px
style Helm.MRs color:#000,fill:#81CABB,stroke:#000,stroke-width:2px
style Kubernetes.MRs color:#000,fill:#81CABB,stroke:#000,stroke-width:2px
```

Learn more about Composite Resources in the [Crossplane
Docs](https://docs.crossplane.io/latest/composition/composite-resources/).

## Quickstart

### Installation

Install this platform from the [Upbound Marketplace](https://marketplace.upbound.io/configurations/upbound/platform-ref-azure/):

```console
up ctp configuration install xpkg.upbound.io/upbound/platform-ref-azure:v2.0.2
```

The Marketplace lists the latest version. This README describes the `main` branch, which can
be ahead of it.

### Development Workflow

This platform uses **Upbound DevEx** for modern development:

```console
# Build the project and compile the embedded Go function
up project build

# Run composition tests
up test run tests/*

# Render the composition with an example
up composition render apis/clusters/composition.yaml examples/cluster-xr.yaml --xrd=apis/clusters/definition.yaml
```

## Using the Platform

The [examples](examples/) create everything in the namespace `default`. If you use another
one, keep the `ProviderConfig`, the `Cluster` and its databases and apps together in it.

A namespace takes one `Cluster`: the names of the resources that a `Cluster` composes are fixed,
so a second one in the same namespace would ask for the same objects.

### Configure the Azure credentials

The Azure resources of a `Cluster`, a `Network` and a `SQLInstance` use the `ProviderConfig` that
their `spec.parameters.providerConfigName` names, `default` if it isn't set. Create it before the
first `Cluster`. The one in the examples takes the credentials from the key `credentials` of the
Secret `azure-creds`:

```console
# azure-credentials.json is a JSON object with the clientId, clientSecret, tenantId and
# subscriptionId of a service principal
kubectl create secret generic azure-creds -n default --from-file=credentials=./azure-credentials.json

kubectl apply -f examples/azure-default-provider.yaml
```

The providers read the Secret from the namespace of the `ProviderConfig`, even if its
`secretRef.namespace` names another one.

### Create a cluster

`spec.parameters.gitops.git` is the Git repository that Flux syncs to the new AKS cluster (`url`,
`ref.name`, `path`). The example names a minimal one; point it at your own. Flux applies the
directory `path`, and the `Cluster` becomes ready only once that has worked. The AKS cluster has no
Crossplane, so the directory must hold plain Kubernetes manifests only.

```console
# Create a cluster with networking, observability, and GitOps
kubectl apply -f examples/cluster-xr.yaml
```

`spec.parameters.id` is what other objects refer to: a database in its `networkRef.id`, an `App` in
its `providerConfigName`. The names of the cluster's Azure resources start with it, and it is the
name of the Helm and the Kubernetes `ProviderConfig` for the AKS cluster. The `Cluster`'s own name
can be a different one.

### Add a database and an application

```console
# Create a MySQL database in the cluster's network; the file also has the Secret with its
# password, change it first
kubectl apply -f examples/mysql-xr.yaml

# Deploy a sample application, Ghost, that uses the MySQL database
kubectl apply -f examples/app-xr.yaml
```

- A `SQLInstance` joins the network whose `id` is in its `spec.parameters.networkRef.id`: that of
  the `Cluster` with this `id`, or of a `Network` that you created yourself. It writes its
  connection details to the Secret that `spec.writeConnectionSecretToRef.name` names, in its
  namespace. Set another name for each `SQLInstance` in a namespace.
- An `App` runs in the `Cluster` whose `id` is its `spec.parameters.providerConfigName`. It takes
  the database's host, user and password from the Secret that
  `spec.parameters.passwordSecretRef.name` names. In the example that is
  `platform-ref-azure-cluster-db-conn-mysql`, the one that `examples/mysql-xr.yaml` sets.
- With the label `platform.upbound.io/deletion-ordering: enabled` on an `App`, its Helm release is
  uninstalled before the AKS cluster is deleted. The label doesn't delete the `App`: delete it
  together with the `Cluster`, whose AKS cluster stays until the release is gone.

The network of a `Cluster` has a database subnet for MySQL only. A PostgreSQL database needs a
`Network` of its own, with a subnet for PostgreSQL and an `id` that no `Cluster` has:

```console
# Create a network with a subnet for PostgreSQL
kubectl apply -f examples/network-xr.yaml

# Create a PostgreSQL database in it; the file also has the Secret with its password, change it first
kubectl apply -f examples/postgres-xr.yaml
```

### Monitor the deployment

```console
# The clusters with their ID, region, Kubernetes version and number of nodes
kubectl get clusters.azure.platformref.upbound.io -n default

# All XRs and managed resources
kubectl get composite,managed -n default
```

### Accessing Your Application

Once your Ghost application is deployed, get the kubeconfig of the AKS cluster. It is in the Secret
`composite-cluster-aks-akscluster` in the namespace of the `Cluster`; the name is the same for every
`Cluster`.

```bash
# Get the kubeconfig from the AKS connection secret
kubectl get secret composite-cluster-aks-akscluster -n default -o jsonpath='{.data.kubeconfig}' | base64 -d > /tmp/aks-kubeconfig

# Use it for the commands below
export KUBECONFIG=/tmp/aks-kubeconfig
```

Then access Ghost using one of these methods:

#### Option 1: Via LoadBalancer (External IP)

```bash
# Check the Ghost service
kubectl get svc -n ghost -l app.kubernetes.io/name=ghost
kubectl get pods -n ghost

# Get the external IP
EXTERNAL_IP=$(kubectl get svc -n ghost -l app.kubernetes.io/name=ghost -o jsonpath='{.items[0].status.loadBalancer.ingress[0].ip}')
echo "Ghost Frontend: http://$EXTERNAL_IP"
echo "Ghost Admin: http://$EXTERNAL_IP/ghost"
```

Then open:
- **Frontend**: `http://<EXTERNAL-IP>` (Your blog)
- **Admin**: `http://<EXTERNAL-IP>/ghost` (Admin interface)

You should see the Ghost admin login screen with "Upbound Rocks!" confirming your deployment:

<p align="center">
  <img src="docs/images/ghost-admin.png" width="500" alt="Ghost Admin Interface showing Upbound Rocks!">
</p>

#### Option 2: Via kubectl port-forward (No external IP needed)

```bash
# Forward Ghost service to local port 8080
kubectl port-forward -n ghost svc/$(kubectl get svc -n ghost -l app.kubernetes.io/name=ghost -o jsonpath='{.items[0].metadata.name}') 8080:80

# Access in browser
open http://localhost:8080          # Frontend
open http://localhost:8080/ghost    # Admin interface
```

**Reset KUBECONFIG** when done, to get back to your control plane:

```bash
unset KUBECONFIG
# or
export KUBECONFIG=~/.kube/config
```

## Development

### Testing

```console
# Run composition tests
up test run tests/*

# Run the end-to-end test on an Upbound Space, with the Azure identity that its ProviderConfig names
up test run tests/* --e2e
```

### Building and Publishing

```console
# Build the project
up project build

# Run it on a local development control plane
up project run --local
```

For publishing to the marketplace, see the [Upbound documentation](https://docs.upbound.io/devex/).

## Next Steps

- Explore the [examples](examples/) directory for usage patterns
- Check out the [Upbound DevEx documentation](https://docs.upbound.io/devex/) for advanced features
- Join the [Crossplane Slack](https://slack.crossplane.io) community