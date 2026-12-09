package v1

import (
	agentstoragev1 "github.com/loft-sh/agentapi/v5/pkg/apis/loft/storage/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const (
	// SlurmTemplateResolved is set once the SlurmTemplate has been resolved into status.slurm.
	SlurmTemplateResolved agentstoragev1.ConditionType = "TemplateResolved"

	// SlurmTemplateSynced is set once status.slurm matches the latest template version.
	SlurmTemplateSynced agentstoragev1.ConditionType = "TemplateSynced"

	// SlurmVirtualClusterReady is set once the backing tenant cluster instance is ready.
	SlurmVirtualClusterReady agentstoragev1.ConditionType = "VirtualClusterReady"

	// SlurmStackDeployed mirrors the Ready condition of the internal StackInstance.
	SlurmStackDeployed agentstoragev1.ConditionType = "SlurmStackDeployed"

	// SlurmReady is set by the agent once slurmctld, slurmrestd, the login pods and, with
	// accounting, slurmdbd in the tenant cluster are ready.
	SlurmReady agentstoragev1.ConditionType = "SlurmReady"

	// SlurmUsersSynced is set by the agent once the users Secret in the tenant cluster matches the
	// members of the cluster. It never affects Ready.
	SlurmUsersSynced agentstoragev1.ConditionType = "UsersSynced"

	// SlurmNodeSetsReady is True once every SlurmNodeSet of the cluster is Ready. Advisory, it never
	// affects Ready.
	SlurmNodeSetsReady agentstoragev1.ConditionType = "NodeSetsReady"

	// SlurmNodesHealthy is set by the agent: False while any Slurm node of the cluster is drained or
	// down. Advisory, it never affects Ready.
	SlurmNodesHealthy agentstoragev1.ConditionType = "NodesHealthy"

	// SlurmClusterFound is set on a SlurmNodeSet or SlurmPartition once its SlurmCluster exists.
	SlurmClusterFound agentstoragev1.ConditionType = "ClusterFound"

	// SlurmValid is set on a SlurmNodeSet or SlurmPartition once it is valid alone and against its siblings.
	SlurmValid agentstoragev1.ConditionType = "Valid"

	// SlurmGPUsResolved is set on a SlurmNodeSet once its GPU count per node is known.
	SlurmGPUsResolved agentstoragev1.ConditionType = "GPUsResolved"

	// SlurmNodePoolReady is set on a pool-backed SlurmNodeSet once its NodePool has all its nodes.
	SlurmNodePoolReady agentstoragev1.ConditionType = "NodePoolReady"

	// SlurmRendered is set on a SlurmNodeSet once the deployed stack carries its current values.
	SlurmRendered agentstoragev1.ConditionType = "Rendered"

	// SlurmNodesReady is set on a SlurmNodeSet by the agent once its slurmd pods are ready.
	SlurmNodesReady agentstoragev1.ConditionType = "NodesReady"
)

// Condition reasons of SlurmCluster, SlurmNodeSet and SlurmPartition.
const (
	SlurmReasonErrorApplyingChanges    = "ErrorApplyingChanges"
	SlurmReasonKubernetesChangePending = "KubernetesChangePending"

	SlurmReasonVirtualClusterNotReady         = "VirtualClusterNotReady"
	SlurmReasonNoHostingAgent                 = "NoHostingAgent"
	SlurmReasonVirtualClusterTemplateNotFound = "VirtualClusterTemplateNotFound"
	SlurmReasonVirtualClusterCreateFailed     = "VirtualClusterCreateFailed"
	SlurmReasonQuotaExceeded                  = "QuotaExceeded"
	SlurmReasonVirtualClusterDeleted          = "VirtualClusterDeleted"

	SlurmReasonWaitingForKubeDNS = "WaitingForKubeDNS"
	SlurmReasonStackDeploying    = "StackDeploying"
	SlurmReasonStackFailed       = "StackFailed"
	SlurmReasonLicenseMissing    = "LicenseMissing"

	SlurmReasonSleeping                 = "Sleeping"
	SlurmReasonTenantNotReady           = "TenantNotReady"
	SlurmReasonTenantClusterUnreachable = "TenantClusterUnreachable"
	SlurmReasonStackNotDeployed         = "StackNotDeployed"
	SlurmReasonControllerNotReady       = "ControllerNotReady"
	SlurmReasonRestapiNotReady          = "RestapiNotReady"
	SlurmReasonLoginNotReady            = "LoginNotReady"
	SlurmReasonAccountingNotReady       = "AccountingNotReady"

	SlurmReasonSynced             = "Synced"
	SlurmReasonSyncFailed         = "SyncFailed"
	SlurmReasonMembersUnavailable = "MembersUnavailable"
	SlurmReasonClusterUnreachable = "ClusterUnreachable"

	SlurmReasonNodeSetsNotReady = "NodeSetsNotReady"
	SlurmReasonNodesUnhealthy   = "NodesUnhealthy"

	SlurmReasonClusterNotFound = "ClusterNotFound"
	SlurmReasonClusterDeleting = "ClusterDeleting"

	SlurmReasonInvalid             = "Invalid"
	SlurmReasonConflict            = "Conflict"
	SlurmReasonTemplateNotResolved = "TemplateNotResolved"
	SlurmReasonMissingNodeSets     = "MissingNodeSets"

	SlurmReasonNoNodeTypes     = "NoNodeTypes"
	SlurmReasonInvalidGPUs     = "InvalidGPUs"
	SlurmReasonNoMatchingNodes = "NoMatchingNodes"

	SlurmReasonNodePoolNameConflict = "NodePoolNameConflict"
	SlurmReasonNodePoolInvalid      = "NodePoolInvalid"
	SlurmReasonNodePoolNotReady     = "NodePoolNotReady"

	SlurmReasonRenderPending   = "RenderPending"
	SlurmReasonNotRendered     = "NotRendered"
	SlurmReasonDeletionBlocked = "DeletionBlocked"

	SlurmReasonNodesNotReady   = "NodesNotReady"
	SlurmReasonNodeSetNotFound = "NodeSetNotFound"
)

// SlurmClusterConditions are the conditions Ready of a SlurmCluster summarizes, in priority order.
var SlurmClusterConditions = []agentstoragev1.ConditionType{
	SlurmTemplateResolved,
	SlurmVirtualClusterReady,
	SlurmStackDeployed,
	SlurmReady,
}

// SlurmClusterAgentConditions are the SlurmCluster conditions only the agent writes.
var SlurmClusterAgentConditions = []agentstoragev1.ConditionType{
	SlurmReady,
	SlurmUsersSynced,
	SlurmNodesHealthy,
}

// SlurmNodeSetConditions are the conditions Ready of a SlurmNodeSet summarizes, in priority order.
var SlurmNodeSetConditions = []agentstoragev1.ConditionType{
	SlurmClusterFound,
	SlurmValid,
	SlurmGPUsResolved,
	SlurmNodePoolReady,
	SlurmRendered,
	SlurmNodesReady,
}

// SlurmNodeSetAgentConditions are the SlurmNodeSet conditions only the agent writes.
var SlurmNodeSetAgentConditions = []agentstoragev1.ConditionType{
	SlurmNodesReady,
}

// SlurmPartitionConditions are the conditions Ready of a SlurmPartition summarizes, in priority order.
var SlurmPartitionConditions = []agentstoragev1.ConditionType{
	SlurmClusterFound,
	SlurmValid,
}

// +genclient
// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object
// +kubebuilder:subresource:status

// SlurmCluster is a Slurm cluster built from a SlurmTemplate and the SlurmNodeSet and
// SlurmPartition objects that reference it.
// +k8s:openapi-gen=true
type SlurmCluster struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   SlurmClusterSpec   `json:"spec,omitempty"`
	Status SlurmClusterStatus `json:"status,omitempty"`
}

func (a *SlurmCluster) GetConditions() agentstoragev1.Conditions {
	return a.Status.Conditions
}

func (a *SlurmCluster) SetConditions(conditions agentstoragev1.Conditions) {
	a.Status.Conditions = conditions
}

func (a *SlurmCluster) GetOwner() *UserOrTeam {
	return a.Spec.Owner
}

func (a *SlurmCluster) SetOwner(userOrTeam *UserOrTeam) {
	a.Spec.Owner = userOrTeam
}

func (a *SlurmCluster) GetAccess() []Access {
	return a.Spec.Access
}

func (a *SlurmCluster) SetAccess(access []Access) {
	a.Spec.Access = access
}

type SlurmClusterSpec struct {
	// DisplayName is the name that should be displayed in the UI
	// +optional
	DisplayName string `json:"displayName,omitempty"`

	// Description describes a slurm cluster
	// +optional
	Description string `json:"description,omitempty"`

	// Owner holds the owner of this object
	// +optional
	Owner *UserOrTeam `json:"owner,omitempty"`

	// Access grants users and teams rights on the slurm cluster; create on the ssh subresource lets them log in.
	// Users ["*"] means every user the tenant can see. SSH goes to the owner, Project Admins and these grantees.
	// +optional
	Access []Access `json:"access,omitempty"`

	// TemplateRef holds the slurm template reference
	// +optional
	TemplateRef *TemplateRef `json:"templateRef,omitempty"`

	// SlurmConf sets allowlisted cluster-level slurm.conf keys, key by key over the template's
	// defaults.slurmConf.
	// +optional
	SlurmConf map[string]string `json:"slurmConf,omitempty"`
}

type SlurmClusterStatus struct {
	// Phase describes the current phase the slurm cluster is in
	// +optional
	Phase InstancePhase `json:"phase,omitempty"`

	// Reason describes the reason in machine-readable form why the cluster is in the current phase
	// +optional
	Reason string `json:"reason,omitempty"`

	// Message describes the reason in human-readable form why the cluster is in the current phase
	// +optional
	Message string `json:"message,omitempty"`

	// Conditions holds several conditions the slurm cluster might be in
	// +optional
	Conditions agentstoragev1.Conditions `json:"conditions,omitempty"`

	// Slurm is the resolved template definition, without the SlurmNodeSets and SlurmPartitions.
	// +optional
	Slurm *SlurmTemplateDefinition `json:"slurm,omitempty"`

	// SlurmVersion is the Slurm version of the resolved template.
	// +optional
	SlurmVersion string `json:"slurmVersion,omitempty"`

	// TemplateVersion is the SlurmTemplate version of the last Slurm stack that deployed. It moves
	// once the stack rendered from that version is ready. Empty for a template without versions.
	// +optional
	TemplateVersion string `json:"templateVersion,omitempty"`

	// ClusterName is the Slurm ClusterName, set once on first reconcile and never changed.
	// +optional
	ClusterName string `json:"clusterName,omitempty"`

	// VirtualClusterTemplate is the VirtualClusterTemplate the tenant cluster was created from.
	// +optional
	VirtualClusterTemplate *SlurmVirtualClusterTemplateStatus `json:"virtualClusterTemplate,omitempty"`

	// VirtualClusterInstanceRef is the tenant cluster instance backing this slurm cluster.
	// +optional
	VirtualClusterInstanceRef *SlurmVirtualClusterInstanceRef `json:"virtualClusterInstanceRef,omitempty"`

	// StackInstanceRef is the name of the internal stack instance deploying the
	// slurm-operator and slurm charts.
	// +optional
	StackInstanceRef string `json:"stackInstanceRef,omitempty"`

	// HostingCluster is the control plane cluster that hosts the tenant cluster.
	// +optional
	HostingCluster string `json:"hostingCluster,omitempty"`

	// KubeDNSIP is the ClusterIP of kube-system/kube-dns in the tenant cluster, the nameserver of the
	// Slurm worker and login pods. Written by the agent.
	// +optional
	KubeDNSIP string `json:"kubeDNSIP,omitempty"`

	// LoginAddress is where users reach the login node with ssh. Written by the agent.
	// +optional
	LoginAddress *SlurmLoginAddress `json:"loginAddress,omitempty"`

	// NodeSets mirror the SlurmNodeSets of the cluster, sorted by name.
	// +optional
	NodeSets []SlurmClusterNodeSetStatus `json:"nodeSets,omitempty"`

	// Partitions are the partitions rendered into slurm.conf, sorted by name.
	// +optional
	Partitions []SlurmClusterPartitionStatus `json:"partitions,omitempty"`

	// IgnoreReconciliation tells the controller to ignore reconciliation for this cluster.
	// +optional
	IgnoreReconciliation bool `json:"ignoreReconciliation,omitempty"`
}

// SlurmLoginAddress is a host and port to ssh to.
type SlurmLoginAddress struct {
	// Host is an IP address or DNS name.
	Host string `json:"host"`

	// Port is the TCP port, always set.
	Port int32 `json:"port"`
}

// SlurmClusterNodeSetStatus is one SlurmNodeSet of a cluster.
type SlurmClusterNodeSetStatus struct {
	// Name is the Slurm name of the NodeSet.
	Name string `json:"name"`

	// Object is the name of the SlurmNodeSet object.
	Object string `json:"object"`

	// Ready is true once the SlurmNodeSet is Ready.
	Ready bool `json:"ready"`

	// Replicas is the number of nodes the NodeSet asks for.
	// +optional
	Replicas int32 `json:"replicas,omitempty"`

	// ReadyReplicas is the number of ready slurmd pods.
	// +optional
	ReadyReplicas int32 `json:"readyReplicas,omitempty"`

	// GpusPerNode is the GPU count per node the NodeSet renders with.
	// +optional
	GpusPerNode *int32 `json:"gpusPerNode,omitempty"`
}

// SlurmClusterPartitionStatus is one rendered partition.
type SlurmClusterPartitionStatus struct {
	// Name of the partition.
	Name string `json:"name"`

	// NodeSets the partition selects; ALL for every node.
	// +optional
	NodeSets []string `json:"nodeSets,omitempty"`

	// Default is true for the default partition.
	// +optional
	Default bool `json:"default,omitempty"`

	// Config is every rendered key except PartitionName, Nodes and Default.
	// +optional
	Config map[string]string `json:"config,omitempty"`

	// Source is what the partition comes from: Template, SlurmPartition, NodeSet or All.
	// +optional
	Source string `json:"source,omitempty"`
}

// SlurmVirtualClusterTemplateStatus is the VirtualClusterTemplate, version and parameters a
// slurm cluster's tenant cluster is created with.
type SlurmVirtualClusterTemplateStatus struct {
	// Name of the VirtualClusterTemplate.
	Name string `json:"name"`

	// Version of the VirtualClusterTemplate. Empty when the template has no versions.
	// +optional
	Version string `json:"version,omitempty"`

	// Parameters passed to the tenant cluster template, encoded as YAML.
	// +optional
	Parameters string `json:"parameters,omitempty"`
}

// SlurmVirtualClusterInstanceRef is the tenant cluster instance backing a slurm cluster.
type SlurmVirtualClusterInstanceRef struct {
	// Project of the tenant cluster instance.
	// +optional
	Project string `json:"project,omitempty"`

	// Name of the tenant cluster instance.
	// +optional
	Name string `json:"name,omitempty"`
}

// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object

// SlurmClusterList contains a list of SlurmCluster objects
type SlurmClusterList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []SlurmCluster `json:"items"`
}

func init() {
	SchemeBuilder.Register(&SlurmCluster{}, &SlurmClusterList{})
}
