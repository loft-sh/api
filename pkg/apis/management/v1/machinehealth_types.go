package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object

// MachineHealth is what the machine's node provider reports of its health: the faults in effect
// now and the changes of state it recorded. A tenant reads it for the machines its tenant holds.
// Read-only; the platform asks the provider on every get.
// +subresource-request
type MachineHealth struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Status MachineHealthStatus `json:"status,omitempty"`
}

// MachineHealthStatus is the machine's health report.
type MachineHealthStatus struct {
	// Source names the system that reported the health, such as NICo.
	// +optional
	Source string `json:"source,omitempty"`

	// ObservedAt is when the source last assessed the machine. Unset when the source does not say.
	// +optional
	ObservedAt *metav1.Time `json:"observedAt,omitempty"`

	// RetrievedAt is when the platform read the report from the source.
	RetrievedAt metav1.Time `json:"retrievedAt"`

	// Events are the faults in effect now (type Alert), then the recorded changes of state (type
	// StatusChange), newest first. Empty when the source reports neither.
	// +optional
	Events []MachineHealthEvent `json:"events,omitempty"`
}

// MachineHealthEvent is one fault or change of state of a machine.
type MachineHealthEvent struct {
	// Source names the system that reported the event, such as NICo.
	Source string `json:"source"`

	// Time is when the fault began or the state changed. Unset when the source does not say.
	// +optional
	Time *metav1.Time `json:"time,omitempty"`

	// Type is Alert for a fault in effect now, or StatusChange for a recorded change of state.
	Type string `json:"type"`

	// Severity is Critical, Warning or Info. Critical takes the machine out of service or keeps it
	// from being used.
	Severity string `json:"severity"`

	// Machine is the name of the Machine the event is about.
	Machine string `json:"machine"`

	// Reason is the source's short name for the event: a health probe, such as HeartbeatTimeout, or
	// a machine status, such as Error.
	// +optional
	Reason string `json:"reason,omitempty"`

	// Component is the part of the machine the event is about, such as BMC or an agent on the DPU.
	// Empty when it is the machine as a whole.
	// +optional
	Component string `json:"component,omitempty"`

	// Message says what happened.
	// +optional
	Message string `json:"message,omitempty"`

	// Classifications are the source's own categories of the event, such as PreventAllocations.
	// +optional
	Classifications []string `json:"classifications,omitempty"`
}
