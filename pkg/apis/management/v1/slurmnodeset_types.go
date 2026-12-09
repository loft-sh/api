package v1

import (
	agentstoragev1 "github.com/loft-sh/agentapi/v5/pkg/apis/loft/storage/v1"
	storagev1 "github.com/loft-sh/api/v5/pkg/apis/storage/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// +genclient
// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object
// +kubebuilder:subresource:status

// SlurmNodeSet holds the SlurmNodeSet information
// +k8s:openapi-gen=true
// +resource:path=slurmnodesets,rest=SlurmNodeSetREST,statusRest=SlurmNodeSetStatusREST
type SlurmNodeSet struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   SlurmNodeSetSpec   `json:"spec,omitempty"`
	Status SlurmNodeSetStatus `json:"status,omitempty"`
}

// SlurmNodeSetSpec holds the specification
type SlurmNodeSetSpec struct {
	storagev1.SlurmNodeSetSpec `json:",inline"`
}

// SlurmNodeSetStatus holds the status
type SlurmNodeSetStatus struct {
	storagev1.SlurmNodeSetStatus `json:",inline"`
}

func (a *SlurmNodeSet) GetConditions() agentstoragev1.Conditions {
	return a.Status.Conditions
}

func (a *SlurmNodeSet) SetConditions(conditions agentstoragev1.Conditions) {
	a.Status.Conditions = conditions
}

func (a *SlurmNodeSet) GetOwner() *storagev1.UserOrTeam {
	return a.Spec.Owner
}

func (a *SlurmNodeSet) SetOwner(userOrTeam *storagev1.UserOrTeam) {
	a.Spec.Owner = userOrTeam
}

func (a *SlurmNodeSet) GetAccess() []storagev1.Access {
	return a.Spec.Access
}

func (a *SlurmNodeSet) SetAccess(access []storagev1.Access) {
	a.Spec.Access = access
}
