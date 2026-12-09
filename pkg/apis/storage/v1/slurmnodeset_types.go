package v1

import (
	agentstoragev1 "github.com/loft-sh/agentapi/v5/pkg/apis/loft/storage/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// +genclient
// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object
// +kubebuilder:subresource:status

// SlurmNodeSet is a group of worker nodes of a SlurmCluster, one slurmd pod per selected node.
// +k8s:openapi-gen=true
type SlurmNodeSet struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   SlurmNodeSetSpec   `json:"spec,omitempty"`
	Status SlurmNodeSetStatus `json:"status,omitempty"`
}

func (a *SlurmNodeSet) GetConditions() agentstoragev1.Conditions {
	return a.Status.Conditions
}

func (a *SlurmNodeSet) SetConditions(conditions agentstoragev1.Conditions) {
	a.Status.Conditions = conditions
}

func (a *SlurmNodeSet) GetOwner() *UserOrTeam {
	return a.Spec.Owner
}

func (a *SlurmNodeSet) SetOwner(userOrTeam *UserOrTeam) {
	a.Spec.Owner = userOrTeam
}

func (a *SlurmNodeSet) GetAccess() []Access {
	return a.Spec.Access
}

func (a *SlurmNodeSet) SetAccess(access []Access) {
	a.Spec.Access = access
}

type SlurmNodeSetSpec struct {
	// ClusterRef is the SlurmCluster the NodeSet belongs to. Immutable.
	ClusterRef SlurmClusterRef `json:"clusterRef"`

	// Owner holds the owner of this object. Defaulted to the creator, immutable.
	// +optional
	Owner *UserOrTeam `json:"owner,omitempty"`

	// Access to the slurm node set object itself
	// +optional
	Access []Access `json:"access,omitempty"`

	// SlurmName is the NodeSet name in Slurm, a DNS-1123 label of at most 40 characters, unique per
	// cluster. Empty uses metadata.name. Immutable.
	// +optional
	SlurmName string `json:"slurmName,omitempty"`

	// NodePool brings the NodeSet its own nodes: the platform creates a static node pool for the
	// cluster's tenant cluster and selects its nodes. Mutually exclusive with nodeSelector.
	// +optional
	NodePool *SlurmNodeSetNodePool `json:"nodePool,omitempty"`

	// NodeSelector selects nodes the tenant cluster brings itself. Mutually exclusive with nodePool.
	// +optional
	NodeSelector map[string]string `json:"nodeSelector,omitempty"`

	// Features are Slurm node Features, e.g. for sbatch --constraint. A feature may not name another
	// NodeSet, ALL or all-gpus.
	// +optional
	Features []string `json:"features,omitempty"`

	// Weight is the Slurm node Weight: among nodes that fit a job, the lowest weight is used first.
	// At least 1.
	// +optional
	Weight *int32 `json:"weight,omitempty"`

	// Partition renders the per-NodeSet partition named like the NodeSet. Defaults to true.
	// +optional
	Partition *bool `json:"partition,omitempty"`
}

// SlurmClusterRef references a SlurmCluster.
type SlurmClusterRef struct {
	// Name of the SlurmCluster.
	Name string `json:"name"`

	// Project of the SlurmCluster. Empty or the object's own project.
	// +optional
	Project string `json:"project,omitempty"`
}

type SlurmNodeSetStatus struct {
	// Conditions holds several conditions the slurm node set might be in
	// +optional
	Conditions agentstoragev1.Conditions `json:"conditions,omitempty"`

	// HostingCluster is the control plane cluster that hosts the cluster's tenant cluster.
	// +optional
	HostingCluster string `json:"hostingCluster,omitempty"`

	// NodePool is the name of the NodePool the platform created for the NodeSet.
	// +optional
	NodePool string `json:"nodePool,omitempty"`

	// NodeTypes are the NodeTypes the pool's nodes may land on, sorted.
	// +optional
	NodeTypes []string `json:"nodeTypes,omitempty"`

	// GpusPerNode is the resolved GPU count per node. The agent writes it for nodeSelector NodeSets.
	// +optional
	GpusPerNode *int32 `json:"gpusPerNode,omitempty"`

	// ReadyReplicas is the number of ready slurmd pods. Written by the agent.
	// +optional
	ReadyReplicas int32 `json:"readyReplicas,omitempty"`

	// RenderedHash is the hash of the NodeSet values last handed to the stack.
	// +optional
	RenderedHash string `json:"renderedHash,omitempty"`

	// StackGeneration is the StackInstance generation that carries RenderedHash.
	// +optional
	StackGeneration int64 `json:"stackGeneration,omitempty"`

	// RenderedGeneration is the NodeSet generation RenderedHash was rendered from.
	// +optional
	RenderedGeneration int64 `json:"renderedGeneration,omitempty"`
}

// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object

// SlurmNodeSetList contains a list of SlurmNodeSet objects
type SlurmNodeSetList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []SlurmNodeSet `json:"items"`
}

func init() {
	SchemeBuilder.Register(&SlurmNodeSet{}, &SlurmNodeSetList{})
}
