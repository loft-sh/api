package v1

import (
	agentstoragev1 "github.com/loft-sh/agentapi/v5/pkg/apis/loft/storage/v1"
	storagev1 "github.com/loft-sh/api/v5/pkg/apis/storage/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// +genclient
// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object
// +kubebuilder:subresource:status

// SlurmPartition holds the SlurmPartition information
// +k8s:openapi-gen=true
// +resource:path=slurmpartitions,rest=SlurmPartitionREST,statusRest=SlurmPartitionStatusREST
type SlurmPartition struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   SlurmPartitionSpec   `json:"spec,omitempty"`
	Status SlurmPartitionStatus `json:"status,omitempty"`
}

// SlurmPartitionSpec holds the specification
type SlurmPartitionSpec struct {
	storagev1.SlurmPartitionSpec `json:",inline"`
}

// SlurmPartitionStatus holds the status
type SlurmPartitionStatus struct {
	storagev1.SlurmPartitionStatus `json:",inline"`
}

func (a *SlurmPartition) GetConditions() agentstoragev1.Conditions {
	return a.Status.Conditions
}

func (a *SlurmPartition) SetConditions(conditions agentstoragev1.Conditions) {
	a.Status.Conditions = conditions
}
