package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object

// ClusterMachineScopes maps the machines of a cluster to the project and node claim that hold them
// +subresource-request
type ClusterMachineScopes struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	// Machines holds one entry per machine of the cluster
	// +optional
	Machines []ClusterMachineScope `json:"machines,omitempty"`
}

type ClusterMachineScope struct {
	// Machine is the name of the machine
	// +optional
	Machine string `json:"machine,omitempty"`

	// Project is the name of the project whose node claim holds the machine, empty if none
	// +optional
	Project string `json:"project,omitempty"`

	// NodeClaim is the name of the node claim that holds the machine, empty if none
	// +optional
	NodeClaim string `json:"nodeClaim,omitempty"`
}
