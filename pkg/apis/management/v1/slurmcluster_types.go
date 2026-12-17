package v1

import (
	agentstoragev1 "github.com/loft-sh/agentapi/v5/pkg/apis/loft/storage/v1"
	storagev1 "github.com/loft-sh/api/v5/pkg/apis/storage/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// +genclient
// +genclient:method=ListMembers,verb=get,subresource=members,result=github.com/loft-sh/api/v5/pkg/apis/management/v1.SlurmClusterMembers
// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object
// +kubebuilder:subresource:status

// SlurmCluster holds the SlurmCluster information
// +k8s:openapi-gen=true
// +resource:path=slurmclusters,rest=SlurmClusterREST,statusRest=SlurmClusterStatusREST
// +subresource:request=SlurmClusterMembers,path=members,kind=SlurmClusterMembers,rest=SlurmClusterMembersREST
type SlurmCluster struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   SlurmClusterSpec   `json:"spec,omitempty"`
	Status SlurmClusterStatus `json:"status,omitempty"`
}

// SlurmClusterSpec holds the specification
type SlurmClusterSpec struct {
	storagev1.SlurmClusterSpec `json:",inline"`
}

// SlurmClusterStatus holds the status
type SlurmClusterStatus struct {
	storagev1.SlurmClusterStatus `json:",inline"`

	// CanUse specifies if the requester can use the cluster
	// +optional
	CanUse bool `json:"canUse,omitempty"`

	// CanUpdate specifies if the requester can update the cluster
	// +optional
	CanUpdate bool `json:"canUpdate,omitempty"`

	// CanSSH specifies if the requester may create slurmclusters/ssh, i.e. log in to the cluster
	// +optional
	CanSSH bool `json:"canSSH,omitempty"`

	// CanSudo specifies if the requester may create slurmclusters/sudo
	// +optional
	CanSudo bool `json:"canSudo,omitempty"`
}

func (a *SlurmCluster) GetConditions() agentstoragev1.Conditions {
	return a.Status.Conditions
}

func (a *SlurmCluster) SetConditions(conditions agentstoragev1.Conditions) {
	a.Status.Conditions = conditions
}

func (a *SlurmCluster) GetOwner() *storagev1.UserOrTeam {
	return a.Spec.Owner
}

func (a *SlurmCluster) SetOwner(userOrTeam *storagev1.UserOrTeam) {
	a.Spec.Owner = userOrTeam
}

func (a *SlurmCluster) GetAccess() []storagev1.Access {
	return a.Spec.Access
}

func (a *SlurmCluster) SetAccess(access []storagev1.Access) {
	a.Spec.Access = access
}
