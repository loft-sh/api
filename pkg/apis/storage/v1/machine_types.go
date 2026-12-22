package v1

import (
	agentstoragev1 "github.com/loft-sh/agentapi/v5/pkg/apis/loft/storage/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const (
	// MachineConditionTypeSynced indicates the machine state was confirmed
	// against the provider's inventory on the last sync attempt.
	MachineConditionTypeSynced agentstoragev1.ConditionType = "Synced"

	// MachineNodeClaimAnnotation names the NodeClaim ("<namespace>/<name>")
	// currently consuming this machine. Set by the inventory sync when the
	// provider-side consumer matches a platform NodeClaim; absent when the
	// machine is free or consumed outside the platform.
	MachineNodeClaimAnnotation = "machines.vcluster.com/node-claim"

	// MachineProviderLabelsAnnotation records keys the inventory sync last wrote. It is present, possibly
	// empty, once the sync has run, which is how selectors tell an unsynced Machine from one without
	// provider labels.
	MachineProviderLabelsAnnotation = "machines.vcluster.com/provider-labels"

	// MachineSourceLabel names the inventory a machine was recorded from before
	// the provider knew about it. A machine without it is a plain mirror of the
	// provider inventory and disappears with it; a machine carrying it is owned
	// by that source's sync, which is the only thing allowed to delete it, and
	// the provider sync only fills in its status once the provider lists it.
	MachineSourceLabel = "machines.vcluster.com/source"

	// MachineSourceNetBox is the MachineSourceLabel value for machines imported
	// from a NetBox inventory through NodeProviderMetal3NetBox.
	MachineSourceNetBox = "netbox"

	// MachinePhaseLabel mirrors status.phase so Machines can be selected by phase. The machine
	// sync writes it; it is best effort and may trail the status by one sync.
	MachinePhaseLabel = "machines.vcluster.com/phase"

	// MachineConditionTypeRegistered is set on sourced machines: True once the
	// provider holds a record for the machine (metal3: the BareMetalHost
	// exists), False with the reason while it cannot be created.
	MachineConditionTypeRegistered agentstoragev1.ConditionType = "Registered"

	// MachineConditionTypeSourceAttached is set on sourced machines: True while
	// the source still selects the machine, False with reason Orphaned once it
	// no longer does (the NetBox device lost its tag or was deleted) but the
	// machine was kept because it is provisioned or held by a NodeClaim.
	// Releasing it is then an operator's decision, not the sync's.
	MachineConditionTypeSourceAttached agentstoragev1.ConditionType = "SourceAttached"

	// MachineConditionTypeValidated summarizes the machine's validation:
	// the worst check decides. A requested out-of-band re-check counts as
	// Pending, which Running and Failed outrank.
	MachineConditionTypeValidated agentstoragev1.ConditionType = "Validated"

	// MachineConditionTypeGroupProfilesConflict is set, as True, when group
	// profiles with different labelKeys selected the machine at its last
	// passed in-band run. The message names them. Such a machine is held for
	// no group. The next pass with profiles that agree removes it.
	MachineConditionTypeGroupProfilesConflict agentstoragev1.ConditionType = "GroupProfilesConflict"

	// MachineReservedForAnnotation reserves an idle machine for one taker, so
	// validation and a tenant NodeClaim never take the same machine:
	// MachineReservedForValidation, or MachineReservedForNodeClaimPrefix followed
	// by the NodeClaim's UID. Only the platform writes it, with an optimistic
	// update.
	MachineReservedForAnnotation = "machines.vcluster.com/reserved-for"

	// MachineReservedForValidation is the MachineReservedForAnnotation value
	// while the platform validates the machine.
	MachineReservedForValidation = "validation"

	// MachineReservedForNodeClaimPrefix prefixes the UID of the NodeClaim a
	// machine is reserved for in MachineReservedForAnnotation.
	MachineReservedForNodeClaimPrefix = "nodeclaim/"

	// MachineHandoverDeadlineAnnotation is when a reservation for a NodeClaim
	// stops waiting for the machine to leave the validation cluster, in RFC
	// 3339. Only the platform writes it.
	MachineHandoverDeadlineAnnotation = "machines.vcluster.com/handover-deadline"

	// MachineRerunValidationInBandAnnotation asks for a new in-band attempt,
	// which runs the validation tier's tests on the machine. The platform removes
	// it once the new attempt is recorded in status.validation.inBand.
	MachineRerunValidationInBandAnnotation = "machines.vcluster.com/rerun-validation-in-band"

	// MachineReleaseFromGroupAnnotation, set on a machine held for its group,
	// lets it go without a passed group test, once no group test runs. It is
	// removed once the machine is Released, or with an event when the machine
	// moves to another group or is held for none.
	MachineReleaseFromGroupAnnotation = "machines.vcluster.com/release-from-group"

	// MachineRerunValidationOutOfBandAnnotation asks for the machine to be
	// checked against its machine validation profiles again, which reads its
	// BMC without running anything on it. The platform removes it once the
	// results are recorded, and a request that arrives during a check gets a
	// check of its own. A machine that was released from an instance or
	// unassigned from a tenant carries it, since whoever had root on the
	// machine could have changed its settings.
	MachineRerunValidationOutOfBandAnnotation = "machines.vcluster.com/rerun-validation-out-of-band"
)

// Reasons of the Validated condition, from the worst down. Where a check
// stands in detail is in its result in status.validation.
const (
	// MachineValidatedReasonFailed is set, as False, when a check failed: an
	// in-band attempt TestFailed, JoinFailed or SetupFailed, or a profile was
	// Mismatched, ReadFailed or Unsupported.
	MachineValidatedReasonFailed = "Failed"
	// MachineValidatedReasonGroupWaitTimedOut is set, as False, while the
	// machine is held after its group did not start its group test within
	// the node provider's groupWaitTimeout, as it was not complete or Blocked.
	MachineValidatedReasonGroupWaitTimedOut = "GroupWaitTimedOut"
	// MachineValidatedReasonGroupTestFailed is set, as False, while the machine
	// is held after its group test ended TestFailed or SetupFailed.
	MachineValidatedReasonGroupTestFailed = "GroupTestFailed"
	// MachineValidatedReasonReleasedWithoutAnyCheck is set, as False, once an
	// admin released a machine that only group profiles select, so no group
	// test passed on it, its only check.
	MachineValidatedReasonReleasedWithoutAnyCheck = "ReleasedWithoutAnyCheck"
	// MachineValidatedReasonGroupTestRunning is set, as Unknown, while the
	// group test of the machine's group runs.
	MachineValidatedReasonGroupTestRunning = "GroupTestRunning"
	// MachineValidatedReasonRunning is set, as Unknown, while a check runs: an
	// in-band Certification, or the read of a profile.
	MachineValidatedReasonRunning = "Running"
	// MachineValidatedReasonPending is set, as Unknown, while a check waits to
	// run: an in-band attempt Joining or Starting, a profile that matches once
	// the machine reboots (RebootRequired), or a machine that only group
	// profiles select and that no group holds any more.
	MachineValidatedReasonPending = "Pending"
	// MachineValidatedReasonGroupBlocked is set, as Unknown, while the group
	// of a machine that passed is Blocked and does not start on its own.
	MachineValidatedReasonGroupBlocked = "GroupBlocked"
	// MachineValidatedReasonWaitingForGroup is set, as Unknown, while a machine
	// that passed waits for the rest of its group.
	MachineValidatedReasonWaitingForGroup = "WaitingForGroup"
	// MachineValidatedReasonSucceeded is set, as True, once every check that
	// has a result passed.
	MachineValidatedReasonSucceeded = "Succeeded"
	// MachineValidatedReasonReleasedWithoutGroupTest is set, as True, once an
	// admin released the machine from its group, and no failed group test had
	// tested it. A machine that only group profiles select gets
	// ReleasedWithoutAnyCheck instead.
	MachineValidatedReasonReleasedWithoutGroupTest = "ReleasedWithoutGroupTest"
	// MachineValidatedReasonReleasedAfterGroupTestFailed is set, as True, once
	// an admin released the machine after a group test that tested it failed.
	// A machine that only group profiles select gets ReleasedWithoutAnyCheck
	// instead.
	MachineValidatedReasonReleasedAfterGroupTestFailed = "ReleasedAfterGroupTestFailed"
)

// MachineGroupValidationResult is where a machine's group stands.
// +enum
type MachineGroupValidationResult string

const (
	// MachineGroupValidationWaiting is while the machine passed and waits for
	// its group to be complete. It keeps the machine from tenants.
	MachineGroupValidationWaiting MachineGroupValidationResult = "Waiting"
	// MachineGroupValidationBlocked is while the group is misconfigured: more
	// of its machines are selected than expected, or its group profiles
	// expect different counts. It starts once the cause is fixed. Its
	// groupWaitTimeout keeps running, and it becomes TimedOut when that ends.
	MachineGroupValidationBlocked MachineGroupValidationResult = "Blocked"
	// MachineGroupValidationTimedOut is once the group did not start its
	// group test within the node provider's groupWaitTimeout, as it was not
	// complete or was Blocked. Every machine of the group stays held.
	MachineGroupValidationTimedOut MachineGroupValidationResult = "TimedOut"
	// MachineGroupValidationRunning is while the group test runs across the
	// held machines of the group.
	MachineGroupValidationRunning MachineGroupValidationResult = "Running"
	// MachineGroupValidationPassed is once the group test passed and the
	// machines it tested were released together.
	MachineGroupValidationPassed MachineGroupValidationResult = "Passed"
	// MachineGroupValidationTestFailed is once the group test failed on a node
	// of the group. Every machine it tested stays held.
	MachineGroupValidationTestFailed MachineGroupValidationResult = "TestFailed"
	// MachineGroupValidationSetupFailed is once the group test could not test
	// the group. Every machine it tested stays held.
	MachineGroupValidationSetupFailed MachineGroupValidationResult = "SetupFailed"
	// MachineGroupValidationReleased is, on a machine only, once an admin
	// released the machine from its group. PreviousResult says what the group
	// showed for the machine then.
	MachineGroupValidationReleased MachineGroupValidationResult = "Released"
)

// MachineInBandValidationResult is where a machine's in-band attempt stands.
// TestFailed blames the machine, while JoinFailed and SetupFailed blame the
// setup, so an unreachable validation cluster never reads as bad hardware.
// +enum
type MachineInBandValidationResult string

const (
	// MachineInBandValidationJoining is while the validation NodeClaim exists and
	// its node has not joined the validation cluster.
	MachineInBandValidationJoining MachineInBandValidationResult = "Joining"
	// MachineInBandValidationStarting is once the node joined and before the
	// Certification runs.
	MachineInBandValidationStarting MachineInBandValidationResult = "Starting"
	// MachineInBandValidationRunning is while the Certification runs on the node.
	MachineInBandValidationRunning MachineInBandValidationResult = "Running"
	// MachineInBandValidationPassed is once the Certification passed, or once
	// the node joined when only group profiles select the machine and hold it
	// for a group. Such a pass has no profiles and no Certification.
	MachineInBandValidationPassed MachineInBandValidationResult = "Passed"
	// MachineInBandValidationTestFailed is when the Certification failed and
	// recorded the node in the failed nodes of a category. The message lists the
	// reasons recorded for the node.
	MachineInBandValidationTestFailed MachineInBandValidationResult = "TestFailed"
	// MachineInBandValidationJoinFailed is when the validation NodeClaim failed
	// or the node did not join before the join deadline.
	MachineInBandValidationJoinFailed MachineInBandValidationResult = "JoinFailed"
	// MachineInBandValidationSetupFailed is when the Certification did not test
	// the node: its ConfigMap is missing or not understood, the Certification kind
	// is not served in the validation cluster, the setup deadline passed, or the
	// Certification failed without recording the node, succeeded without testing
	// it, was deleted, or did not finish within its timeouts and the setup
	// timeout. It is also when until the setup deadline no machine validation
	// profile with an in-band check selected the machine, only group profiles
	// selected it and held it for no group, or its labels were not known. For a profile, it is also when until the setup deadline the profile
	// was gone, its check was one this version cannot run or its ConfigMap was
	// missing, when its ConfigMap is not understood, and when its template cannot
	// run in one Certification with another profile's.
	MachineInBandValidationSetupFailed MachineInBandValidationResult = "SetupFailed"
)

// MachineValidationTarget is the component whose BMC holds a group's
// settings. It tells the out-of-band validation controller which BMC to ask,
// and so which serial to route the read by.
// +enum
type MachineValidationTarget string

const (
	// MachineValidationTargetHost is the machine's own BMC, routed by
	// status.hardware.serial.
	MachineValidationTargetHost MachineValidationTarget = "Host"
)

// MachineOutOfBandValidationResult is the verdict of one machine validation
// profile on a machine, in MachineValidationProfileResult, and says whether
// the machine may be picked for a node type while the profile selects it. A
// profile takes the worst of what its settings read as, and the condition
// takes the worst of the profiles.
// +enum
type MachineOutOfBandValidationResult string

const (
	// MachineOutOfBandValidationResultUnsupported means nothing can read this
	// machine's settings: its node provider is not NICo, or it has no BMC
	// proxy endpoint. The setup is at fault, not the machine, and only a
	// change to the node provider clears it.
	MachineOutOfBandValidationResultUnsupported MachineOutOfBandValidationResult = "Unsupported"
	// MachineOutOfBandValidationResultReadFailed means the proxy or the BMC
	// returned an error, or the BMC reported another serial number. The setup
	// is at fault, not the machine. The controller reads again on its own.
	MachineOutOfBandValidationResultReadFailed MachineOutOfBandValidationResult = "ReadFailed"
	// MachineOutOfBandValidationResultMismatched means a setting has another
	// value, or the BMC does not report it at all. The machine is at fault,
	// so it is not read again on its own: an admin fixes the setting and asks
	// for a re-run.
	MachineOutOfBandValidationResultMismatched MachineOutOfBandValidationResult = "Mismatched"
	// MachineOutOfBandValidationResultRebootRequired means every setting that
	// differs already has the required value staged, so the machine matches
	// the profile once it reboots. The platform never reboots a machine, NICo
	// or an admin does. The controller reads again on its own.
	MachineOutOfBandValidationResultRebootRequired MachineOutOfBandValidationResult = "RebootRequired"
	// MachineOutOfBandValidationResultReading means the check was requested
	// and has not finished. A result left at Reading by a restart is checked
	// again.
	MachineOutOfBandValidationResultReading MachineOutOfBandValidationResult = "Reading"
	// MachineOutOfBandValidationResultMatched means every setting has the
	// value the profile requires.
	MachineOutOfBandValidationResultMatched MachineOutOfBandValidationResult = "Matched"
)

// MachineOutOfBandValidationSettingResult is what the BMC reported for one
// setting, in MachineValidationSettingResult. Matched and Mismatched mean for
// the setting what they mean for a whole profile. Staged and Missing say more
// than a profile can, so a profile reads Missing as Mismatched and Staged as
// RebootRequired.
// +enum
type MachineOutOfBandValidationSettingResult string

const (
	// MachineOutOfBandValidationSettingResultMatched means the BMC reports
	// the value the profile requires.
	MachineOutOfBandValidationSettingResultMatched MachineOutOfBandValidationSettingResult = "Matched"
	// MachineOutOfBandValidationSettingResultMismatched means the BMC reports
	// another value and has none staged, so the setting stays as it is until
	// an admin changes it.
	MachineOutOfBandValidationSettingResultMismatched MachineOutOfBandValidationSettingResult = "Mismatched"
	// MachineOutOfBandValidationSettingResultStaged means the BMC reports
	// another value and the required one staged in the resource's settings
	// object, which takes effect at the next reboot.
	MachineOutOfBandValidationSettingResultStaged MachineOutOfBandValidationSettingResult = "Staged"
	// MachineOutOfBandValidationSettingResultMissing means the BMC does not
	// report the setting's attribute at all, which usually means the profile
	// describes another class of hardware.
	MachineOutOfBandValidationSettingResultMissing MachineOutOfBandValidationSettingResult = "Missing"
)

// Types of MachineValidationArtifact, media types of its data once
// decompressed.
const (
	// MachineValidationArtifactTypeCertificationReport is the report of an
	// NVIDIA Cluster Readiness Engine Certification, as the JSON `nvcrectl
	// certification report --results-file` writes, without the sections that
	// only several nodes, repeated runs or diagnose mode fill.
	MachineValidationArtifactTypeCertificationReport = "application/vnd.nvidia.nvcre.certification-report+json"
)

// MachineConditions lists the conditions summarized into the Ready condition.
var MachineConditions = []agentstoragev1.ConditionType{
	MachineConditionTypeSynced,
	MachineConditionTypeRegistered,
}

// MachinePhase is the machine's state as the provider sees it, normalized
// across providers. It says nothing about platform NodeClaims: which claim
// holds a machine is answered by the node-claim annotation.
type MachinePhase string

const (
	// MachinePhasePending means the machine is recorded in the platform from an
	// inventory source (see MachineSourceLabel) but the provider does not list
	// it yet: the BareMetalHost is still to be created, or was rejected. Reason
	// and Message say which.
	MachinePhasePending MachinePhase = "Pending"
	// MachinePhaseAvailable means the provider reports the machine as
	// inventoried and free. For metal3 this is the host's reported state, so a
	// host a consumer has just asked for reads Available until BMO starts on it.
	MachinePhaseAvailable MachinePhase = "Available"
	// MachinePhaseProvisioned means the provider handed the machine to a
	// consumer: metal3 reports the host provisioned or externally provisioned,
	// NICo runs an instance on it that it has brought up. Whether that consumer
	// is one of this platform's NodeClaims is answered by the node-claim
	// annotation.
	MachinePhaseProvisioned MachinePhase = "Provisioned"
	// MachinePhaseProvisioning means the provider is bringing the machine up:
	// registering, inspecting, preparing, imaging. The provider's own word for
	// the step is in Reason, which for metal3 can be its literal "provisioning"
	// as well as "inspecting" or "preparing". For NICo it is the machine's
	// status, or the instance's ("Pending", "Provisioning", "Configuring")
	// while NICo installs an instance on the machine.
	MachinePhaseProvisioning MachinePhase = "Provisioning"
	// MachinePhaseDeprovisioning means the provider is tearing the machine
	// down: wiping it after release or powering it off for deletion. Reason
	// carries the provider's step, for metal3 "deprovisioning", "powering off
	// before delete" or "deleting"; NICo reports InUse after the instance is
	// gone.
	MachinePhaseDeprovisioning MachinePhase = "Deprovisioning"
	// MachinePhaseMaintenance means the machine was deliberately taken out of
	// service (metal3 detached, NICo Maintenance or Decommissioned).
	MachinePhaseMaintenance MachinePhase = "Maintenance"
	// MachinePhaseError means the provider reports a fault. Reason and Message
	// carry the provider's own words for it.
	MachinePhaseError MachinePhase = "Error"
	// MachinePhaseUnknown means the provider could not be reached or reports no
	// state at all, so the mirrored state may be stale.
	MachinePhaseUnknown MachinePhase = "Unknown"
)

// MachinePowerState is the normalized power state of a machine. Empty means
// the provider does not report power at all.
type MachinePowerState string

const (
	MachinePowerStateOn  MachinePowerState = "On"
	MachinePowerStateOff MachinePowerState = "Off"
	// MachinePowerStateUnknown means the provider reports a state that maps
	// to neither On nor Off.
	MachinePowerStateUnknown MachinePowerState = "Unknown"
)

// +genclient
// +genclient:nonNamespaced
// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Provider",type="string",JSONPath=".spec.providerRef"
// +kubebuilder:printcolumn:name="Phase",type="string",JSONPath=".status.phase"
// +kubebuilder:printcolumn:name="Power",type="string",JSONPath=".status.powerState"
// +kubebuilder:printcolumn:name="Product",type="string",JSONPath=".status.hardware.product"
// +kubebuilder:printcolumn:name="Last Sync",type="date",JSONPath=".status.lastSyncTime"

// Machine is a read-only mirror of one physical machine in a bare metal
// provider's inventory. It is created, updated, and deleted exclusively by the
// platform's inventory sync; users cannot write it. Its name is
// "<providerRef>.<provider-side machine id>" (the NodeType naming convention):
// metal3 uses the BareMetalHost name, NICo the machine id.
// +k8s:openapi-gen=true
type Machine struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="machine spec is read-only"
	Spec   MachineSpec   `json:"spec,omitempty"`
	Status MachineStatus `json:"status,omitempty"`
}

func (a *Machine) GetConditions() agentstoragev1.Conditions {
	return a.Status.Conditions
}

func (a *Machine) SetConditions(conditions agentstoragev1.Conditions) {
	a.Status.Conditions = conditions
}

// MachineSpec holds the mirror's identity. The machine id lives in the
// object name; the spec only duplicates the provider reference for indexing.
type MachineSpec struct {
	// DisplayName is shown in the UI; providers fill it from their native
	// naming (metal3: the BareMetalHost name, NICo: the machine hostname).
	// +optional
	DisplayName string `json:"displayName,omitempty"`

	// ProviderRef is the NodeProvider whose inventory this machine mirrors.
	ProviderRef string `json:"providerRef,omitempty"`
}

// MachineConsoleStatus says whether the platform can open a machine's serial
// console.
type MachineConsoleStatus struct {
	// Supported is true when the machine's provider can open its serial console.
	Supported bool `json:"supported"`

	// Message says why the console is not supported, when it is not.
	// +optional
	Message string `json:"message,omitempty"`
}

// MachineStatus is the observed provider-side state of the machine.
type MachineStatus struct {
	// Phase is the machine's state at the provider, normalized across providers.
	// It says nothing about platform NodeClaims: the node-claim annotation
	// answers which claim, if any, holds the machine.
	// +optional
	Phase MachinePhase `json:"phase,omitempty"`

	// Reason is the provider's own name for the state behind the phase, kept
	// verbatim: a metal3 provisioning state or errorType, a NICo machine status
	// or health alert id.
	// +optional
	Reason string `json:"reason,omitempty"`

	// Message is what the provider says about it, when it says anything: a
	// metal3 errorMessage, a NICo alert or maintenance message.
	// +optional
	Message string `json:"message,omitempty"`

	// Conditions holds the sync conditions of the machine.
	// +optional
	Conditions agentstoragev1.Conditions `json:"conditions,omitempty"`

	// Hardware is the machine's discovered hardware inventory.
	// +optional
	Hardware *MachineHardware `json:"hardware,omitempty"`

	// System is the machine's observed runtime state (assigned addressing and
	// similar), as opposed to the physical inventory in Hardware.
	// +optional
	System *MachineSystem `json:"system,omitempty"`

	// PowerState is the machine's normalized power state: On, Off, or Unknown
	// when the provider reports a state that maps to neither (e.g. an error).
	// Empty when the provider does not report power at all.
	// +optional
	PowerState MachinePowerState `json:"powerState,omitempty"`

	// Console says whether the platform can open the machine's serial console
	// through machines/console. The provider fills it during inventory sync. Empty
	// when the provider does not offer serial consoles.
	// +optional
	Console *MachineConsoleStatus `json:"console,omitempty"`

	// LastSyncTime is when this state was last confirmed against the provider.
	// +optional
	LastSyncTime metav1.Time `json:"lastSyncTime,omitempty"`

	// Validation records the checks the platform ran on the machine, which
	// the Validated condition was decided from. The inventory sync keeps it,
	// as the provider knows nothing of it, but a machine the sync recreates
	// because its identity changed starts without it.
	// +optional
	Validation *MachineValidationStatus `json:"validation,omitempty"`
}

// MachineValidationStatus holds the results of a machine's validation: the
// in-band attempt, which runs a workload on the machine, and the last check
// against its machine validation profiles, which reads its BMC without
// running anything on it.
type MachineValidationStatus struct {
	// InBand is the machine's last in-band attempt, which runs on it the in-band
	// checks of the machine validation profiles that select it, in the validation
	// cluster of its NodeProvider's validation tier. It gates assigning the machine
	// to a tenant and using it for an instance.
	// +optional
	InBand *MachineInBandValidationStatus `json:"inBand,omitempty"`

	// OutOfBand is the machine's last check against its machine validation
	// profiles, which reads its BMC without running anything on it. It gates
	// picking the machine for a node type.
	// +optional
	OutOfBand *MachineOutOfBandValidationStatus `json:"outOfBand,omitempty"`

	// Group is the group a machine that passed its in-band attempt is held for,
	// set when a machine validation profile with target Group selects it. It
	// gates assigning the machine to a tenant and using it for an instance
	// until its result is Passed or Released. A machine that only group
	// profiles select passes the gates only once its result is Passed.
	// +optional
	Group *MachineGroupHoldStatus `json:"group,omitempty"`
}

// MachineGroupHoldStatus is where the group a machine is held for stands, as
// its MachineGroupValidation says.
type MachineGroupHoldStatus struct {
	// Name is the name of the MachineGroupValidation of the group.
	Name string `json:"name"`

	// Result is the result of the group for this machine: the result of the
	// last run when it tested the machine, else the result of the group.
	// +optional
	Result MachineGroupValidationResult `json:"result,omitempty"`

	// Message says what the group waits for, or how it ended.
	// +optional
	Message string `json:"message,omitempty"`

	// PreviousResult is, once Result is Released, what the group showed for
	// the machine when an admin released it.
	// +optional
	PreviousResult MachineGroupValidationResult `json:"previousResult,omitempty"`
}

// MachineOutOfBandValidationStatus is a machine's last check against its
// machine validation profiles.
type MachineOutOfBandValidationStatus struct {
	// ReadTime is when the settings behind the profile results were read. The
	// retry of a RebootRequired or ReadFailed profile counts from it.
	// +optional
	ReadTime *metav1.Time `json:"readTime,omitempty"`

	// Profiles holds one result per machine validation profile the machine
	// was checked against, by profile name. A profile that started selecting
	// the machine after this check has no entry, and does not count as
	// matched.
	// +optional
	// +listType=map
	// +listMapKey=name
	Profiles []MachineValidationProfileResult `json:"profiles,omitempty"`
}

// MachineInBandValidationStatus is a machine's in-band attempt.
type MachineInBandValidationStatus struct {
	// Result is where the attempt stands. Only Passed lets the machine be
	// assigned to a tenant or used for an instance on a provider with a
	// validation tier, and only once its group, if it is held for one, passed.
	// A pass of a machine that only group profiles select needs a group test
	// that tested the machine and passed.
	// +optional
	Result MachineInBandValidationResult `json:"result,omitempty"`

	// Message says what the attempt is doing, or why it ended as it did.
	// +optional
	Message string `json:"message,omitempty"`

	// Tier is the validation tier the attempt ran for.
	// +optional
	Tier string `json:"tier,omitempty"`

	// AttemptID identifies the attempt. The Certifications of any other attempt
	// are ignored.
	// +optional
	AttemptID string `json:"attemptID,omitempty"`

	// ClusterUID is the UID of the validation tenant cluster the attempt ran in.
	// +optional
	ClusterUID string `json:"clusterUID,omitempty"`

	// NodeName is the node the machine joined the validation cluster as.
	// +optional
	NodeName string `json:"nodeName,omitempty"`

	// StartTime is when the attempt started.
	// +optional
	StartTime *metav1.Time `json:"startTime,omitempty"`

	// JoinTime is when the attempt's node joined the validation cluster. The
	// setup of the Certification counts from it. Unset while the node joins, and
	// for an attempt that started on a node the machine already had there.
	// +optional
	JoinTime *metav1.Time `json:"joinTime,omitempty"`

	// FinishTime is when the attempt ended, unset while it runs.
	// +optional
	FinishTime *metav1.Time `json:"finishTime,omitempty"`

	// Namespace is the namespace of the validation cluster the attempt's
	// Certification runs in: the one the validation tier named when the attempt's
	// profiles were fixed. It does not change while the attempt lasts. Unset until
	// then.
	// +optional
	Namespace string `json:"namespace,omitempty"`

	// Certification is the NVIDIA Cluster Readiness Engine Certification the
	// attempt runs on the node, set once it is created. It runs the in-band checks
	// of the profiles in Profiles that could be set up, one after the other. The
	// attempt's result is the worst of its verdict and of every profile's result.
	// +optional
	Certification *MachineValidationCertification `json:"certification,omitempty"`

	// Profiles holds one result per machine validation profile whose in-band
	// check the attempt runs, by profile name. They are the profiles that selected
	// the machine when the attempt reached its setup. A later change to the
	// profiles that select the machine neither changes them nor starts a new
	// attempt. The attempt passes only if every one passed.
	// +optional
	// +listType=map
	// +listMapKey=name
	Profiles []MachineInBandValidationProfileResult `json:"profiles,omitempty"`

	// Rejoin tracks putting a machine that passed back into the validation
	// cluster after it was released. A rejoin runs no Certification.
	// +optional
	Rejoin *MachineValidationRejoin `json:"rejoin,omitempty"`

	// LeavingSince is when the platform started taking the machine out of the
	// validation cluster for a tenant that assigned or reserved it. Unset once
	// its validation NodeClaim is gone.
	// +optional
	LeavingSince *metav1.Time `json:"leavingSince,omitempty"`
}

// MachineInBandValidationProfileResult is what the in-band check of one
// machine validation profile came to in an attempt.
type MachineInBandValidationProfileResult struct {
	// Name is the machine validation profile this result is for.
	Name string `json:"name"`

	// UID is the UID of that profile when the attempt took it up.
	UID string `json:"uid"`

	// SpecHash is the hash of the profile's spec the check runs for. A profile
	// that changed since reads differently from one that did not, without the
	// result being touched.
	// +optional
	SpecHash string `json:"specHash,omitempty"`

	// TemplateHash is the hash of the certificationTemplate of the profile's
	// ConfigMap that the attempt's Certification was created from. It hashes the
	// template's content, so neither its formatting nor the rest of its ConfigMap
	// changes it. A changed template does not invalidate a pass, so this says
	// which template a pass was for. Unset for a check that was not set up.
	// +optional
	TemplateHash string `json:"templateHash,omitempty"`

	// Result is where the profile's check stands: Starting while the attempt's
	// Certification is set up, Running while it runs, and Passed, TestFailed or
	// SetupFailed once it ended. A profile that runs alone in the Certification
	// has its verdict. One of several is Passed when every category of the
	// profile passed, TestFailed when one of them recorded the node as failed,
	// and SetupFailed when none failed the node and one did not test it.
	// +optional
	Result MachineInBandValidationResult `json:"result,omitempty"`

	// Message says what the check is doing, or why it ended as it did.
	// +optional
	Message string `json:"message,omitempty"`

	// Categories holds the categories of the attempt's Certification that are
	// this profile's check, in the order the profile's template lists them, each
	// with its result once the Certification ended. Empty for a check that was
	// not set up.
	// +optional
	// +listType=atomic
	Categories []MachineInBandValidationCategoryResult `json:"categories,omitempty"`
}

// MachineInBandValidationCategoryResult is what one category of an attempt's
// Certification came to on the machine's node.
type MachineInBandValidationCategoryResult struct {
	// Domain is the category's domain in the profile's template.
	Domain string `json:"domain"`

	// Variant is the category's variant in the profile's template.
	Variant string `json:"variant"`

	// Result is Passed, TestFailed when the category recorded the node as failed,
	// or SetupFailed when it did not test the node: it ended without recording
	// the node, left the node out, or did not run. Unset until the attempt's
	// Certification ended.
	// +optional
	Result MachineInBandValidationResult `json:"result,omitempty"`

	// Message is the reason recorded for the node, or why the category did not
	// test it.
	// +optional
	Message string `json:"message,omitempty"`
}

// MachineValidationProfileResult is what one machine validation profile
// decided for a machine.
type MachineValidationProfileResult struct {
	// Name is the machine validation profile this result is for.
	Name string `json:"name"`

	// Result is the profile's result.
	Result MachineOutOfBandValidationResult `json:"result"`

	// Message says what the result means, naming the first setting that did not
	// match and both of its values, or what went wrong with the read.
	// +optional
	Message string `json:"message,omitempty"`

	// SpecHash is the hash of the profile's spec this result was decided for. A
	// profile that changed since reads differently from one that did not, without
	// the result itself being touched before the next check.
	// +optional
	SpecHash string `json:"specHash,omitempty"`

	// Groups mirrors the profile's groups, one result each, in the order the
	// profile declares them.
	// +optional
	// +listType=map
	// +listMapKey=name
	Groups []MachineValidationGroupResult `json:"groups,omitempty"`
}

// MachineValidationGroupResult is the result of one group of a profile,
// and names the BMC it was read from.
type MachineValidationGroupResult struct {
	// Name is the group's name in the profile.
	Name string `json:"name"`

	// Target is the component whose BMC was read.
	Target MachineValidationTarget `json:"target"`

	// Serial is the serial number the read was routed by. A group result exists
	// only for a group the controller tried to read, and the serial it routed by
	// is known before it sends anything, so this is always set. A machine with no
	// serial at all cannot be routed to and fails the whole profile as ReadFailed
	// with no group results.
	Serial string `json:"serial"`

	// Settings holds one result per setting of the group, in the order the group
	// declares them.
	// +optional
	// +listType=map
	// +listMapKey=name
	Settings []MachineValidationSettingResult `json:"settings,omitempty"`
}

// MachineValidationSettingResult is what one setting of a group read as.
type MachineValidationSettingResult struct {
	// Name is the setting's name in the profile.
	Name string `json:"name"`

	// Attribute is the setting's attribute in the profile, the name the BMC knows it by.
	// +optional
	Attribute string `json:"attribute,omitempty"`

	// Expected is the value the profile requires.
	Expected string `json:"expected"`

	// Current is the value the BMC reports, rendered as a string. Empty when the
	// attribute is missing or nothing was read.
	// +optional
	Current string `json:"current,omitempty"`

	// Staged is the value the BMC holds for the next reboot, from the Redfish
	// settings object of the resource the attribute lives in. Empty when the BMC
	// stages nothing for it.
	// +optional
	Staged string `json:"staged,omitempty"`

	// Result is the setting's result.
	Result MachineOutOfBandValidationSettingResult `json:"result"`
}

// MachineValidationCertification is the Certification of an in-band attempt.
type MachineValidationCertification struct {
	// Name is the Certification, in the attempt's namespace. It is cleared once
	// the Certification is deleted, a day after the attempt finished.
	// +optional
	Name string `json:"name,omitempty"`

	// StartTime is when the Certification was created.
	// +optional
	StartTime *metav1.Time `json:"startTime,omitempty"`

	// Report is the Certification's NCRE report, recorded with the attempt's
	// result. It stays after the Certification is deleted.
	// +optional
	Report *MachineValidationArtifact `json:"report,omitempty"`
}

// MachineValidationArtifact is a file an in-band attempt produced.
type MachineValidationArtifact struct {
	// Type is the media type of Data once decompressed, one of the
	// MachineValidationArtifactType constants.
	Type string `json:"type"`

	// Data is the artifact compressed with gzip, base64 encoded in JSON.
	Data []byte `json:"data"`
}

// MachineValidationRejoin is the state of a machine's rejoin to the validation
// cluster.
type MachineValidationRejoin struct {
	// StartTime is when the running rejoin started, unset while none runs.
	// +optional
	StartTime *metav1.Time `json:"startTime,omitempty"`

	// LastError is why the last rejoin failed.
	// +optional
	LastError string `json:"lastError,omitempty"`

	// LastFailureTime is when the last rejoin failed. The next one waits for a
	// backoff from it.
	// +optional
	LastFailureTime *metav1.Time `json:"lastFailureTime,omitempty"`
}

// MachineSystem is the machine's observed runtime state.
type MachineSystem struct {
	// Network is the machine's network runtime state.
	// +optional
	Network *MachineNetwork `json:"network,omitempty"`
}

// MachineNetwork is the machine's network runtime state.
type MachineNetwork struct {
	// Interfaces lists the machine's network interfaces and their current
	// addressing.
	// +optional
	Interfaces []MachineNetworkInterface `json:"interfaces,omitempty"`
}

// MachineNetworkInterface is one network interface of a machine.
type MachineNetworkInterface struct {
	// Name is the interface name when the provider reports it (e.g. enp1s0).
	// +optional
	Name string `json:"name,omitempty"`

	// MAC is the interface's hardware address.
	// +optional
	MAC string `json:"mac,omitempty"`

	// Primary marks the interface the machine's traffic goes through (NICo:
	// the primary interface; metal3: the PXE/provisioning interface).
	// +optional
	Primary bool `json:"primary,omitempty"`

	// IPs are the addresses currently assigned to the interface; empty for a
	// machine waiting unprovisioned in the pool.
	// +optional
	IPs []string `json:"ips,omitempty"`
}

// MachineHardware is the normalized hardware inventory of a machine.
type MachineHardware struct {
	// CPU aggregates all CPU capabilities of the machine (sockets, cores and
	// threads summed across every CPU entry in Capabilities).
	// +optional
	CPU *CPUResource `json:"cpu,omitempty"`

	// Memory aggregates all Memory capabilities of the machine (capacity
	// summed across every Memory entry in Capabilities).
	// +optional
	Memory *resource.Quantity `json:"memory,omitempty"`

	// Storage aggregates all Storage capabilities of the machine (capacity
	// summed across every Storage entry in Capabilities).
	// +optional
	Storage *resource.Quantity `json:"storage,omitempty"`

	// Capabilities lists the machine's discovered devices, one entry per
	// device model.
	// +optional
	Capabilities []MachineCapability `json:"capabilities,omitempty"`

	// Vendor is the machine's hardware vendor when the provider reports it.
	// +optional
	Vendor string `json:"vendor,omitempty"`

	// Product is the machine's product name when the provider reports it.
	// +optional
	Product string `json:"product,omitempty"`

	// Serial is the machine's serial number when the provider reports it.
	// +optional
	Serial string `json:"serial,omitempty"`
}

// MachineCapabilityType is the kind of device a MachineCapability describes.
type MachineCapabilityType string

const (
	MachineCapabilityCPU        MachineCapabilityType = "CPU"
	MachineCapabilityMemory     MachineCapabilityType = "Memory"
	MachineCapabilityGPU        MachineCapabilityType = "GPU"
	MachineCapabilityDPU        MachineCapabilityType = "DPU"
	MachineCapabilityNetwork    MachineCapabilityType = "Network"
	MachineCapabilityStorage    MachineCapabilityType = "Storage"
	MachineCapabilityInfiniBand MachineCapabilityType = "InfiniBand"
)

// MachineCapability describes one device model present in a machine.
type MachineCapability struct {
	// Type is the device kind.
	Type MachineCapabilityType `json:"type"`

	// Name is the device model name.
	// +optional
	Name string `json:"name,omitempty"`

	// Vendor is the device vendor.
	// +optional
	Vendor string `json:"vendor,omitempty"`

	// Count is how many devices of this model the machine has.
	// +optional
	Count int64 `json:"count,omitempty"`

	// Resources holds the device resources this capability provides, per
	// device kind (CPU topology for CPU entries, capacity for the rest).
	// +optional
	Resources *Resources `json:"resources,omitempty"`
}

// Resources describes what one capability entry provides. Which fields are
// set depends on the capability type.
type Resources struct {
	// Capacity is the per-device capacity when the provider reports one
	// (Memory size, GPU memory, disk size).
	// +optional
	Capacity *resource.Quantity `json:"capacity,omitempty"`

	// CPU topology fields, inlined; only set on CPU capabilities.
	CPUResource `json:",inline"`
}

// CPUResource describes CPU topology. On a CPU capability entry it covers all
// packages of that entry's model together (sockets is the package count,
// cores/threads are totals across them); MachineHardware.CPU is the sum over
// all CPU entries. Providers fill what they report (metal3: architecture and
// logical CPU count as threads; NICo: packages with per-package cores, and
// threads when scout provides them); zero means "not reported".
type CPUResource struct {
	// Architecture is the CPU architecture (e.g. x86_64, aarch64).
	// +optional
	Architecture string `json:"architecture,omitempty"`

	// Sockets is the number of CPU packages.
	// +optional
	Sockets int64 `json:"sockets,omitempty"`

	// Cores is the number of physical cores.
	// +optional
	Cores int64 `json:"cores,omitempty"`

	// Threads is the number of logical CPUs.
	// +optional
	Threads int64 `json:"threads,omitempty"`
}

// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object

// MachineList contains a list of Machine
type MachineList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Machine `json:"items"`
}

func init() {
	SchemeBuilder.Register(&Machine{}, &MachineList{})
}
