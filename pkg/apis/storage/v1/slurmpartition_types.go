package v1

import (
	agentstoragev1 "github.com/loft-sh/agentapi/v5/pkg/apis/loft/storage/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// +genclient
// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object
// +kubebuilder:subresource:status

// SlurmPartition is a Slurm partition of a SlurmCluster.
// +k8s:openapi-gen=true
type SlurmPartition struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   SlurmPartitionSpec   `json:"spec,omitempty"`
	Status SlurmPartitionStatus `json:"status,omitempty"`
}

func (a *SlurmPartition) GetConditions() agentstoragev1.Conditions {
	return a.Status.Conditions
}

func (a *SlurmPartition) SetConditions(conditions agentstoragev1.Conditions) {
	a.Status.Conditions = conditions
}

type SlurmPartitionSpec struct {
	// ClusterRef is the SlurmCluster the partition belongs to. Immutable.
	ClusterRef SlurmClusterRef `json:"clusterRef"`

	// SlurmName is the partition name in Slurm. Empty uses metadata.name. A name of an implicit
	// partition (all, all-gpus, a NodeSet name) only overrides its config and needs empty nodeSets.
	// +optional
	SlurmName string `json:"slurmName,omitempty"`

	// NodeSets are the Slurm names of the NodeSets in the partition. Empty selects every node.
	// +optional
	NodeSets []string `json:"nodeSets,omitempty"`

	// Default makes this the default partition. At most one per cluster.
	// +optional
	Default bool `json:"default,omitempty"`

	// Config holds allowlisted partition keys, e.g. MaxTime: "01:00:00".
	// +optional
	Config map[string]string `json:"config,omitempty"`
}

type SlurmPartitionStatus struct {
	// Conditions holds several conditions the slurm partition might be in
	// +optional
	Conditions agentstoragev1.Conditions `json:"conditions,omitempty"`

	// HostingCluster is the control plane cluster that hosts the cluster's tenant cluster.
	// +optional
	HostingCluster string `json:"hostingCluster,omitempty"`

	// MissingNodeSets are referenced NodeSets that do not exist; the partition renders without them.
	// +optional
	MissingNodeSets []string `json:"missingNodeSets,omitempty"`
}

// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object

// SlurmPartitionList contains a list of SlurmPartition objects
type SlurmPartitionList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []SlurmPartition `json:"items"`
}

func init() {
	SchemeBuilder.Register(&SlurmPartition{}, &SlurmPartitionList{})
}
