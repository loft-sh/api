package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// MachineValidationType is the protocol a group's settings are read with. The group carries a block
// of the same name saying where in that protocol the settings live.
// +enum
type MachineValidationType string

const (
	// MachineValidationTypeRedfish reads the settings over Redfish, from the resource named in the
	// group's redfish block.
	MachineValidationTypeRedfish MachineValidationType = "Redfish"
)

// MachineValidationRedfishResource is a location relative to the target's Redfish system.
// +enum
type MachineValidationRedfishResource string

const (
	// MachineValidationRedfishResourceBios is the system's Bios resource, whose Attributes hold the
	// firmware settings and whose settings object holds the ones pending the next reboot.
	MachineValidationRedfishResourceBios MachineValidationRedfishResource = "Bios"
)

// +genclient
// +genclient:nonNamespaced
// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object
// +kubebuilder:resource:scope=Cluster

// MachineValidationProfile names what a kind of machine has to satisfy before it is used, and
// selects the machines it applies to by label. A machine is picked for a node type only once it
// matches the out-of-band checks of every profile that selects it. An attempt of its node
// provider's validation tier runs the in-band checks of the profiles with such a check that select
// it, in one Certification, and passes only if every one passed. A machine that only group
// profiles select passes once its node joined, and its group test is its only check. A change to
// the profiles that select a machine starts no new attempt, except for such a machine that no group
// holds any more. Profiles apply across node providers. Only platform admins manage it.
// +k8s:openapi-gen=true
type MachineValidationProfile struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   MachineValidationProfileSpec   `json:"spec,omitempty"`
	Status MachineValidationProfileStatus `json:"status,omitempty"`
}

// MachineValidationProfileSpec is what a machine has to satisfy, grouped by where the checks run.
type MachineValidationProfileSpec struct {
	// DisplayName is the name that should be displayed in the UI.
	// +optional
	DisplayName string `json:"displayName,omitempty"`

	// Description describes what the profile is intended for.
	// +optional
	Description string `json:"description,omitempty"`

	// Machines are the machines the profile applies to across all node providers, and whether it
	// validates each machine or each group.
	// +optional
	Machines *MachineValidationProfileMachines `json:"machines,omitempty"`

	// OutOfBand holds the checks the controller reads from a BMC without running anything on the
	// machine, such as firmware settings.
	// +optional
	OutOfBand []MachineValidationGroup `json:"outOfBand,omitempty"`

	// InBand is the check that runs a workload on the machine, such as a burn-in test. It runs on
	// the machines of a node provider with a validation tier, in that tier's validation cluster. A
	// machine of a node provider without a validation tier does not run it.
	// +optional
	InBand *MachineValidationInBand `json:"inBand,omitempty"`
}

// MachineValidationProfileTarget is what a profile validates: each machine, or each group of machines.
// +enum
type MachineValidationProfileTarget string

const (
	// MachineValidationProfileTargetMachine runs the in-band check on each selected machine.
	MachineValidationProfileTargetMachine MachineValidationProfileTarget = "Machine"
	// MachineValidationProfileTargetGroup holds each selected machine that passed until its group
	// is complete, and then releases the group together.
	MachineValidationProfileTargetGroup MachineValidationProfileTarget = "Group"
)

// MachineValidationProfileMachines selects the machines of a profile and says what it validates.
// +kubebuilder:validation:XValidation:rule="(has(self.target) && self.target == 'Group') == has(self.group)",message="set group exactly when target is Group"
type MachineValidationProfileMachines struct {
	MachineSelection `json:",inline"`

	// Target is what the profile validates: each machine (Machine, the default), or each group of
	// machines (Group), whose passed machines it holds until the group is complete.
	// +kubebuilder:validation:Enum=Machine;Group
	// +optional
	Target MachineValidationProfileTarget `json:"target,omitempty"`

	// Group says how machines form groups when Target is Group. Required then, refused otherwise.
	// +optional
	Group *MachineValidationProfileGroup `json:"group,omitempty"`
}

// MachineValidationProfileGroup says how the selected machines of one node provider form groups.
type MachineValidationProfileGroup struct {
	// LabelKey is the machine label whose value names the machine's group, such as a rack. A
	// machine without a value is never held for a group.
	LabelKey string `json:"labelKey"`

	// ExpectedMachineCount is how many machines of a group have to pass before the group is
	// complete.
	// +kubebuilder:validation:Minimum=1
	ExpectedMachineCount int32 `json:"expectedMachineCount"`
}

// MachineValidationInBandType is the kind of workload an in-band check runs. The check carries a
// block of the same name that configures it. More kinds may be added, and a reader that meets one
// it does not know treats the check as one it cannot run.
// +enum
type MachineValidationInBandType string

const (
	// MachineValidationInBandTypeCertification runs a Certification on the machine's node,
	// configured by the check's certification block.
	MachineValidationInBandTypeCertification MachineValidationInBandType = "Certification"
)

// MachineValidationInBand is a check that runs a workload on the machine.
// +kubebuilder:validation:XValidation:rule="self.type != 'Certification' || has(self.certification)",message="an in-band check of type Certification has to say how it is configured: set certification"
type MachineValidationInBand struct {
	// Type is the kind of workload the check runs, and names the block below that configures it.
	// +kubebuilder:validation:Enum=Certification
	Type MachineValidationInBandType `json:"type"`

	// Certification configures the check when Type is Certification. Required then, refused
	// otherwise.
	// +optional
	Certification *MachineValidationInBandCertification `json:"certification,omitempty"`
}

// MachineValidationInBandCertification says where the Certification of an in-band check comes
// from.
type MachineValidationInBandCertification struct {
	// ConfigMapRef references the ConfigMap that holds the Certification's template and what the
	// node has to report before it starts. It is read in the validation cluster of the machine's
	// node provider, in the namespace that provider's validation tier names, when the attempt's
	// Certification is set up. Every validation cluster the profile's machines join has to hold a
	// ConfigMap of this name.
	ConfigMapRef *MachineValidationConfigMapRef `json:"configMapRef"`
}

// MachineValidationConfigMapRef references a ConfigMap by name.
type MachineValidationConfigMapRef struct {
	// Name is the name of the ConfigMap.
	Name string `json:"name"`
}

// MachineValidationGroup says where a set of settings lives, and what each one has to be.
// +kubebuilder:validation:XValidation:rule="self.type != 'Redfish' || has(self.redfish)",message="a group of type Redfish has to say where its settings live: set redfish"
type MachineValidationGroup struct {
	// Name identifies the group in the results. It is a DNS-1123 label, unique within the profile.
	Name string `json:"name"`

	// Target is the component whose BMC holds these settings.
	// +kubebuilder:validation:Enum=Host
	Target MachineValidationTarget `json:"target"`

	// Type is the protocol the settings are read with, and names the block below that says where
	// in it they live.
	// +kubebuilder:validation:Enum=Redfish
	Type MachineValidationType `json:"type"`

	// Redfish says where the settings live when Type is Redfish. Required then, refused otherwise.
	// +optional
	Redfish *MachineValidationRedfish `json:"redfish,omitempty"`

	// Settings are the values this group requires. At least one.
	Settings []MachineValidationSetting `json:"settings"`
}

// MachineValidationRedfish locates a group's settings in Redfish.
type MachineValidationRedfish struct {
	// Resource is the location relative to the target's Redfish system.
	// +kubebuilder:validation:Enum=Bios
	Resource MachineValidationRedfishResource `json:"resource"`
}

// MachineValidationSetting is one value a machine has to have.
type MachineValidationSetting struct {
	// Name identifies the setting in the results. It is a DNS-1123 label, unique within the group.
	Name string `json:"name"`

	// Attribute is the setting's name at the group's location. For a Redfish Bios group it is the
	// name from the BMC's attribute registry.
	Attribute string `json:"attribute"`

	// Value is what the attribute has to be. The controller renders the BMC's value before it
	// compares: a string as it is, a boolean as "true" or "false", a number in decimal. The
	// comparison is exact and case-sensitive.
	Value string `json:"value"`

	// Purpose says why the setting is required, for whoever reads the result.
	// +optional
	Purpose string `json:"purpose,omitempty"`
}

type MachineValidationProfileStatus struct{}

// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object

// MachineValidationProfileList contains a list of MachineValidationProfile.
type MachineValidationProfileList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []MachineValidationProfile `json:"items"`
}

func init() {
	SchemeBuilder.Register(&MachineValidationProfile{}, &MachineValidationProfileList{})
}
