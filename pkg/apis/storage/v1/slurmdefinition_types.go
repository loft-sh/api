package v1

import (
	corev1 "k8s.io/api/core/v1"
)

// SlurmNodeSetDefinition is one NodeSet in the merged definition the renderer consumes.
type SlurmNodeSetDefinition struct {
	// Name is the Slurm name of the NodeSet, a DNS-1123 label of at most 40 characters.
	Name string `json:"name"`

	// NodeSelector selects the nodes of this NodeSet. Mutually exclusive with nodePool.
	// +optional
	NodeSelector map[string]string `json:"nodeSelector,omitempty"`

	// NodePool brings the NodeSet its own nodes. Mutually exclusive with nodeSelector.
	// +optional
	NodePool *SlurmNodeSetNodePool `json:"nodePool,omitempty"`

	// GpusPerNode is the resolved number of GPUs per node.
	// +optional
	GpusPerNode *int32 `json:"gpusPerNode,omitempty"`

	// Tolerations are the template worker tolerations plus the pool taints.
	// +optional
	Tolerations []corev1.Toleration `json:"tolerations,omitempty"`

	// Features are Slurm node Features added to the NodeSet name.
	// +optional
	Features []string `json:"features,omitempty"`

	// Weight is the Slurm node Weight, at least 1.
	// +optional
	Weight *int32 `json:"weight,omitempty"`

	// Partition renders the per-NodeSet partition. Defaults to true.
	// +optional
	Partition *bool `json:"partition,omitempty"`
}

// SlurmNodeSetNodePool is the static node pool a NodeSet brings.
type SlurmNodeSetNodePool struct {
	// Replicas is the number of nodes. Lowering it removes nodes without draining Slurm jobs.
	// +required
	// +kubebuilder:validation:Minimum=0
	Replicas *int32 `json:"replicas,omitempty"`

	// Template is the NodePool template, used as written.
	Template NodePoolTemplate `json:"template"`
}

// SlurmPartitionDefinition is one partition in the merged definition the renderer consumes.
type SlurmPartitionDefinition struct {
	// NodeSets are the Slurm names of the NodeSets in the partition. Empty selects every node.
	// +optional
	NodeSets []string `json:"nodeSets,omitempty"`

	// Default makes this the default partition.
	// +optional
	Default bool `json:"default,omitempty"`

	// Config holds allowlisted partition keys, e.g. MaxTime: "01:00:00".
	// +optional
	Config map[string]string `json:"config,omitempty"`
}
