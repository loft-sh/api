package v1

import (
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
)

// +genclient
// +genclient:nonNamespaced
// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object

// SlurmTemplate holds the slurmTemplate information
// +k8s:openapi-gen=true
type SlurmTemplate struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   SlurmTemplateSpec   `json:"spec,omitempty"`
	Status SlurmTemplateStatus `json:"status,omitempty"`
}

func (a *SlurmTemplate) GetVersions() []VersionAccessor {
	var retVersions []VersionAccessor
	for _, v := range a.Spec.Versions {
		b := v
		retVersions = append(retVersions, &b)
	}

	return retVersions
}

func (a *SlurmTemplateVersion) GetVersion() string {
	return a.Version
}

func (a *SlurmTemplate) GetOwner() *UserOrTeam {
	return a.Spec.Owner
}

func (a *SlurmTemplate) SetOwner(userOrTeam *UserOrTeam) {
	a.Spec.Owner = userOrTeam
}

func (a *SlurmTemplate) GetAccess() []Access {
	return a.Spec.Access
}

func (a *SlurmTemplate) SetAccess(access []Access) {
	a.Spec.Access = access
}

// SlurmTemplateSpec holds the specification
type SlurmTemplateSpec struct {
	// DisplayName is the name that is shown in the UI
	// +optional
	DisplayName string `json:"displayName,omitempty"`

	// Description describes the slurm template
	// +optional
	Description string `json:"description,omitempty"`

	// Owner holds the owner of this object
	// +optional
	Owner *UserOrTeam `json:"owner,omitempty"`

	// Template holds the slurm template
	// +optional
	Template SlurmTemplateDefinition `json:"template,omitempty"`

	// Versions are different versions of the template that can be referenced as well
	// +optional
	Versions []SlurmTemplateVersion `json:"versions,omitempty"`

	// Access holds the access rights for users and teams
	// +optional
	Access []Access `json:"access,omitempty"`
}

type SlurmTemplateVersion struct {
	// Template holds the slurm template
	// +optional
	Template SlurmTemplateDefinition `json:"template,omitempty"`

	// Version is the version. Needs to be in X.X.X format.
	// +optional
	Version string `json:"version,omitempty"`
}

// SlurmTemplateDefinition is the body of a SlurmTemplate. Everything except slurmConf, nodeSets and
// partitions is fixed by the template; those three are filled by the merge step from the
// SlurmCluster and its SlurmNodeSet and SlurmPartition objects and are refused in a template body.
type SlurmTemplateDefinition struct {
	// The slurm template metadata
	// +kubebuilder:pruning:PreserveUnknownFields
	// +optional
	TemplateMetadata `json:"metadata,omitempty"`

	// InstanceTemplate holds the labels and annotations to stamp onto the SlurmCluster.
	// +optional
	InstanceTemplate SlurmClusterTemplateDefinition `json:"instanceTemplate,omitempty"`

	// SlurmVersion selects the Slurm version, which determines the chart version and the
	// default image tag, e.g. "26.05".
	// +optional
	SlurmVersion string `json:"slurmVersion,omitempty"`

	// Kubernetes is the tenant cluster the Slurm cluster runs in.
	// +optional
	Kubernetes SlurmKubernetes `json:"kubernetes,omitempty"`

	// Images are the worker, login and log sidecar images.
	// +optional
	Images SlurmImages `json:"images,omitempty"`

	// System places slurmctld, slurmrestd, the slurm-operator and its webhook, e.g. on the
	// tenant cluster's system node.
	// +optional
	System SlurmSystem `json:"system,omitempty"`

	// Worker holds the settings of every NodeSet's slurmd pods.
	// +optional
	Worker SlurmWorker `json:"worker,omitempty"`

	// Login configures the login nodes.
	// +optional
	Login SlurmLogin `json:"login,omitempty"`

	// Accounting runs slurmdbd backed by a MariaDB in the tenant cluster. Off unless enabled is true.
	// +optional
	Accounting SlurmAccounting `json:"accounting,omitempty"`

	// Storage are the volumes every Slurm cluster of this template gets.
	// +optional
	Storage SlurmStorage `json:"storage,omitempty"`

	// Defaults are the Slurm keys a SlurmCluster and its SlurmPartitions may override.
	// +optional
	Defaults SlurmDefaults `json:"defaults,omitempty"`

	// Health configures node health checks and how node health reaches Slurm. Template only.
	// +optional
	Health SlurmHealth `json:"health,omitempty"`

	// Hooks are prolog and epilog scripts run as root by slurmd around every job. Template only.
	// +optional
	Hooks SlurmHooks `json:"hooks,omitempty"`

	// Containers configures the enroot and pyxis container runtime on login and worker pods. Template only.
	// +optional
	Containers SlurmContainers `json:"containers,omitempty"`

	// SlurmConf sets allowlisted cluster-level slurm.conf keys. Merge output only.
	// +optional
	SlurmConf map[string]string `json:"slurmConf,omitempty"`

	// NodeSets are the groups of worker nodes. Merge output only.
	// +optional
	NodeSets []SlurmNodeSetDefinition `json:"nodeSets,omitempty"`

	// Partitions override allowlisted slurm.conf partition keys per rendered partition. Merge output only.
	// +optional
	Partitions map[string]SlurmPartitionDefinition `json:"partitions,omitempty"`
}

// SlurmClusterTemplateDefinition holds the slurm cluster template
type SlurmClusterTemplateDefinition struct {
	// The slurm cluster metadata
	// +kubebuilder:pruning:PreserveUnknownFields
	// +optional
	TemplateMetadata `json:"metadata,omitempty"`
}

// SlurmKubernetes is the tenant cluster a Slurm cluster runs in.
type SlurmKubernetes struct {
	// VirtualClusterTemplateRef is the VirtualClusterTemplate the tenant cluster is created from.
	VirtualClusterTemplateRef SlurmVirtualClusterTemplateRef `json:"virtualClusterTemplateRef"`

	// Parameters are passed to the tenant cluster as given, encoded as YAML.
	// +optional
	Parameters string `json:"parameters,omitempty"`
}

// SlurmVirtualClusterTemplateRef references a VirtualClusterTemplate.
type SlurmVirtualClusterTemplateRef struct {
	// Name of the VirtualClusterTemplate.
	Name string `json:"name"`

	// Version of the VirtualClusterTemplate. Empty selects the latest version at create.
	// +optional
	Version string `json:"version,omitempty"`
}

// SlurmImages are the container images of a Slurm cluster. Empty fields fall back to the defaults.
type SlurmImages struct {
	// Worker is the slurmd image of NodeSets without GPUs.
	// +optional
	Worker SlurmImage `json:"worker,omitempty"`

	// WorkerGPU is the slurmd image of NodeSets with GPUs.
	// +optional
	WorkerGPU SlurmImage `json:"workerGPU,omitempty"`

	// Login is the login image.
	// +optional
	Login SlurmImage `json:"login,omitempty"`

	// Logfile is the image of the Slinky log sidecar.
	// +optional
	Logfile SlurmImage `json:"logfile,omitempty"`

	// PullSecrets are Secrets in the tenant cluster's slurm namespace used to pull the images.
	// +optional
	PullSecrets []string `json:"pullSecrets,omitempty"`
}

// SlurmImage references a container image. Empty fields fall back to the defaults.
type SlurmImage struct {
	// Registry is the image registry, e.g. "ghcr.io".
	// +optional
	Registry string `json:"registry,omitempty"`

	// Repository is the image repository without the registry, e.g. "slinkyproject/slurmd".
	// +optional
	Repository string `json:"repository,omitempty"`

	// Tag is the image tag. Empty selects the default tag of the Slurm version.
	// +optional
	Tag string `json:"tag,omitempty"`
}

// SlurmSystem places the Slurm system pods.
type SlurmSystem struct {
	// NodeSelector of the pods. The charts add kubernetes.io/os: linux.
	// +optional
	NodeSelector map[string]string `json:"nodeSelector,omitempty"`

	// Tolerations of the pods.
	// +optional
	Tolerations []corev1.Toleration `json:"tolerations,omitempty"`

	// ExtraVolumes of the pods. hostPath is refused.
	// +optional
	ExtraVolumes []corev1.Volume `json:"extraVolumes,omitempty"`

	// ExtraVolumeMounts of the containers.
	// +optional
	ExtraVolumeMounts []corev1.VolumeMount `json:"extraVolumeMounts,omitempty"`
}

// SlurmWorker holds the settings of the slurmd pods of every NodeSet.
type SlurmWorker struct {
	// PodSecurityContext is the security context of the slurmd pods.
	// +optional
	PodSecurityContext *corev1.PodSecurityContext `json:"podSecurityContext,omitempty"`

	// SecurityContext is the security context of the slurmd container, merged over
	// the operator default.
	// +optional
	SecurityContext *corev1.SecurityContext `json:"securityContext,omitempty"`

	// Tolerations of the slurmd pods. Pool taints are added per NodeSet.
	// +optional
	Tolerations []corev1.Toleration `json:"tolerations,omitempty"`

	// Affinity of the slurmd pods.
	// +optional
	Affinity *corev1.Affinity `json:"affinity,omitempty"`

	// Resources of the slurmd container. An nvidia.com/gpu limit sets the GPU count of every NodeSet.
	// +optional
	Resources corev1.ResourceRequirements `json:"resources,omitempty"`

	// UpdateStrategy of the Slinky NodeSets.
	// +optional
	UpdateStrategy *SlurmNodeSetUpdateStrategy `json:"updateStrategy,omitempty"`

	// ExtraVolumes of the slurmd pods, e.g. a memory emptyDir for /dev/shm. hostPath is refused.
	// +optional
	ExtraVolumes []corev1.Volume `json:"extraVolumes,omitempty"`

	// ExtraVolumeMounts of the slurmd container.
	// +optional
	ExtraVolumeMounts []corev1.VolumeMount `json:"extraVolumeMounts,omitempty"`
}

// SlurmNodeSetUpdateStrategy is the update strategy of a Slinky NodeSet.
type SlurmNodeSetUpdateStrategy struct {
	// Type is RollingUpdate or OnDelete.
	// +optional
	Type string `json:"type,omitempty"`

	// RollingUpdate configures the RollingUpdate type.
	// +optional
	RollingUpdate *SlurmNodeSetRollingUpdate `json:"rollingUpdate,omitempty"`
}

// SlurmNodeSetRollingUpdate configures a rolling update.
type SlurmNodeSetRollingUpdate struct {
	// MaxUnavailable is the number or percentage of slurmd pods that may be down during the update.
	// +optional
	MaxUnavailable *intstr.IntOrString `json:"maxUnavailable,omitempty"`
}

// SlurmSessionAffinity is the session affinity of the login Service.
type SlurmSessionAffinity string

const (
	// SlurmSessionAffinityClientIP keeps a client on the same login pod.
	SlurmSessionAffinityClientIP SlurmSessionAffinity = "ClientIP"
	// SlurmSessionAffinityNone spreads connections across login pods.
	SlurmSessionAffinityNone SlurmSessionAffinity = "None"
)

// SlurmLogin configures the login nodes.
type SlurmLogin struct {
	// Replicas is the number of login pods. Defaults to 1.
	// +optional
	Replicas *int32 `json:"replicas,omitempty"`

	// NodeSelector places the login pods. The chart always adds kubernetes.io/os: linux.
	// +optional
	NodeSelector map[string]string `json:"nodeSelector,omitempty"`

	// Service configures the login Service.
	// +optional
	Service SlurmLoginService `json:"service,omitempty"`

	// PodSecurityContext is the security context of the login pods.
	// +optional
	PodSecurityContext *corev1.PodSecurityContext `json:"podSecurityContext,omitempty"`

	// SecurityContext is the security context of the login container.
	// +optional
	SecurityContext *corev1.SecurityContext `json:"securityContext,omitempty"`

	// Tolerations of the login pods.
	// +optional
	Tolerations []corev1.Toleration `json:"tolerations,omitempty"`

	// Affinity of the login pods.
	// +optional
	Affinity *corev1.Affinity `json:"affinity,omitempty"`

	// Resources of the login container.
	// +optional
	Resources corev1.ResourceRequirements `json:"resources,omitempty"`

	// ExtraVolumes of the login pods. hostPath is refused.
	// +optional
	ExtraVolumes []corev1.Volume `json:"extraVolumes,omitempty"`

	// ExtraVolumeMounts of the login container.
	// +optional
	ExtraVolumeMounts []corev1.VolumeMount `json:"extraVolumeMounts,omitempty"`
}

// SlurmLoginService configures the login Service.
type SlurmLoginService struct {
	// Type of the login Service, passed to the chart as given. Defaults to LoadBalancer.
	// +optional
	Type corev1.ServiceType `json:"type,omitempty"`

	// SessionAffinity of the login Service: ClientIP (default) or None.
	// +optional
	SessionAffinity SlurmSessionAffinity `json:"sessionAffinity,omitempty"`

	// Labels added to the login Service.
	// +optional
	Labels map[string]string `json:"labels,omitempty"`

	// Annotations added to the login Service, e.g. load balancer provider settings.
	// +optional
	Annotations map[string]string `json:"annotations,omitempty"`
}

// SlurmAccounting configures Slurm accounting (slurmdbd).
type SlurmAccounting struct {
	// Enabled runs slurmdbd. Defaults to false. Immutable.
	// +optional
	Enabled *bool `json:"enabled,omitempty"`

	// Deploy deploys a MariaDB in the tenant cluster. Defaulted to {} while enabled.
	// +optional
	Deploy *SlurmAccountingDeploy `json:"deploy,omitempty"`
}

// SlurmAccountingDeploy is the MariaDB the platform deploys for slurmdbd.
type SlurmAccountingDeploy struct {
	// Version is a MariaDB line from the supported table, e.g. "11.8". Defaults to the table
	// default. Immutable.
	// +optional
	Version string `json:"version,omitempty"`

	// Storage is the MariaDB data volume.
	// +optional
	Storage SlurmAccountingStorage `json:"storage,omitempty"`

	// Resources of the MariaDB container. Empty: requests cpu 250m, memory 1Gi. The InnoDB
	// buffer pool is 50% of limits.memory (at least 5M), 512M without a limit.
	// +optional
	Resources corev1.ResourceRequirements `json:"resources,omitempty"`

	// NodeSelector of the MariaDB, mariadb-operator and slurmdbd pods.
	// +optional
	NodeSelector map[string]string `json:"nodeSelector,omitempty"`

	// Tolerations of the MariaDB, mariadb-operator and slurmdbd pods.
	// +optional
	Tolerations []corev1.Toleration `json:"tolerations,omitempty"`

	// Labels of the MariaDB pod.
	// +optional
	Labels map[string]string `json:"labels,omitempty"`

	// Annotations of the MariaDB pod.
	// +optional
	Annotations map[string]string `json:"annotations,omitempty"`

	// SecurityContext of the MariaDB container.
	// +optional
	SecurityContext *corev1.SecurityContext `json:"securityContext,omitempty"`

	// PodSecurityContext of the MariaDB pod.
	// +optional
	PodSecurityContext *corev1.PodSecurityContext `json:"podSecurityContext,omitempty"`
}

// SlurmAccountingStorage is the MariaDB data PVC.
type SlurmAccountingStorage struct {
	// Size is a quantity. Defaults to 16Gi. May only grow.
	// +optional
	Size string `json:"size,omitempty"`

	// StorageClassName of the PVC. Empty selects the default class. Immutable.
	// +optional
	StorageClassName string `json:"storageClassName,omitempty"`
}

// SlurmStorage holds the volumes of a Slurm cluster.
type SlurmStorage struct {
	// Volumes are mounted on the pods their targets name. One is home, a claim mounted at /home.
	// +optional
	Volumes []SlurmVolume `json:"volumes,omitempty"`
}

// SlurmVolumeTarget is a group of pods a volume is mounted on.
type SlurmVolumeTarget string

const (
	// SlurmVolumeTargetLogin mounts the volume on the login pods.
	SlurmVolumeTargetLogin SlurmVolumeTarget = "login"
	// SlurmVolumeTargetWorker mounts the volume on the slurmd pods.
	SlurmVolumeTargetWorker SlurmVolumeTarget = "worker"
)

// SlurmVolume is one volume: exactly one of claim or ephemeral.
type SlurmVolume struct {
	// Name is a DNS-1123 label of at most 55 characters.
	Name string `json:"name"`

	// MountPath in the containers of the targets. Required except for home, which is mounted at /home.
	// +optional
	MountPath string `json:"mountPath,omitempty"`

	// Targets are the pods the volume is mounted on: login, worker.
	// +optional
	Targets []SlurmVolumeTarget `json:"targets,omitempty"`

	// Claim is one PersistentVolumeClaim per Slurm cluster, shared by every target pod.
	// +optional
	Claim *SlurmVolumeClaim `json:"claim,omitempty"`

	// Ephemeral is one generic ephemeral volume per pod, deleted with the pod.
	// +optional
	Ephemeral *SlurmVolumeEphemeral `json:"ephemeral,omitempty"`

	// TmpFS makes the volume the TmpFS of slurmd, so jobs may request --tmp. At most one volume.
	// +optional
	TmpFS bool `json:"tmpFS,omitempty"`
}

// SlurmVolumeClaim is a PersistentVolumeClaim shared by the pods of a Slurm cluster.
type SlurmVolumeClaim struct {
	// StorageClassName of the PVC. Empty selects the default class. Immutable.
	// +optional
	StorageClassName string `json:"storageClassName,omitempty"`

	// Size of the PVC, a quantity. May only grow. Required except for home, which defaults to 50Gi.
	// +optional
	Size string `json:"size,omitempty"`

	// AccessModes of the PVC. Defaults to [ReadWriteMany]. Immutable.
	// +optional
	AccessModes []corev1.PersistentVolumeAccessMode `json:"accessModes,omitempty"`
}

// SlurmVolumeEphemeral is a generic ephemeral volume per pod.
type SlurmVolumeEphemeral struct {
	// StorageClassName of the volume. Empty selects the default class.
	// +optional
	StorageClassName string `json:"storageClassName,omitempty"`

	// Size of the volume, a quantity.
	Size string `json:"size"`
}

// SlurmDefaults are the Slurm keys a SlurmCluster and its SlurmPartitions may override key by key.
type SlurmDefaults struct {
	// SlurmConf sets allowlisted cluster-level slurm.conf keys.
	// +optional
	SlurmConf map[string]string `json:"slurmConf,omitempty"`

	// Partitions set allowlisted partition keys per partition name.
	// +optional
	Partitions map[string]SlurmPartitionDefinition `json:"partitions,omitempty"`
}

// SlurmHealth configures node health checks and how node health reaches Slurm.
type SlurmHealth struct {
	// PropagatedNodeConditions are Kubernetes node condition types the Slinky operator turns into
	// Slurm drains while they are True. Unset: the NVSentinel GPU condition types. Types no node
	// reports are ignored.
	// +optional
	PropagatedNodeConditions []corev1.NodeConditionType `json:"propagatedNodeConditions,omitempty"`

	// Files are mounted read-only on every slurmd pod at /etc/slurm-health/files/<name>, mode 0755.
	// Files ending in .nhc are added to NHC's check directory next to the image's stock checks.
	// Readable by job users: never put secrets here.
	// +optional
	Files []SlurmFile `json:"files,omitempty"`

	// HealthCheck renders HealthCheckProgram and its interval. Unset: no health check.
	// +optional
	HealthCheck *SlurmHealthCheck `json:"healthCheck,omitempty"`
}

// SlurmHealthCheck configures the slurmd health check.
type SlurmHealthCheck struct {
	// Interval is HealthCheckInterval in seconds, 30 to 65535.
	Interval int32 `json:"interval"`

	// Timeout is HealthCheckTimeout in seconds. Defaults to 60; must be below interval.
	// +optional
	Timeout *int32 `json:"timeout,omitempty"`

	// NodeStates is HealthCheckNodeState. Defaults to [ANY].
	// +optional
	NodeStates []SlurmHealthCheckNodeState `json:"nodeStates,omitempty"`

	// Cycle adds CYCLE: spread runs across the interval instead of all nodes at once.
	// +optional
	Cycle bool `json:"cycle,omitempty"`

	// NHC runs the worker image's NHC. Exactly one of nhc or program.
	// +optional
	NHC *SlurmNHC `json:"nhc,omitempty"`

	// Program is an absolute path run instead of NHC: in the worker image, or /etc/slurm-health/files/<name>.
	// +optional
	Program string `json:"program,omitempty"`
}

// SlurmHealthCheckNodeState is one HealthCheckNodeState value.
type SlurmHealthCheckNodeState string

const (
	SlurmHealthCheckNodeStateAlloc          SlurmHealthCheckNodeState = "ALLOC"
	SlurmHealthCheckNodeStateAny            SlurmHealthCheckNodeState = "ANY"
	SlurmHealthCheckNodeStateIdle           SlurmHealthCheckNodeState = "IDLE"
	SlurmHealthCheckNodeStateMixed          SlurmHealthCheckNodeState = "MIXED"
	SlurmHealthCheckNodeStateNonDrainedIdle SlurmHealthCheckNodeState = "NONDRAINED_IDLE"
	SlurmHealthCheckNodeStateStartOnly      SlurmHealthCheckNodeState = "START_ONLY"
	SlurmHealthCheckNodeStateRebootOnly     SlurmHealthCheckNodeState = "REBOOT_ONLY"
)

// SlurmNHC runs NHC with a configuration from health.files.
type SlurmNHC struct {
	// Config is the name of the nhc.conf in health.files.
	Config string `json:"config"`
}

// SlurmHooks are prolog and epilog scripts run as root by slurmd.
type SlurmHooks struct {
	// Prolog scripts run as root on every allocated node at allocation (PrologFlags=Contain implies Alloc),
	// in list order. The first non-zero exit stops the rest, drains the node and requeues the job.
	// +optional
	Prolog []SlurmFile `json:"prolog,omitempty"`

	// Epilog scripts run as root on every node of the allocation at job end, in list order. Non-zero drains the node.
	// +optional
	Epilog []SlurmFile `json:"epilog,omitempty"`

	// PrologFlags are added to the platform's Contain.
	// +optional
	PrologFlags []SlurmPrologFlag `json:"prologFlags,omitempty"`

	// PrologTimeout in seconds, 5 to 300. Defaults to 30 while prolog scripts exist. Timeout drains and requeues.
	// +optional
	PrologTimeout *int32 `json:"prologTimeout,omitempty"`

	// EpilogTimeout in seconds, 5 to 3600. Defaults to 120 while epilog scripts exist. Timeout drains.
	// +optional
	EpilogTimeout *int32 `json:"epilogTimeout,omitempty"`
}

// SlurmPrologFlag is one PrologFlags value besides the platform's Contain.
type SlurmPrologFlag string

const (
	SlurmPrologFlagDeferBatch         SlurmPrologFlag = "DeferBatch"
	SlurmPrologFlagForceRequeueOnFail SlurmPrologFlag = "ForceRequeueOnFail"
	SlurmPrologFlagSerial             SlurmPrologFlag = "Serial"
	SlurmPrologFlagRunInJob           SlurmPrologFlag = "RunInJob"
	SlurmPrologFlagX11                SlurmPrologFlag = "X11"
)

// SlurmContainers holds container runtime configuration files.
type SlurmContainers struct {
	// Files are mounted read-only on login and worker pods at Path and are readable by job users.
	// Path is /etc/enroot/enroot.conf.d/<name>.conf or /usr/share/pyxis/pyxis.conf. Never put secrets here.
	// +optional
	Files []SlurmContainerFile `json:"files,omitempty"`
}

// SlurmContainerFile is a container runtime configuration file.
type SlurmContainerFile struct {
	// Path is the absolute file path in the pod.
	Path string `json:"path"`

	// Content is the file content.
	Content string `json:"content"`
}

// SlurmFile is a named file with inline content.
type SlurmFile struct {
	// Name is the file name: lowercase letters, digits, '.', '_', '-', at most 48 characters.
	Name string `json:"name"`

	// Content of the file. Scripts start with "#!".
	Content string `json:"content"`
}

// SlurmTemplateStatus holds the status
type SlurmTemplateStatus struct {
}

// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object

// SlurmTemplateList contains a list of SlurmTemplate
type SlurmTemplateList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []SlurmTemplate `json:"items"`
}

func init() {
	SchemeBuilder.Register(&SlurmTemplate{}, &SlurmTemplateList{})
}
