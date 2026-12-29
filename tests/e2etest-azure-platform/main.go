// Package main generates the E2ETest for Cluster: apply a Cluster, a MySQL SQLInstance in its network and an App that runs in
// the cluster on that database, wait for all three to be Ready, delete everything. The ProviderConfig authenticates through
// Upbound web identity, so the test runs on an Upbound Space.
//
// The output holds the password of the database server's administrator, another one on every run: don't print or save the
// output of a run whose server exists.
package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"

	"k8s.io/utils/ptr"
	"sigs.k8s.io/yaml"

	pkgv1 "dev.upbound.io/models/io/crossplane/pkg/v1"
	metav1 "dev.upbound.io/models/io/k8s/meta/v1"
	metav1alpha1 "dev.upbound.io/models/io/upbound/dev/meta/v1alpha1"
	azurev1beta1 "dev.upbound.io/models/io/upbound/m/azure/v1beta1"
	platformazurev1alpha1 "dev.upbound.io/models/io/upbound/platform/azure/v1alpha1"
	platformv1alpha1 "dev.upbound.io/models/io/upbound/platform/v1alpha1"
	platformrefazurev1alpha1 "dev.upbound.io/models/io/upbound/platformref/azure/v1alpha1"
)

const (
	clusterName    = "platform-ref-azure-e2e"
	databaseName   = "platform-ref-azure-cluster-db-mysql-e2e"
	appName        = "platform-ref-azure-e2e-ghost"
	namespace      = "default"
	region         = "westeurope"
	providerConfig = "default"

	// The password of the database server's administrator, which the test creates.
	passwordSecret    = "mysqlsecret"
	passwordSecretKey = "password"

	// How to connect to the database: the SQLInstance writes it, the App reads it.
	connectionSecret = "platform-ref-azure-e2e-db-conn-mysql"

	// What the id of the Cluster starts with; newClusterID adds the rest. The names of the Azure resources, those of the
	// database included, derive from the id. It differs on every run because the name of a MySQL server has to be unique
	// across Azure: with a fixed id, a server that exists elsewhere, or a name that is still reserved, fails the test.
	// What an aborted run leaves behind is found by this prefix; the resource group of the AKS nodes has MC_ before it.
	clusterIDPrefix = "platform-ref-azure-e2e-"
)

func main() {
	password, err := newPassword()
	if err != nil {
		fmt.Fprintf(os.Stderr, "generating the administrator's password: %v\n", err)
		os.Exit(1)
	}
	clusterID, err := newClusterID()
	if err != nil {
		fmt.Fprintf(os.Stderr, "generating the Cluster's id: %v\n", err)
		os.Exit(1)
	}
	out, err := yaml.Marshal(map[string]any{"items": []metav1alpha1.E2ETest{e2eTest(clusterID, password)}})
	if err != nil {
		fmt.Fprintf(os.Stderr, "encoding YAML: %v\n", err)
		os.Exit(1)
	}
	fmt.Print(string(out))
}

func e2eTest(clusterID, password string) metav1alpha1.E2ETest {
	manifests := []metav1alpha1.E2ETestSpecManifestsItem{
		toMap(cluster(clusterID)),
		toMap(database(clusterID)),
		toMap(app(clusterID)),
	}
	initResources := []metav1alpha1.E2ETestSpecInitResourcesItem{
		toMap(azureProviderFamily()),
	}
	extraResources := []metav1alpha1.E2ETestSpecExtraResourcesItem{
		{
			"apiVersion": "v1",
			"kind":       "Secret",
			"metadata":   map[string]any{"name": passwordSecret, "namespace": namespace},
			"type":       "Opaque",
			"data":       map[string][]byte{passwordSecretKey: []byte(password)},
		},
		toMap(azureProviderConfig()),
	}
	return metav1alpha1.E2ETest{
		APIVersion: ptr.To(metav1alpha1.E2ETestAPIVersionmetaDevUpboundIoV1Alpha1),
		Kind:       ptr.To(metav1alpha1.E2ETestKindE2ETest),
		Metadata:   &metav1.ObjectMeta{Name: ptr.To("azure-platform-e2e")},
		Spec: &metav1alpha1.E2ETestSpec{
			Crossplane: &metav1alpha1.E2ETestSpecCrossplane{
				Version: ptr.To("2.5.0-up.1"),
				State:   ptr.To(metav1alpha1.E2ETestSpecCrossplaneStateRunning),
				AutoUpgrade: &metav1alpha1.E2ETestSpecCrossplaneAutoUpgrade{
					Channel: ptr.To(metav1alpha1.E2ETestSpecCrossplaneAutoUpgradeChannelNone), // stay on Version
				},
			},
			DefaultConditions:     &[]string{"Ready"}, // condition types, never expressions
			Manifests:             &manifests,
			InitResources:         &initResources,
			ExtraResources:        &extraResources,
			SetupTimeoutSeconds:   ptr.To(600),
			TimeoutSeconds:        ptr.To(4500), // an AKS cluster and what runs on it, and a database
			CleanupTimeoutSeconds: ptr.To(600),
			SkipDelete:            ptr.To(false),
		},
	}
}

func cluster(id string) platformrefazurev1alpha1.Cluster {
	return platformrefazurev1alpha1.Cluster{
		APIVersion: ptr.To(platformrefazurev1alpha1.ClusterAPIVersionazurePlatformrefUpboundIoV1Alpha1),
		Kind:       ptr.To(platformrefazurev1alpha1.ClusterKindCluster),
		Metadata:   &metav1.ObjectMeta{Name: ptr.To(clusterName), Namespace: ptr.To(namespace)},
		Spec: &platformrefazurev1alpha1.ClusterSpec{
			Parameters: &platformrefazurev1alpha1.ClusterSpecParameters{
				ID:                 ptr.To(id),
				Region:             ptr.To(region),
				Version:            ptr.To[platformrefazurev1alpha1.ClusterSpecParametersVersion]("1.34"),
				ManagementPolicies: &[]platformrefazurev1alpha1.ClusterSpecParametersManagementPoliciesItem{"*"},
				ProviderConfigName: ptr.To(providerConfig),
				Nodes: &platformrefazurev1alpha1.ClusterSpecParametersNodes{
					Count:        ptr.To(1),
					InstanceType: ptr.To("Standard_B2s"),
				},
				Operators: &platformrefazurev1alpha1.ClusterSpecParametersOperators{
					Flux:       &platformrefazurev1alpha1.ClusterSpecParametersOperatorsFlux{Version: ptr.To("2.10.6")},
					FluxSync:   &platformrefazurev1alpha1.ClusterSpecParametersOperatorsFluxSync{Version: ptr.To("1.7.2")},
					Prometheus: &platformrefazurev1alpha1.ClusterSpecParametersOperatorsPrometheus{Version: ptr.To("52.1.0")},
				},
				Gitops: &platformrefazurev1alpha1.ClusterSpecParametersGitops{
					// Plain Kubernetes objects only: syncing this repo's root would apply Crossplane resources to a cluster
					// without Crossplane, so the Kustomization never becomes Ready (and the Flux release never finishes
					// installing with provider-helm's Helm v4 wait).
					Git: &platformrefazurev1alpha1.ClusterSpecParametersGitopsGit{
						URL:      ptr.To("https://github.com/upbound/configuration-gitops-flux"),
						Path:     ptr.To("./tests/fixtures/flux-sync"),
						Ref:      &platformrefazurev1alpha1.ClusterSpecParametersGitopsGitRef{Name: ptr.To("refs/heads/main")},
						Interval: ptr.To("5m0s"),
						Timeout:  ptr.To("60s"),
					},
				},
			},
		},
	}
}

// database is a MySQL server in the network of the Cluster with this id.
func database(clusterID string) platformazurev1alpha1.SQLInstance {
	return platformazurev1alpha1.SQLInstance{
		APIVersion: ptr.To(platformazurev1alpha1.SQLInstanceAPIVersionazurePlatformUpboundIoV1Alpha1),
		Kind:       ptr.To(platformazurev1alpha1.SQLInstanceKindSQLInstance),
		Metadata:   &metav1.ObjectMeta{Name: ptr.To(databaseName), Namespace: ptr.To(namespace)},
		Spec: &platformazurev1alpha1.SQLInstanceSpec{
			Crossplane: &platformazurev1alpha1.SQLInstanceSpecCrossplane{
				CompositionSelector: &platformazurev1alpha1.SQLInstanceSpecCrossplaneCompositionSelector{
					MatchLabels: &map[string]string{"dbengine": "mysql"},
				},
			},
			Parameters: &platformazurev1alpha1.SQLInstanceSpecParameters{
				Region:    ptr.To(region),
				StorageGB: ptr.To(20), // the least that Azure offers for MySQL
				Version:   ptr.To("8.0.21"),
				PasswordSecretRef: &platformazurev1alpha1.SQLInstanceSpecParametersPasswordSecretRef{
					Name: ptr.To(passwordSecret),
					Key:  ptr.To(passwordSecretKey),
				},
				NetworkRef:         &platformazurev1alpha1.SQLInstanceSpecParametersNetworkRef{ID: ptr.To(clusterID)},
				ManagementPolicies: &[]platformazurev1alpha1.SQLInstanceSpecParametersManagementPoliciesItem{"*"},
				ProviderConfigName: ptr.To(providerConfig),
			},
			WriteConnectionSecretToRef: &platformazurev1alpha1.SQLInstanceSpecWriteConnectionSecretToRef{Name: ptr.To(connectionSecret)},
		},
	}
}

// app is a Ghost blog in the Cluster with this id. Its label keeps the AKS cluster until its Helm release is uninstalled.
func app(clusterID string) platformv1alpha1.App {
	return platformv1alpha1.App{
		APIVersion: ptr.To(platformv1alpha1.AppAPIVersionplatformUpboundIoV1Alpha1),
		Kind:       ptr.To(platformv1alpha1.AppKindApp),
		Metadata: &metav1.ObjectMeta{
			Name:      ptr.To(appName),
			Namespace: ptr.To(namespace),
			Labels:    &map[string]string{"platform.upbound.io/deletion-ordering": "enabled"},
		},
		Spec: &platformv1alpha1.AppSpec{
			Parameters: &platformv1alpha1.AppSpecParameters{
				ProviderConfigName: ptr.To(clusterID), // the Cluster's AKS creates it, named after the id
				Helm: &platformv1alpha1.AppSpecParametersHelm{
					Chart: &platformv1alpha1.AppSpecParametersHelmChart{
						Name:    ptr.To("ghost"),
						Repo:    ptr.To("oci://registry-1.docker.io/bitnamicharts"),
						Version: ptr.To("25.0.4"),
					},
					Wait: ptr.To(false),
				},
				PasswordSecretRef: &platformv1alpha1.AppSpecParametersPasswordSecretRef{
					Name:      ptr.To(connectionSecret),
					Namespace: ptr.To(namespace),
				},
			},
		},
	}
}

// azureProviderFamily is installed before the package: a workaround for the RBAC of the ProviderConfig.
func azureProviderFamily() pkgv1.Provider {
	return pkgv1.Provider{
		APIVersion: ptr.To(pkgv1.ProviderAPIVersionpkgCrossplaneIoV1),
		Kind:       ptr.To(pkgv1.ProviderKindProvider),
		Metadata:   &metav1.ObjectMeta{Name: ptr.To("upbound-provider-family-azure")},
		Spec: &pkgv1.ProviderSpec{
			Package:                     ptr.To("xpkg.upbound.io/upbound/provider-family-azure:v2.8.5"),
			PackagePullPolicy:           ptr.To("IfNotPresent"),
			RevisionActivationPolicy:    ptr.To("Automatic"),
			RevisionHistoryLimit:        ptr.To[int64](1),
			IgnoreCrossplaneConstraints: ptr.To(false),
			SkipDependencyResolution:    ptr.To(false),
		},
	}
}

func azureProviderConfig() azurev1beta1.ProviderConfig {
	return azurev1beta1.ProviderConfig{
		APIVersion: ptr.To(azurev1beta1.ProviderConfigAPIVersionazureMUpboundIoV1Beta1),
		Kind:       ptr.To(azurev1beta1.ProviderConfigKindProviderConfig),
		Metadata:   &metav1.ObjectMeta{Name: ptr.To(providerConfig), Namespace: ptr.To(namespace)},
		Spec: &azurev1beta1.ProviderConfigSpec{
			Credentials: &azurev1beta1.ProviderConfigSpecCredentials{
				Source: ptr.To(azurev1beta1.ProviderConfigSpecCredentialsSourceUpbound),
			},
			ClientID:       ptr.To("bcf40abd-283c-494b-b186-03d6c864be51"),
			TenantID:       ptr.To("b9925bc4-8383-4c37-b9d2-fa456d1bb1c7"),
			SubscriptionID: ptr.To("038f2b7c-3265-43b8-8624-c9ad5da610a8"),
		},
	}
}

// newClusterID generates the id of the Cluster. AKS names the resource group of the nodes MC_<id>-rg_<id>-aks_<region>, and
// Azure allows 80 characters there: with four random ones it has 76.
func newClusterID() (string, error) {
	random := make([]byte, 2)
	if _, err := rand.Read(random); err != nil {
		return "", err
	}
	return clusterIDPrefix + hex.EncodeToString(random), nil
}

// newPassword generates the administrator's password. Azure wants 8 to 128 characters of at least three kinds: the prefix has
// all four, whatever the random part holds.
func newPassword() (string, error) {
	random := make([]byte, 24)
	if _, err := rand.Read(random); err != nil {
		return "", err
	}
	return "Aa1-" + hex.EncodeToString(random), nil
}

func toMap(model any) map[string]any {
	var out map[string]any
	bs, err := json.Marshal(model)
	if err == nil {
		err = json.Unmarshal(bs, &out)
	}
	if err != nil {
		panic(fmt.Sprintf("converting %T: %v", model, err))
	}
	return out
}
