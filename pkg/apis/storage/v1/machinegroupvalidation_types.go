package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const (
	// MachineGroupValidationCertificationFinalizer holds a MachineGroupValidation
	// until the Certification of its last run is deleted, or its validation
	// cluster is gone.
	MachineGroupValidationCertificationFinalizer = "machines.vcluster.com/group-certification"

	// MachineGroupValidationStartAnnotation, set on a MachineGroupValidation,
	// starts its group test with the machines the group holds: early, or after
	// Blocked or TimedOut. It waits while a run is Running. The platform
	// removes it once served.
	MachineGroupValidationStartAnnotation = "machines.vcluster.com/start-group-validation"

	// MachineGroupValidationRerunAnnotation, set on a MachineGroupValidation,
	// runs its group test again after TestFailed or SetupFailed. It is served
	// like MachineGroupValidationStartAnnotation.
	MachineGroupValidationRerunAnnotation = "machines.vcluster.com/rerun-group-validation"

	// MachineGroupValidationReleaseGroupAnnotation, set on a
	// MachineGroupValidation, lets every machine held for the group go without
	// a passed group test. It waits while the group test runs, and is removed
	// once served. A machine that passes later is held again.
	MachineGroupValidationReleaseGroupAnnotation = "machines.vcluster.com/release-group"

	// MachineGroupValidationReleaseGroupExceptBlamedAnnotation, set on a
	// MachineGroupValidation whose last run ended TestFailed, lets go every
	// held machine that run tested and NCRE did not blame. It waits while a
	// run runs, is removed once served, and is dropped after any other run.
	MachineGroupValidationReleaseGroupExceptBlamedAnnotation = "machines.vcluster.com/release-group-except-blamed"
)

// +genclient
// +genclient:nonNamespaced
// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Cluster
// +kubebuilder:printcolumn:name="Provider",type="string",JSONPath=".spec.nodeProvider"
// +kubebuilder:printcolumn:name="Value",type="string",JSONPath=".spec.value"
// +kubebuilder:printcolumn:name="Result",type="string",JSONPath=".status.result"

// MachineGroupValidation is the group test of one group of machines: the
// machines of one node provider with the same value under the label a group
// profile reads, such as a rack. The platform creates it when it holds the
// first machine of the group, and deletes it once no machine names it and its
// Certification is gone. Only platform admins may change it.
// +k8s:openapi-gen=true
type MachineGroupValidation struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="machine group validation spec is read-only"
	Spec   MachineGroupValidationSpec   `json:"spec,omitempty"`
	Status MachineGroupValidationStatus `json:"status,omitempty"`
}

// MachineGroupValidationSpec is the identity of the group. It is set at
// creation and read-only.
type MachineGroupValidationSpec struct {
	// NodeProvider is the node provider of the machines of the group.
	NodeProvider string `json:"nodeProvider"`

	// LabelKey is the label the group profiles read the group from.
	LabelKey string `json:"labelKey"`

	// Value is the value under LabelKey that names the group.
	Value string `json:"value"`
}

// MachineGroupValidationStatus is where the group stands.
type MachineGroupValidationStatus struct {
	// Profiles are the group profiles with the group's labelKey that select a
	// machine of the group, sorted by name.
	// +optional
	Profiles []string `json:"profiles,omitempty"`

	// ExpectedMachineCount is how many machines of the group the group profiles
	// expect. The group is Blocked when they disagree.
	// +optional
	ExpectedMachineCount int32 `json:"expectedMachineCount,omitempty"`

	// SelectedCount counts the machines of the group a group profile selects,
	// passed or not. A machine a passed run or an admin released does not count.
	// +optional
	SelectedCount int32 `json:"selectedCount,omitempty"`

	// HoldStartTime is when the group held its first machine without a run, or
	// went back to Waiting after a run. The node provider's groupWaitTimeout
	// counts from it.
	// +optional
	HoldStartTime *metav1.Time `json:"holdStartTime,omitempty"`

	// HeldMachines are the machines held for the group now: they passed their
	// in-band attempt and name the group, and no passed run or admin released
	// them.
	// +optional
	// +listType=map
	// +listMapKey=machine
	HeldMachines []MachineGroupValidationHeldMachine `json:"heldMachines,omitempty"`

	// ManuallyReleased are the machines an admin released from the group, each
	// until it passes again or no longer names the group.
	// +optional
	// +listType=map
	// +listMapKey=machine
	ManuallyReleased []MachineGroupValidationReleasedMachine `json:"manuallyReleased,omitempty"`

	// Result is where the group stands.
	// +optional
	Result MachineGroupValidationResult `json:"result,omitempty"`

	// Message says what the group waits for, or how its last run ended.
	// +optional
	Message string `json:"message,omitempty"`

	// Run is the last run of the group test. Earlier runs are not kept.
	// +optional
	Run *MachineGroupValidationRun `json:"run,omitempty"`
}

// MachineGroupValidationHeldMachine is a machine held for the group.
type MachineGroupValidationHeldMachine struct {
	// Machine is the name of the machine.
	Machine string `json:"machine"`

	// PassedTime is when the machine's in-band attempt passed.
	// +optional
	PassedTime *metav1.Time `json:"passedTime,omitempty"`
}

// MachineGroupValidationReleasedMachine is a machine an admin released from
// the group.
type MachineGroupValidationReleasedMachine struct {
	// Machine is the name of the machine.
	Machine string `json:"machine"`

	// PassedTime is when the in-band attempt that was released passed. A
	// later pass holds the machine again.
	// +optional
	PassedTime *metav1.Time `json:"passedTime,omitempty"`

	// PreviousResult is what the group showed for the machine when it was
	// released.
	// +optional
	PreviousResult MachineGroupValidationResult `json:"previousResult,omitempty"`

	// Tested says whether the last run tested the machine's released pass.
	// +optional
	Tested bool `json:"tested,omitempty"`
}

// MachineGroupValidationRun is one run of the group test. It is set when the
// run starts, and only its end fields change after that.
type MachineGroupValidationRun struct {
	// Attempt counts the runs of the group, starting at 1.
	Attempt int32 `json:"attempt"`

	// PreviousResult is the result the group had when the run started.
	// +optional
	PreviousResult MachineGroupValidationResult `json:"previousResult,omitempty"`

	// ExpectedMachineCount is the expected count when the run started. The run
	// is early when it tests fewer machines; only an early run is replaced
	// when the group becomes complete.
	// +optional
	ExpectedMachineCount int32 `json:"expectedMachineCount,omitempty"`

	// TestedMachines are the machines held when the run started. The run's
	// result applies to them only.
	// +optional
	TestedMachines []string `json:"testedMachines,omitempty"`

	// Certification is where to find the run's Certification.
	// +optional
	Certification *MachineGroupValidationCertification `json:"certification,omitempty"`

	// StartTime is when the run started.
	// +optional
	StartTime *metav1.Time `json:"startTime,omitempty"`

	// FinishTime is when the run ended.
	// +optional
	FinishTime *metav1.Time `json:"finishTime,omitempty"`

	// Result is Running while the run runs, and how it ended after that.
	// +optional
	Result MachineGroupValidationResult `json:"result,omitempty"`
}

// MachineGroupValidationCertification is a reference to the Certification of
// a run, in its validation cluster.
type MachineGroupValidationCertification struct {
	// APIVersion is the API version of the Certification.
	// +optional
	APIVersion string `json:"apiVersion,omitempty"`

	// Kind is the kind of the Certification.
	// +optional
	Kind string `json:"kind,omitempty"`

	// Cluster is the name of the validation cluster the tier named when the
	// run started.
	// +optional
	Cluster string `json:"cluster,omitempty"`

	// ClusterUID is the UID of that validation cluster.
	// +optional
	ClusterUID string `json:"clusterUID,omitempty"`

	// Namespace is the namespace of the Certification in the validation
	// cluster.
	// +optional
	Namespace string `json:"namespace,omitempty"`

	// Name is the name of the Certification. It is set once the Certification
	// was created, and cleared once it is deleted.
	// +optional
	Name string `json:"name,omitempty"`

	// ConfigMaps are the in-band ConfigMaps of the group profiles the
	// Certification was built from, as they were when it was created.
	// +optional
	ConfigMaps []MachineGroupValidationConfigMap `json:"configMaps,omitempty"`

	// BlamedMachines are the machines whose nodes the Certification recorded as
	// failed.
	// +optional
	BlamedMachines []MachineGroupValidationBlamedMachine `json:"blamedMachines,omitempty"`
}

// MachineGroupValidationConfigMap is a ConfigMap a Certification was built
// from.
type MachineGroupValidationConfigMap struct {
	// Namespace is the namespace of the ConfigMap in the validation cluster.
	Namespace string `json:"namespace"`

	// Name is the name of the ConfigMap.
	Name string `json:"name"`

	// ResourceVersion is the resource version of the ConfigMap the
	// Certification was built from.
	// +optional
	ResourceVersion string `json:"resourceVersion,omitempty"`
}

// MachineGroupValidationBlamedMachine is a machine a Certification recorded as
// failed.
type MachineGroupValidationBlamedMachine struct {
	// Name is the name of the machine.
	Name string `json:"name"`
}

// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object

// MachineGroupValidationList contains a list of MachineGroupValidation.
type MachineGroupValidationList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []MachineGroupValidation `json:"items"`
}

func init() {
	SchemeBuilder.Register(&MachineGroupValidation{}, &MachineGroupValidationList{})
}
