package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object

// MachineConsole is the serial console of a machine. Connect to it with a
// WebSocket (v4.channel.k8s.io) to open the console.
// +subresource-request
type MachineConsole struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
}

// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object

// NodeClaimConsole is the serial console of the machine or virtual machine behind
// a node claim. Connect to it with a WebSocket (v4.channel.k8s.io) to open the
// console.
// +subresource-request
type NodeClaimConsole struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
}
