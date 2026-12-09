package frmwrk

import (
	"context"
	"os"
	"strconv"

	. "github.com/onsi/ginkgo/v2" //nolint:staticcheck
	ginkgotypes "github.com/onsi/ginkgo/v2/types"
	. "github.com/onsi/gomega" //nolint:staticcheck

	"sigs.k8s.io/cluster-api/test/framework"
)

func createE2ECluster(ctx context.Context, e2eCtx *E2EContext, cfg ClusterConfig) *E2ECluster {
	ec := e2eCtx.NewE2ECluster(cfg)

	ec.SetupControlPlaneIP(ctx)
	ec.SetupNamespace(ctx)
	ec.GenerateAndApplyClusterTemplate(ctx)

	DeferCleanup(func() {
		ec.Dump(context.Background())
	})

	By("Wait for cluster")
	framework.DiscoveryAndWaitForCluster(ctx, framework.DiscoveryAndWaitForClusterInput{
		Getter:    e2eCtx.Environment.Bootstrap.GetClient(),
		Namespace: ec.Refs.Cluster.Namespace,
		Name:      ec.Refs.Cluster.Name,
	}, e2eCtx.E2EConfig.GetIntervals("default", "wait-cluster")...)

	controlPlane := framework.GetKubeadmControlPlaneByCluster(ctx, framework.GetKubeadmControlPlaneByClusterInput{
		Lister:      e2eCtx.Environment.Bootstrap.GetClient(),
		ClusterName: ec.Refs.Cluster.Name,
		Namespace:   ec.Refs.Cluster.Namespace,
	})
	Expect(controlPlane).To(Not(BeNil()))

	By("Wait for kubeadm control plane")
	framework.DiscoveryAndWaitForControlPlaneInitialized(ctx, framework.DiscoveryAndWaitForControlPlaneInitializedInput{
		Lister:  e2eCtx.Environment.Bootstrap.GetClient(),
		Cluster: ec.Refs.Cluster,
	}, e2eCtx.E2EConfig.GetIntervals("default", "wait-control-plane")...)

	framework.WaitForClusterToProvision(ctx, framework.WaitForClusterToProvisionInput{
		Cluster: ec.Refs.Cluster,
		Getter:  e2eCtx.Environment.Bootstrap.GetClient(),
	}, e2eCtx.E2EConfig.GetIntervals("default", "wait-cluster-provisioned")...)

	framework.WaitForOneKubeadmControlPlaneMachineToExist(ctx, framework.WaitForOneKubeadmControlPlaneMachineToExistInput{
		Lister:       e2eCtx.Environment.Bootstrap.GetClient(),
		Cluster:      ec.Refs.Cluster,
		ControlPlane: controlPlane,
	}, e2eCtx.E2EConfig.GetIntervals("default", "wait-control-plane-machine")...)

	framework.WaitForControlPlaneAndMachinesReady(ctx, framework.WaitForControlPlaneAndMachinesReadyInput{
		Cluster:      ec.Refs.Cluster,
		GetLister:    e2eCtx.Environment.Bootstrap.GetClient(),
		ControlPlane: controlPlane,
	}, e2eCtx.E2EConfig.GetIntervals("default", "wait-control-plane-and-machines-ready")...)

	return ec
}

// teardownE2ECluster deletes the e2e cluster and its metal-stack resources. It is meant to be called in an AfterAll,
// such that resources are also freed when a spec failed and following specs can still find enough capacity.
// The teardown can be skipped through the ginkgo label filter (e.g. "!teardown") or, on failures only,
// with E2E_ERROR_FAST=true in order to keep the cluster for investigation.
func teardownE2ECluster(ec *E2ECluster, labels ...string) {
	if ec == nil {
		return
	}

	// within an AfterAll, the current spec is the last one that ran in the ordered container,
	// which is the failed one if any (following specs are skipped)
	if CurrentSpecReport().Failed() && errorFast() {
		By("Skipping teardown of cluster " + ec.ClusterName + " for investigation (E2E_ERROR_FAST=true)")
		return
	}

	filter, err := ginkgotypes.ParseLabelFilter(GinkgoLabelFilter())
	Expect(err).ToNot(HaveOccurred(), "failed to parse ginkgo label filter")

	if !filter(append(labels, "teardown")) {
		By("Skipping teardown of cluster " + ec.ClusterName + " because of label filter")
		return
	}

	By("Teardown cluster " + ec.ClusterName)
	ec.Teardown(context.Background())
}

// errorFast returns true if clusters of failed specs should be kept for investigation.
// In this case, the suite is aborted on the first failure, such that no further clusters are created.
func errorFast() bool {
	val, ok := os.LookupEnv("E2E_ERROR_FAST")
	if !ok || val == "" {
		return false
	}

	keep, err := strconv.ParseBool(val)
	Expect(err).ToNot(HaveOccurred(), "E2E_ERROR_FAST must be a boolean")

	return keep
}
