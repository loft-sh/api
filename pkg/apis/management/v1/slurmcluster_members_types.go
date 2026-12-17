package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object

// SlurmClusterMembers lists the users who may log in to a slurm cluster.
// +subresource-request
type SlurmClusterMembers struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	// Users who may log in, sorted by name. Users without an SSH key have skipReason NoSSHKey.
	// +optional
	Users []SlurmClusterMemberUser `json:"users,omitempty"`

	// Teams are the union of users[].teams of users with an SSH key, sorted by name.
	// +optional
	Teams []SlurmClusterMemberTeam `json:"teams,omitempty"`
}

type SlurmClusterMemberUser struct {
	// Name is the User object name.
	Name string `json:"name"`

	// UID is the User metadata.uid.
	UID string `json:"uid"`

	// Teams the user is in among the owner team and the spec.access teams, sorted.
	// +optional
	Teams []string `json:"teams,omitempty"`

	// Sudo is true when the user may create slurmclusters/sudo.
	// +optional
	Sudo bool `json:"sudo,omitempty"`

	// SSHKeys are the keys the user owns, never team-owned keys, normalized, deduplicated, sorted.
	// +optional
	SSHKeys []string `json:"sshKeys,omitempty"`

	// LinuxName is the Linux account name, set when the user is rendered or its only skip reason is NoSSHKey.
	// +optional
	LinuxName string `json:"linuxName,omitempty"`

	// LinuxUID is the tenant-wide Linux UID, set when the user is rendered or its only skip reason is NoSSHKey.
	// +optional
	LinuxUID int64 `json:"linuxUID,omitempty"`

	// SkipReason says why the user gets no Linux account.
	// +optional
	SkipReason string `json:"skipReason,omitempty"`
}

type SlurmClusterMemberTeam struct {
	// Name is the Team object name.
	Name string `json:"name"`

	// UID is the Team metadata.uid.
	UID string `json:"uid"`

	// LinuxName is the Linux group name, set when the team is rendered.
	// +optional
	LinuxName string `json:"linuxName,omitempty"`

	// LinuxGID is the tenant-wide Linux GID, set when the team is rendered.
	// +optional
	LinuxGID int64 `json:"linuxGID,omitempty"`

	// SkipReason says why the team gets no Linux group.
	// +optional
	SkipReason string `json:"skipReason,omitempty"`
}
