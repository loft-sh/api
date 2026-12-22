package v1

import (
	storagev1 "github.com/loft-sh/api/v5/pkg/apis/storage/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// +genclient
// +genclient:nonNamespaced
// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object
// +kubebuilder:resource:scope=Cluster

// MachineGroupValidation exposes the group test of one group of machines to
// platform admins. The platform creates, writes and deletes it.
// +k8s:openapi-gen=true
// +resource:path=machinegroupvalidations,rest=MachineGroupValidationREST
type MachineGroupValidation struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   MachineGroupValidationSpec   `json:"spec,omitempty"`
	Status MachineGroupValidationStatus `json:"status,omitempty"`
}

// MachineGroupValidationSpec is the identity of the group.
type MachineGroupValidationSpec struct {
	storagev1.MachineGroupValidationSpec `json:",inline"`
}

// MachineGroupValidationStatus is where the group stands.
type MachineGroupValidationStatus struct {
	storagev1.MachineGroupValidationStatus `json:",inline"`
}
