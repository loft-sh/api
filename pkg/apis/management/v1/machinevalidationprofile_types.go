package v1

import (
	storagev1 "github.com/loft-sh/api/v5/pkg/apis/storage/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// +genclient
// +genclient:nonNamespaced
// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object
// +kubebuilder:resource:scope=Cluster

// MachineValidationProfile exposes the settings a kind of machine has to have to platform admins.
// +k8s:openapi-gen=true
// +resource:path=machinevalidationprofiles,rest=MachineValidationProfileREST
type MachineValidationProfile struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   MachineValidationProfileSpec   `json:"spec,omitempty"`
	Status MachineValidationProfileStatus `json:"status,omitempty"`
}

type MachineValidationProfileSpec struct {
	storagev1.MachineValidationProfileSpec `json:",inline"`
}

type MachineValidationProfileStatus struct {
	storagev1.MachineValidationProfileStatus `json:",inline"`
}
