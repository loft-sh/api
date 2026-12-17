package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object

// +subresource-request
type NodeProviderExec struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              NodeProviderExecSpec   `json:"spec"`
	Status            NodeProviderExecStatus `json:"status,omitempty"`
}

type NodeProviderExecSpec struct {
	// Command is the action to perform.
	Command string               `json:"command"`
	Args    runtime.RawExtension `json:"args,omitempty"`
}

type NodeProviderExecStatus struct {
	// Result is the output of the executed command.
	Result runtime.RawExtension `json:"result,omitempty"`
}

type NodeProviderCalculateCostResult struct {
	Cost int64 `json:"cost"`
}

type NodeProviderTerraformValidateResult struct {
	Success bool   `json:"success"`
	Output  string `json:"output"`
}

type NamespacedNameArgs struct {
	Namespace string `json:"namespace"`
	Name      string `json:"name"`
}

type NodeProviderExecResult struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

type NodeProviderNICoDiagnosticsResult struct {
	// ReadTime is when the checks ran.
	ReadTime metav1.Time `json:"readTime"`

	// Checks are the checks in the order they ran.
	Checks []NodeProviderNICoDiagnosticsCheck `json:"checks"`

	// NICo is what the checks read from NICo.
	NICo NodeProviderNICoDiagnosticsSummary `json:"nico,omitempty"`
}

type NICoDiagnosticsCheckResult string

const (
	NICoDiagnosticsCheckPass NICoDiagnosticsCheckResult = "pass"
	NICoDiagnosticsCheckFail NICoDiagnosticsCheckResult = "fail"
	// NICoDiagnosticsCheckSkipped is a check that did not run: one it depends on failed, or it did not apply.
	NICoDiagnosticsCheckSkipped NICoDiagnosticsCheckResult = "skipped"
)

type NodeProviderNICoDiagnosticsCheck struct {
	ID     string                     `json:"id"`
	Name   string                     `json:"name"`
	Result NICoDiagnosticsCheckResult `json:"result"`

	// Detail is the value the check is about, such as the network mode.
	Detail string `json:"detail,omitempty"`

	// Cause is why the check failed, or why it did not apply.
	Cause string `json:"cause,omitempty"`
}

type NodeProviderNICoDiagnosticsSummary struct {
	SiteID      string `json:"siteId,omitempty"`
	SiteName    string `json:"siteName,omitempty"`
	NetworkMode string `json:"networkMode,omitempty"`

	// Machines counts the machines of the site. Unset when they could not be read.
	Machines *NodeProviderNICoDiagnosticsMachines `json:"machines,omitempty"`

	// SiteIPBlock is the site IP block as NICo returns it. Unset when none is configured or it could not be read.
	SiteIPBlock *NodeProviderNICoDiagnosticsIPBlock `json:"siteIPBlock,omitempty"`
}

type NodeProviderNICoDiagnosticsIPBlock struct {
	ID              string `json:"id,omitempty"`
	Name            string `json:"name,omitempty"`
	SiteID          string `json:"siteId,omitempty"`
	TenantID        string `json:"tenantId,omitempty"`
	RoutingType     string `json:"routingType,omitempty"`
	Prefix          string `json:"prefix,omitempty"`
	PrefixLength    int    `json:"prefixLength,omitempty"`
	ProtocolVersion string `json:"protocolVersion,omitempty"`
	Status          string `json:"status,omitempty"`
}

type NodeProviderNICoDiagnosticsMachines struct {
	Total int `json:"total"`
	Ready int `json:"ready"`
	Error int `json:"error"`
}
type NodeProviderNICoSiteInventoryResult struct {
	// ReadTime is when the machines were read from NICo.
	ReadTime metav1.Time `json:"readTime"`

	// InstanceTypesRead is false when the instance types could not be read. Instance types then carry no names.
	InstanceTypesRead bool `json:"instanceTypesRead"`

	// InstanceTypes are the instance types of the site, and those its machines name.
	InstanceTypes []NodeProviderNICoSiteInventoryInstanceType `json:"instanceTypes"`

	// Machines are the machines NICo lists for the site.
	Machines []NodeProviderNICoSiteInventoryMachine `json:"machines"`

	// Sync is how the provider's platform Machines follow NICo.
	Sync NodeProviderNICoSiteInventorySync `json:"sync"`

	// GoneMachines are platform Machines of the provider that NICo no longer lists.
	GoneMachines []NodeProviderNICoSiteInventoryGoneMachine `json:"goneMachines,omitempty"`
}

type NodeProviderNICoSiteInventoryInstanceType struct {
	ID   string `json:"id"`
	Name string `json:"name,omitempty"`

	// NodeTypes are the NodeTypes that select a machine of the instance type.
	NodeTypes []string `json:"nodeTypes,omitempty"`
}

type NICoSiteInventoryMachineFlag string

const (
	// NICoSiteInventoryFlagCleaningUp is a machine NICo reports InUse without an instance.
	NICoSiteInventoryFlagCleaningUp NICoSiteInventoryMachineFlag = "cleaningUp"
	// NICoSiteInventoryFlagHealthAlert is a machine NICo reports a health alert for.
	NICoSiteInventoryFlagHealthAlert NICoSiteInventoryMachineFlag = "healthAlert"
	// NICoSiteInventoryFlagNoInstanceType is a machine without an instance type.
	NICoSiteInventoryFlagNoInstanceType NICoSiteInventoryMachineFlag = "noInstanceType"
	// NICoSiteInventoryFlagNoNodeType is a machine no NodeType selects.
	NICoSiteInventoryFlagNoNodeType NICoSiteInventoryMachineFlag = "noNodeType"
	// NICoSiteInventoryFlagUnknownStatus is a machine whose NICo status is empty, Unknown or not one the platform knows.
	NICoSiteInventoryFlagUnknownStatus NICoSiteInventoryMachineFlag = "unknownStatus"
)

type NodeProviderNICoSiteInventoryMachine struct {
	ID       string `json:"id"`
	Hostname string `json:"hostname,omitempty"`

	// Status is the status NICo reports.
	Status string `json:"status,omitempty"`

	// AlertCount is the number of health alerts NICo reports.
	AlertCount int `json:"alertCount"`

	InstanceTypeID   string `json:"instanceTypeId,omitempty"`
	InstanceTypeName string `json:"instanceTypeName,omitempty"`

	// NodeTypes are the NodeTypes that select the machine.
	NodeTypes []string `json:"nodeTypes,omitempty"`

	// Machine is the name of the platform Machine. Unset until the machine sync created it.
	Machine string `json:"machine,omitempty"`

	// Phase is the phase of the platform Machine.
	Phase string `json:"phase,omitempty"`

	// NodeClaim is the NodeClaim that holds the platform Machine, as "<namespace>/<name>".
	NodeClaim string `json:"nodeClaim,omitempty"`

	Flags []NICoSiteInventoryMachineFlag `json:"flags,omitempty"`
}

type NodeProviderNICoSiteInventorySync struct {
	// Synced is false when a platform Machine of the provider is not in sync with NICo.
	Synced bool `json:"synced"`

	// Reason is why the machines are not in sync.
	Reason string `json:"reason,omitempty"`

	// LastSyncTime is the newest sync time of the provider's platform Machines. Unset when it has none.
	// The sync writes it at most once a minute for a machine that did not change.
	LastSyncTime *metav1.Time `json:"lastSyncTime,omitempty"`
}

type NICoSiteInventoryHeldBy string

const (
	// NICoSiteInventoryHeldByFinalizer is a Machine being deleted that the host validation finalizer holds.
	NICoSiteInventoryHeldByFinalizer NICoSiteInventoryHeldBy = "finalizer"
	// NICoSiteInventoryHeldByNetBoxSource is a Machine recorded from NetBox, which the machine sync leaves alone.
	NICoSiteInventoryHeldByNetBoxSource NICoSiteInventoryHeldBy = "netboxSource"
)

type NodeProviderNICoSiteInventoryGoneMachine struct {
	// Name is the name of the platform Machine.
	Name   string                  `json:"name"`
	Phase  string                  `json:"phase,omitempty"`
	HeldBy NICoSiteInventoryHeldBy `json:"heldBy"`
}

type NodeProviderNICoMachineArgs struct {
	// Machine is the id NICo has for the machine.
	Machine string `json:"machine"`
}

type NodeProviderNICoMachineResult struct {
	ID       string `json:"id"`
	Hostname string `json:"hostname,omitempty"`

	// Status is the status NICo reports.
	Status string `json:"status,omitempty"`

	// StatusSince is when the machine took the status. Unset when the status history of NICo does not say.
	StatusSince *metav1.Time `json:"statusSince,omitempty"`

	MaintenanceMessage string `json:"maintenanceMessage,omitempty"`

	InstanceTypeID   string `json:"instanceTypeId,omitempty"`
	InstanceTypeName string `json:"instanceTypeName,omitempty"`

	// NodeTypes are the NodeTypes that select the machine.
	NodeTypes []string `json:"nodeTypes,omitempty"`

	// Machine is the name of the platform Machine. Unset until the machine sync created it.
	Machine string `json:"machine,omitempty"`

	// BMC is unset when NICo returns no BMC data for the machine.
	BMC *NodeProviderNICoMachineBMC `json:"bmc,omitempty"`

	// BIOS is unset when NICo returns no hardware data for the machine.
	BIOS *NodeProviderNICoMachineBIOS `json:"bios,omitempty"`

	Interfaces []NodeProviderNICoMachineInterface `json:"interfaces,omitempty"`

	Health NodeProviderNICoMachineHealth `json:"health"`

	// History are the statuses NICo keeps for the machine, newest first.
	History []NodeProviderNICoMachineStatus `json:"history,omitempty"`

	UsedBy NodeProviderNICoMachineUsedBy `json:"usedBy"`
}

type NodeProviderNICoMachineBMC struct {
	IP  string `json:"ip,omitempty"`
	MAC string `json:"mac,omitempty"`
}

type NodeProviderNICoMachineBIOS struct {
	Version string `json:"version,omitempty"`
	Date    string `json:"date,omitempty"`
}

type NodeProviderNICoMachineInterface struct {
	MAC     string   `json:"mac,omitempty"`
	IPs     []string `json:"ips,omitempty"`
	Primary bool     `json:"primary,omitempty"`
}

type NodeProviderNICoMachineHealth struct {
	// Successes are the health checks NICo reports as passing.
	Successes []NodeProviderNICoMachineSuccess `json:"successes,omitempty"`

	// Alerts are the health checks NICo reports as failing.
	Alerts []NodeProviderNICoMachineAlert `json:"alerts,omitempty"`
}

type NodeProviderNICoMachineSuccess struct {
	ID     string `json:"id"`
	Target string `json:"target,omitempty"`
}

type NICoMachineAlertOn string

const (
	// NICoMachineAlertOnHost is an alert whose target is the BMC of the host.
	NICoMachineAlertOnHost NICoMachineAlertOn = "host"
	// NICoMachineAlertOnOther is an alert with another target, such as a DPU, or with none.
	NICoMachineAlertOnOther NICoMachineAlertOn = "other"
)

type NodeProviderNICoMachineAlert struct {
	ID      string             `json:"id"`
	On      NICoMachineAlertOn `json:"on"`
	Target  string             `json:"target,omitempty"`
	Message string             `json:"message,omitempty"`
}

type NodeProviderNICoMachineStatus struct {
	Status  string `json:"status"`
	Message string `json:"message,omitempty"`

	// Since is when the machine took the status.
	Since metav1.Time `json:"since"`
}

// NodeProviderNICoMachineUsedBy is what holds the machine. Every part is unset when the machine does not have it.
type NodeProviderNICoMachineUsedBy struct {
	// Tenant is the Tenant that owns the NodeClaim, or without a NodeClaim the Tenant the platform Machine
	// is assigned to. Unset for the platform.
	Tenant string `json:"tenant,omitempty"`

	// Project is the project of the NodeClaim.
	Project string `json:"project,omitempty"`

	// Consumer is what the NodeClaim provisions the machine for.
	Consumer *NodeProviderNICoMachineConsumer `json:"consumer,omitempty"`

	// NodeClaim is the NodeClaim that holds the platform Machine.
	NodeClaim *NodeProviderNICoMachineNodeClaim `json:"nodeClaim,omitempty"`

	// Instance is the NICo instance on the machine.
	Instance *NodeProviderNICoMachineInstance `json:"instance,omitempty"`

	// NICoTenantID is the id of the NICo tenant that owns the instance.
	NICoTenantID string `json:"nicoTenantId,omitempty"`
}

type NICoMachineConsumerKind string

const (
	// NICoMachineConsumerCluster is a NodeClaim that joins the machine to a cluster as a node.
	NICoMachineConsumerCluster NICoMachineConsumerKind = "cluster"
	// NICoMachineConsumerHostValidation is the NodeClaim of the platform that joins the machine to the validation cluster.
	NICoMachineConsumerHostValidation NICoMachineConsumerKind = "hostValidation"
	// NICoMachineConsumerInstance is a NodeClaim that joins no cluster: an instance launched in the project.
	NICoMachineConsumerInstance NICoMachineConsumerKind = "instance"
)

type NodeProviderNICoMachineConsumer struct {
	Kind NICoMachineConsumerKind `json:"kind"`

	// Name is the name of the consumer in the project: the cluster, or the NodeClaim for an instance.
	Name string `json:"name"`

	// DisplayName is the display name of an instance.
	DisplayName string `json:"displayName,omitempty"`

	// NodePool is the node pool of the cluster the NodeClaim belongs to.
	NodePool string `json:"nodePool,omitempty"`

	// ControlPlane is true when the machine is a control plane node of the cluster.
	ControlPlane bool `json:"controlPlane,omitempty"`
}

type NodeProviderNICoMachineNodeClaim struct {
	Namespace string `json:"namespace"`
	Name      string `json:"name"`

	// Phase is the phase of the NodeClaim. Unset when the NodeClaim the platform Machine names does not exist.
	Phase string `json:"phase,omitempty"`
}

type NodeProviderNICoMachineInstance struct {
	ID     string `json:"id"`
	Name   string `json:"name,omitempty"`
	Status string `json:"status,omitempty"`

	// IPs are the addresses of the interfaces of the instance.
	IPs []string `json:"ips,omitempty"`

	// Error is why the instance could not be read. ID, Name and Status are then what NICo reports with the machine.
	Error string `json:"error,omitempty"`
}

type NodeClaimData struct {
	// UserData that should be used to start the node.
	UserData string `json:"userData,omitempty"`

	// Outputs of the network environment.
	Outputs []byte `json:"outputs,omitempty"`

	// Terraform state of the node claim.
	State []byte `json:"state,omitempty"`

	// Operations that were applied to the node claim.
	Operations map[string]*Operation `json:"operations,omitempty"`
}

type NetworkEnvironmentData struct {
	// Outputs of the network environment.
	Outputs []byte `json:"outputs,omitempty"`

	// Terraform state of the network environment.
	State []byte `json:"state,omitempty"`

	// Operations that were applied to the network environment.
	Operations map[string]*Operation `json:"operations,omitempty"`
}

const (
	OperationDrift   = "drift"
	OperationApply   = "apply"
	OperationDestroy = "destroy"
)

type OperationPhase string

const (
	OperationPhaseRunning OperationPhase = "Running"
	OperationPhaseSuccess OperationPhase = "Success"
	OperationPhaseFailed  OperationPhase = "Failed"
)

type Operation struct {
	// StartTimestamp of the operation.
	StartTimestamp metav1.Time `json:"startTimestamp,omitempty"`

	// EndTimestamp of the operation.
	EndTimestamp metav1.Time `json:"endTimestamp,omitempty"`

	// Phase of the operation.
	Phase OperationPhase `json:"phase,omitempty"`

	// Logs of the operation.
	Logs []byte `json:"logs,omitempty"`

	// Error of the operation.
	Error string `json:"error,omitempty"`
}
