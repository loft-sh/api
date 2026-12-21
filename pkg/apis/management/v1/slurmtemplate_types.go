package v1

import (
	storagev1 "github.com/loft-sh/api/v5/pkg/apis/storage/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// +genclient
// +genclient:nonNamespaced
// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object

// SlurmTemplate holds the information
// +k8s:openapi-gen=true
// +resource:path=slurmtemplates,rest=SlurmTemplateREST
type SlurmTemplate struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   SlurmTemplateSpec   `json:"spec,omitempty"`
	Status SlurmTemplateStatus `json:"status,omitempty"`
}

// SlurmTemplateSpec holds the specification
type SlurmTemplateSpec struct {
	storagev1.SlurmTemplateSpec `json:",inline"`
}

// SlurmTemplateStatus holds the status
type SlurmTemplateStatus struct {
	storagev1.SlurmTemplateStatus `json:",inline"`
}

func (a *SlurmTemplate) GetVersions() []storagev1.VersionAccessor {
	var retVersions []storagev1.VersionAccessor
	for _, v := range a.Spec.Versions {
		b := v
		retVersions = append(retVersions, &b)
	}

	return retVersions
}

func (a *SlurmTemplate) GetOwner() *storagev1.UserOrTeam {
	return a.Spec.Owner
}

func (a *SlurmTemplate) SetOwner(userOrTeam *storagev1.UserOrTeam) {
	a.Spec.Owner = userOrTeam
}

func (a *SlurmTemplate) GetAccess() []storagev1.Access {
	return a.Spec.Access
}

func (a *SlurmTemplate) SetAccess(access []storagev1.Access) {
	a.Spec.Access = access
}
