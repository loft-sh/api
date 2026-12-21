// Package vclusterconfig contains configuration types for vCluster Platform features.
// These types are used for parsing vCluster YAML configuration and are imported by vcluster.
package vclusterconfig

import (
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/loft-sh/api/v5/pkg/vclusterconfig/constants"
)

// PlatformConfig holds the parts of vcluster.yaml that vCluster Platform acts on, gathered from
// the top-level, integrations and deploy sections.
type PlatformConfig struct {
	// Configures automatic sleep and wakeup of the cluster.
	Sleep *Sleep `json:"sleep,omitempty" yaml:"sleep,omitempty"`

	// Configures scheduled snapshots of the cluster.
	Snapshots *Snapshots `json:"snapshots,omitempty" yaml:"snapshots,omitempty"`

	// Configures automatic deletion of the cluster, and whether it can be deleted at all.
	Deletion *Deletion `json:"deletion,omitempty" yaml:"deletion,omitempty"`

	// Configures where vCluster finds the platform access key, and the project the cluster is imported into.
	Platform *Platform `json:"platform,omitempty" yaml:"platform,omitempty"`

	// Configures allocating a kube-vip virtual IP for the cluster from Netris. Read from integrations.netris.
	NetrisIntegration *NetrisIntegration `json:"netris,omitempty" yaml:"netris,omitempty"`

	// Configures registering the cluster in argo cd through a connector. Read from integrations.argoCD.
	ArgoCDIntegration *ArgoCDIntegration `json:"argoCD,omitempty"`

	// Defines the argo cd applications to create for the cluster. Read from deploy.argoCD.
	// Applications are only created when ArgoCDIntegration is enabled and has a connector.
	ArgoCDDeploy *ArgoCDDeploy `json:"deploy,omitempty"`

	// Configures connecting the cluster to a Platform observability connector, which delivers a
	// metrics-writer Secret into the cluster. Read from integrations.observability.
	ObservabilityIntegration *ObservabilityIntegration `json:"observability,omitempty" yaml:"observability,omitempty"`

	// Defines the stacks to deploy to the cluster, one StackInstance per entry. Read from deploy.stacks.
	Stacks []StackConfig `json:"stacks,omitempty"`
}

// NewDefaultPlatformConfig returns an empty platform config.
// All fields are optional and default to nil/zero values.
func NewDefaultPlatformConfig() *PlatformConfig {
	return &PlatformConfig{}
}

// Image holds the registry, repository and tag of a container image.
type Image struct {
	// Sets the registry of the container image, e.g. my-registry.com or ghcr.io. This setting can be globally
	// overridden via the controlPlane.advanced.defaultImageRegistry option. Empty means docker hub.
	Registry string `json:"registry,omitempty"`

	// Sets the repository of the container image, e.g. my-repo/my-image.
	Repository string `json:"repository,omitempty"`

	// Sets the tag of the container image, which is the default version.
	Tag string `json:"tag,omitempty"`
}

// Sleep holds configuration for automatically putting the cluster to sleep.
// This replaces sleepMode.
type Sleep struct {
	// Configures automatic sleep.
	Auto *SleepAuto `json:"auto,omitempty" yaml:"auto,omitempty"`
}

// SleepAuto holds configuration for automatic sleep and wakeup.
type SleepAuto struct {
	// Sets how long the cluster can be idle before workloads are automatically put to sleep.
	AfterInactivity Duration `json:"afterInactivity,omitempty" yaml:"afterInactivity,omitempty"`

	// Sets a cron schedule for when to sleep workloads.
	Schedule string `json:"schedule,omitempty" yaml:"schedule,omitempty"`

	// Configures the labels that exclude a workload from sleep. A workload that has any one of
	// these labels, with the same value, is not put to sleep.
	Exclude SleepAutoExclusion `json:"exclude,omitempty"`

	// Configures waking the cluster on a schedule.
	Wakeup *SleepAutoWakeup `json:"wakeup,omitempty" yaml:"wakeup,omitempty"`

	// Sets the time zone used for scheduled sleep operations. Defaults to UTC.
	// Accepts the same format as time.LoadLocation() in Go (https://pkg.go.dev/time#LoadLocation).
	// The value should be a location name corresponding to a file in the IANA Time Zone database, such as "America/New_York".
	// +optional
	Timezone string `json:"timezone,omitempty" yaml:"timezone,omitempty"`
}

// Duration allows for automatic Marshalling from strings like "1m" to a time.Duration.
type Duration string

// Parse the Duration to time.Duration.
func (d Duration) Parse() (time.Duration, error) {
	return time.ParseDuration(string(d))
}

// MarshalJSON implements Marshaler.
func (d Duration) MarshalJSON() ([]byte, error) {
	dur, err := time.ParseDuration(string(d))
	if err != nil {
		return nil, err
	}
	return json.Marshal(dur.String())
}

// UnmarshalJSON implements Marshaler.
func (d *Duration) UnmarshalJSON(b []byte) error {
	var v any
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}

	sval, ok := v.(string)
	if !ok {
		return errors.New("invalid duration")
	}

	// Support empty string value
	if sval == "" {
		sval = "0"
	}

	_, err := time.ParseDuration(sval)
	if err != nil {
		return err
	}
	*d = Duration(sval)
	return nil
}

// SleepAutoWakeup holds the cron schedule to wake workloads automatically.
type SleepAutoWakeup struct {
	// Sets a cron schedule for when to wake workloads.
	Schedule string `json:"schedule,omitempty" yaml:"schedule,omitempty"`
}

// SleepAutoExclusion holds conifiguration for excluding workloads from sleeping by label(s).
type SleepAutoExclusion struct {
	// Defines the labels that exclude a workload from sleep.
	Selector LabelSelector `json:"selector,omitempty"`
}

// LabelSelector holds labels to match against a workload's labels.
type LabelSelector struct {
	// Defines the labels to match, as key-value pairs.
	Labels map[string]string `json:"labels,omitempty"`
}

// Snapshots holds configuration for automatic vCluster snapshots.
// This replaces external.platform.autoSnapshot.
type Snapshots struct {
	// Configures automatic snapshots.
	// +optional
	Auto *SnapshotsAuto `json:"auto,omitempty" yaml:"auto,omitempty"`
}

// SnapshotsAuto holds automatic snapshot scheduling and retention configuration.
type SnapshotsAuto struct {
	// Sets the schedule for taking a cluster snapshot in Cron format, see https://en.wikipedia.org/wiki/Cron.
	// +optional
	Schedule string `json:"schedule,omitempty" yaml:"schedule,omitempty"`

	// Sets the time zone used for scheduled snapshot operations. Defaults to UTC.
	// Accepts the same format as time.LoadLocation() in Go (https://pkg.go.dev/time#LoadLocation).
	// The value should be a location name corresponding to a file in the IANA Time Zone database, such as "America/New_York".
	// +optional
	Timezone string `json:"timezone,omitempty" yaml:"timezone,omitempty"`

	// Configures how long snapshots will be kept.
	// +optional
	Retention *SnapshotRetention `json:"retention,omitempty" yaml:"retention,omitempty"`

	// Configures where the snapshot will be stored.
	// +optional
	Storage *SnapshotStorage `json:"storage,omitempty" yaml:"storage,omitempty"`
}

// SnapshotStorage holds snapshot storage configuration.
type SnapshotStorage struct {
	// Sets the type of storage service for a snapshot S3/OCI/Container, see https://www.vcluster.com/docs/vcluster/manage/backup-restore#store-snapshots-in-s3-buckets
	// +optional
	Type string `json:"type,omitempty"`

	// Configures storing snapshots in an S3-compatible bucket.
	// +optional
	S3 SnapshotStorageS3 `json:"s3,omitempty"`

	// Configures storing snapshots in OCI image registries.
	// +optional
	OCI SnapshotStorageOCI `json:"oci,omitempty"`

	// Configures storing snapshots as local files inside a vCluster container.
	// +optional
	Container SnapshotStorageContainer `json:"container,omitempty"`

	// Configures storing snapshots in Azure Blob Storage.
	// +optional
	Azure SnapshotStorageAzure `json:"azure,omitempty"`
}

// SnapshotStorageS3 holds S3 storage configuration.
type SnapshotStorageS3 struct {
	// Sets the URL of the storage service.
	// +optional
	Url string `json:"url,omitempty"`

	// Sets the secret with the S3 credentials, which should contain AWS_ACCESS_KEY_ID, AWS_SECRET_ACCESS_KEY, AWS_SESSION_TOKEN
	// +optional
	Credential *SnapshotSecretCredential `json:"credential,omitempty"`
}

// SnapshotStorageOCI holds OCI registry storage configuration.
type SnapshotStorageOCI struct {
	// Sets the OCI repository to store the snapshot in.
	// +optional
	Repository string `json:"repository,omitempty"`

	// Sets the secret with the OCI credentials.
	// +optional
	Credential *SnapshotSecretCredential `json:"credential,omitempty"`

	// Sets the username to authenticate with the OCI registry.
	// +optional
	Username string `json:"username,omitempty"`

	// Sets the password to authenticate with the OCI registry.
	// +optional
	Password string `json:"password,omitempty"`
}

// SnapshotStorageContainer holds container local storage configuration.
type SnapshotStorageContainer struct {
	// Sets the directory to store the snapshot in.
	// +optional
	Path string `json:"path,omitempty"`

	// Configures the volume to mount into the container to store the snapshot.
	// +optional
	Volume SnapshotStorageContainerVolume `json:"volume,omitempty"`
}

// SnapshotStorageAzure holds Azure Blob Storage configuration.
type SnapshotStorageAzure struct {
	// Sets the Azure Blob Storage URL in the format https://{account}.blob.core.windows.net/{container}/{path}.
	// +optional
	BlobURL string `json:"blobUrl,omitempty"`

	// Sets the secret with the Azure credentials. The secret should contain either:
	// AZURE_STORAGE_KEY (storage account access key), or
	// AZURE_TENANT_ID, AZURE_CLIENT_ID, AZURE_CLIENT_SECRET, AZURE_SUBSCRIPTION_ID, AZURE_RESOURCE_GROUP (service principal).
	// +optional
	Credential *SnapshotSecretCredential `json:"credential,omitempty"`
}

// SnapshotStorageContainerVolume holds volume mount configuration.
type SnapshotStorageContainerVolume struct {
	// Sets the name used to mount the volume.
	// +optional
	Name string `json:"name,omitempty"`

	// Sets the path of the volume mount.
	// +optional
	Path string `json:"path,omitempty"`
}

// SnapshotRetention holds snapshot retention configuration.
type SnapshotRetention struct {
	// Sets the number of days a snapshot will be kept.
	// +optional
	Period int `json:"period,omitempty"`

	// Sets the number of snapshots that can be taken.
	// +optional
	MaxSnapshots int `json:"maxSnapshots,omitempty"`
}

// SnapshotSecretCredential holds secret reference for credentials.
type SnapshotSecretCredential struct {
	// Sets the name of the secret with the credential.
	// +optional
	SecretName string `json:"secretName,omitempty"`

	// Sets the namespace of the secret with the credential.
	// +optional
	SecretNamespace string `json:"secretNamespace,omitempty"`
}

// Deletion holds configuration for automatic vCluster deletion.
// This replaces external.platform.autoDelete.
type Deletion struct {
	// Determines whether the cluster is prevented from being deleted.
	// +optional
	Prevent bool `json:"prevent,omitempty" yaml:"prevent,omitempty"`

	// Configures automatic deletion.
	// +optional
	Auto *DeletionAuto `json:"auto,omitempty" yaml:"auto,omitempty"`
}

// DeletionAuto holds automatic deletion configuration.
type DeletionAuto struct {
	// Sets after how long of inactivity the cluster will be deleted.
	// Uses Go duration format (e.g., "720h" for 30 days).
	// +optional
	AfterInactivity Duration `json:"afterInactivity,omitempty" yaml:"afterInactivity,omitempty"`
}

// Platform holds vCluster Platform specific configuration.
// This replaces the remaining fields from external.platform.
type Platform struct {
	// Configures where to find the platform access key and host. By default, vCluster will search in the following locations in this precedence:
	// * environment variable called LICENSE
	// * secret specified under platform.apiKey.secretName
	// * secret called "vcluster-platform-api-key" in the vCluster namespace
	APIKey PlatformAPIKey `json:"apiKey,omitempty"`

	// Sets the platform project the cluster should be imported to.
	// +optional
	Project string `json:"project,omitempty"`
}

// PlatformAPIKey defines where to find the platform access key. The secret key name doesn't matter as long as the secret only contains a single key.
type PlatformAPIKey struct {
	// Sets the name of the secret where the platform access key is stored. This defaults to vcluster-platform-api-key if undefined.
	// +optional
	SecretName string `json:"secretName,omitempty"`

	// Sets the namespace where the access key secret should be retrieved from. If this is not equal to the namespace
	// where the vCluster instance is deployed, you need to make sure vCluster has access to this other namespace.
	// +optional
	Namespace string `json:"namespace,omitempty"`

	// Determines whether to automatically create the necessary RBAC roles and role bindings to allow vCluster to read the secret specified
	// in the above namespace, if specified.
	// This defaults to true.
	// +optional
	CreateRBAC *bool `json:"createRBAC,omitempty"`
}

// NetrisIntegration holds netris integration configuration.
// This provides type safety for the previously untyped integrations.netris field.
type NetrisIntegration struct {
	// Determines whether the netris integration is enabled.
	// +optional
	Enabled bool `json:"enabled,omitempty"`

	// Sets the netris connector name.
	// +optional
	Connector string `json:"connector,omitempty"`

	// Configures kube-vip for netris.
	// +optional
	KubeVip NetrisKubeVipConfig `json:"kubeVip,omitempty"`
}

// NetrisKubeVipConfig holds kube-vip configuration for netris integration.
type NetrisKubeVipConfig struct {
	// Sets the server cluster name.
	// +optional
	ServerCluster string `json:"serverCluster,omitempty"`

	// Sets the bridge interface name.
	// +optional
	Bridge string `json:"bridge,omitempty"`

	// Sets the IP range for kube-vip.
	// +optional
	IPRange string `json:"ipRange,omitempty"`
}

// ArgoCDIntegration holds argo cd integration configuration.
type ArgoCDIntegration struct {
	// Determines whether the argo cd integration is enabled.
	// +optional
	Enabled bool `json:"enabled,omitempty"`

	// Sets the argo cd connector name.
	// +optional
	Connector string `json:"connector,omitempty"`

	// Configures the cluster entry that is registered in argo cd.
	// +optional
	Cluster *ArgoCDIntegrationCluster `json:"cluster,omitempty"`
}

// ArgoCDIntegrationCluster holds settings for the cluster entry that is registered in argo cd.
type ArgoCDIntegrationCluster struct {
	// Sets metadata on the argo cd cluster, so an ApplicationSet cluster generator can select it.
	// On Akuity, a key removed here stays on the cluster until it is removed in Akuity.
	// +optional
	Metadata ArgoCDClusterMetadata `json:"metadata,omitempty"`
}

// ArgoCDClusterMetadata holds the labels and annotations to set on the argo cd cluster.
// The platform's own loft.sh/project, loft.sh/vcluster-instance-name and loft.sh/vcluster-instance-namespace labels win over it.
type ArgoCDClusterMetadata struct {
	// Sets labels on the argo cd cluster.
	// +optional
	Labels map[string]string `json:"labels,omitempty"`

	// Sets annotations on the argo cd cluster.
	// +optional
	Annotations map[string]string `json:"annotations,omitempty"`
}

// ArgoCDDeploy holds argo cd deploy configuration.
type ArgoCDDeploy struct {
	// Defines the applications to deploy. This requires the argo cd integration to be enabled.
	// +optional
	Applications []ArgoCDApplication `json:"applications,omitempty"`
}

// StackConfig holds a single stack declaration in vcluster.yaml (deploy.stacks). Exactly one
// of Template or TemplateRef must be set: the stack definition inline, or a reference to a
// cluster-scoped StackTemplate. The shape mirrors the StackInstance spec.
type StackConfig struct {
	// Sets the stable identifier of the stack.
	Name string `json:"name"`

	// Sets the display name of the stack.
	// +optional
	DisplayName string `json:"displayName,omitempty"`

	// Sets the description of the stack.
	// +optional
	Description string `json:"description,omitempty"`

	// Defines the stack inline: parameter declarations and tasks, the same payload
	// a StackTemplate carries. Mutually exclusive with TemplateRef.
	// +optional
	Template *StackTemplateDefinitionConfig `json:"template,omitempty"`

	// References a cluster-scoped StackTemplate to resolve the tasks from.
	// Mutually exclusive with Template.
	// +optional
	TemplateRef *StackTemplateRefConfig `json:"templateRef,omitempty"`

	// Sets the values the template's tasks reference. Values the template does not
	// declare are still available to tasks, but get no default and are not validated.
	// +optional
	Parameters map[string]interface{} `json:"parameters,omitempty"`

	// Sets defaults that are applied to all tasks unless overridden per-task.
	// +optional
	Defaults *StackDefaultsConfig `json:"defaults,omitempty"`

	// Sets what happens to an application whose task is removed from the
	// resolved set. One of "Retain" (default) or "Prune".
	// +optional
	PrunePolicy string `json:"prunePolicy,omitempty"`
}

// StackTaskConfig holds one task in an inline stack. Each task carries exactly one typed
// payload: argoCDApplication or app.
type StackTaskConfig struct {
	// Sets the stable identifier of the task. DNS-label-safe, unique within the stack.
	Name string `json:"name"`

	// Lists task names that must be healthy before this task starts.
	// +optional
	DependsOn []string `json:"dependsOn,omitempty"`

	// Defines the argo cd application this task deploys. Exactly one of
	// ArgoCDApplication or App must be set.
	// +optional
	ArgoCDApplication *ArgoCDApplicationTaskConfig `json:"argoCDApplication,omitempty"`

	// Defines the platform app this task deploys. Exactly one of ArgoCDApplication or
	// App must be set.
	// +optional
	App *AppTaskConfig `json:"app,omitempty"`

	// Sets how long this task may take to become healthy, overriding
	// defaults.taskTimeout. Go duration string, for example "10m".
	// +optional
	Timeout string `json:"timeout,omitempty"`

	// Declares values captured from this task's deployed resources that later
	// tasks reference as {{ .Outputs.task.name }}.
	// +optional
	Outputs []StackTaskOutputConfig `json:"outputs,omitempty"`
}

// StackTaskOutputConfig declares one task output.
type StackTaskOutputConfig struct {
	// Sets the name of the output. Letters and digits only, unique within the task.
	Name string `json:"name"`

	// Reads the value from a Secret key on the destination cluster.
	// Exactly one of fromSecret or fromResource must be set.
	// +optional
	FromSecret *SecretOutputSourceConfig `json:"fromSecret,omitempty"`

	// Reads a single field from a resource on the destination cluster.
	// Exactly one of fromSecret or fromResource must be set.
	// +optional
	FromResource *ResourceOutputSourceConfig `json:"fromResource,omitempty"`
}

// SecretOutputSourceConfig names one Secret key on the destination cluster.
type SecretOutputSourceConfig struct {
	// Sets the namespace of the Secret. Must be a namespace this stack deploys into.
	Namespace string `json:"namespace"`

	// Sets the name of the Secret.
	Name string `json:"name"`

	// Sets the key inside the Secret's data.
	Key string `json:"key"`
}

// ResourceOutputSourceConfig names one field of one resource on the destination cluster.
type ResourceOutputSourceConfig struct {
	// Sets the API version of the resource, e.g. "v1" or "apps/v1".
	APIVersion string `json:"apiVersion"`

	// Sets the kind of the resource, e.g. "Service".
	Kind string `json:"kind"`

	// Sets the namespace of the resource. Must be a namespace this stack deploys into;
	// cluster-scoped resources cannot be read.
	Namespace string `json:"namespace"`

	// Sets the name of the resource.
	Name string `json:"name"`

	// Selects the field, in the kubectl template syntax, e.g.
	// "{.spec.clusterIP}". It must select exactly one scalar value.
	JSONPath string `json:"jsonPath"`
}

// ArgoCDApplicationTaskConfig is the argo cd application payload of a stack task. Exactly
// one of Template or TemplateRef must be set.
type ArgoCDApplicationTaskConfig struct {
	// Sets the inline argo cd application template definition. Mutually
	// exclusive with TemplateRef.
	// +optional
	Template map[string]interface{} `json:"template,omitempty"`

	// References an ArgoCDApplicationTemplate (per-application blueprint) by
	// name. Mutually exclusive with Template.
	// +optional
	TemplateRef *ArgoCDApplicationTemplateRefConfig `json:"templateRef,omitempty"`

	// Supplies values to the referenced template's declared parameters. Only
	// valid with TemplateRef; values for an inline template belong in the definition.
	// +optional
	Parameters map[string]interface{} `json:"parameters,omitempty"`
}

// ArgoCDApplicationTemplateRefConfig references a cluster-scoped ArgoCDApplicationTemplate.
type ArgoCDApplicationTemplateRefConfig struct {
	// Sets the name of the ArgoCDApplicationTemplate.
	// +optional
	Name string `json:"name,omitempty"`
}

// AppTaskConfig is the app payload of a stack task. Exactly one of Template or TemplateRef
// must be set.
type AppTaskConfig struct {
	// Sets the inline app definition, with metadata and a spec that carries the
	// chart plus a few instance fields (displayName, description, releaseName). Mutually
	// exclusive with TemplateRef.
	// +optional
	Template map[string]interface{} `json:"template,omitempty"`

	// References a named app by name and version. Mutually exclusive with Template.
	// +optional
	TemplateRef *AppInstanceTemplateRefConfig `json:"templateRef,omitempty"`

	// Supplies values to the referenced app. Only valid with TemplateRef; values
	// for an inline template belong in the definition.
	// +optional
	Parameters map[string]interface{} `json:"parameters,omitempty"`
}

// AppInstanceTemplateRefConfig references a named app.
type AppInstanceTemplateRefConfig struct {
	// Sets the name of the app to reference.
	// +optional
	Name string `json:"name,omitempty"`

	// Sets the version of the app to deploy. If empty, the latest version is deployed.
	// +optional
	Version string `json:"version,omitempty"`
}

// StackTemplateDefinitionConfig is an inline stack definition: the same payload a
// cluster-scoped StackTemplate carries, declared directly in vcluster.yaml.
type StackTemplateDefinitionConfig struct {
	// Declares the parameters the tasks may reference as {{ .Values.variable }}.
	// Values are supplied by the stack's parameters field.
	// +optional
	Parameters []StackParameterConfig `json:"parameters,omitempty"`

	// Defines the stack DAG.
	// +optional
	Tasks []StackTaskConfig `json:"tasks,omitempty"`

	// Selects which captured task outputs the stack exposes to its
	// users, under a public name. They are read through the stack instance's outputs
	// subresource.
	// +optional
	PublishedOutputs []StackPublishedOutputConfig `json:"publishedOutputs,omitempty"`
}

// StackPublishedOutputConfig exposes one captured task output under a public name.
type StackPublishedOutputConfig struct {
	// Sets the public name of the output. Unique within the stack; it may
	// differ from the task output's name.
	Name string `json:"name"`

	// Selects which task output to publish. It must name an existing task
	// and one of its declared outputs.
	FromTask StackPublishedOutputFromTaskConfig `json:"fromTask"`
}

// StackPublishedOutputFromTaskConfig names one declared output of one task.
type StackPublishedOutputFromTaskConfig struct {
	// Sets the task name.
	Task string `json:"task"`

	// Sets the output name declared on that task.
	Output string `json:"output"`
}

// StackTemplateRefConfig references a cluster-scoped StackTemplate.
type StackTemplateRefConfig struct {
	// Sets the name of the StackTemplate to reference.
	Name string `json:"name"`
}

// StackParameterConfig declares one parameter of an inline stack definition. It mirrors the
// platform's app parameter fields.
type StackParameterConfig struct {
	// Sets the path of the variable. Can be foo or foo.bar for nested objects.
	// +optional
	Variable string `json:"variable,omitempty"`

	// Sets the label to show for this parameter.
	// +optional
	Label string `json:"label,omitempty"`

	// Sets the description to show for this parameter.
	// +optional
	Description string `json:"description,omitempty"`

	// Sets the type of the parameter. Can be one of:
	// string, multiline, boolean, number and password
	// +optional
	Type string `json:"type,omitempty"`

	// Lists the options for this parameter, where each string represents a mutually exclusive choice.
	// +optional
	Options []string `json:"options,omitempty"`

	// Sets the minimum number if type is number.
	// +optional
	Min *int `json:"min,omitempty"`

	// Sets the maximum number if type is number.
	// +optional
	Max *int `json:"max,omitempty"`

	// Determines whether this parameter is required.
	// +optional
	Required bool `json:"required,omitempty"`

	// Sets the default value if none is specified.
	// +optional
	DefaultValue string `json:"defaultValue,omitempty"`

	// Sets the placeholder shown in the UI.
	// +optional
	Placeholder string `json:"placeholder,omitempty"`

	// Sets a regex that, if matched, rejects the input.
	// +optional
	Invalidation string `json:"invalidation,omitempty"`

	// Sets a regex that, if matched, allows the input.
	// +optional
	Validation string `json:"validation,omitempty"`

	// Sets the section where this app should be displayed. Apps with the same section name will be grouped together.
	// +optional
	Section string `json:"section,omitempty"`
}

// StackDefaultsConfig holds defaults applied to all tasks of a stack.
type StackDefaultsConfig struct {
	// Sets the default per-task timeout as a Go duration (e.g. "10m").
	// +optional
	TaskTimeout string `json:"taskTimeout,omitempty"`
}

// ArgoCDApplication holds argo cd application configuration.
type ArgoCDApplication struct {
	// Sets the stable identifier of the argo cd application. It is used to derive generated
	// ArgoCDApplication resource names and the final Argo CD application name.
	// +optional
	Name string `json:"name,omitempty"`

	// Sets the display name of the argo cd application.
	// +optional
	DisplayName string `json:"displayName,omitempty"`

	// Sets the target of the argo cd application. This can be "vCluster" or "host". Defaults to "vCluster".
	// +optional
	Target string `json:"target,omitempty"`

	// Sets the inline argo cd application definition. This requires the argo cd integration to be enabled.
	// +optional
	Inline map[string]interface{} `json:"inline,omitempty"`

	// Configures the argo cd application template to use. This requires the argo cd integration to be enabled.
	// +optional
	Template *ArgoCDApplicationTemplate `json:"template,omitempty"`
}

// ArgoCDApplicationTemplate references an ArgoCDApplicationTemplate resource by name, with the parameters to pass to it.
type ArgoCDApplicationTemplate struct {
	// Sets the name of the argo cd application template.
	// +optional
	Name string `json:"name,omitempty"`

	// Sets the parameters to pass to the argo cd application template.
	// +optional
	Parameters map[string]interface{} `json:"parameters,omitempty"`
}

// ObservabilityIntegration holds observability integration configuration.
// The integration is considered configured when both Enabled is true and Connector is set.
type ObservabilityIntegration struct {
	// Determines whether the observability integration is enabled.
	// Connector must also be set for the integration to be considered configured.
	// +optional
	Enabled bool `json:"enabled,omitempty"`

	// Sets the Platform observability connector to connect to.
	// Required when Enabled is true for the integration to be considered configured.
	// +optional
	Connector string `json:"connector,omitempty"`

	// Overrides where the metrics-writer Secret is delivered.
	// When unset, the shared default target is used: namespace "observability", name "metrics-writer".
	// +optional
	GatewaySecret *GatewaySecret `json:"gatewaySecret,omitempty"`
}

// GatewaySecret identifies a Secret delivery target by namespace and name.
type GatewaySecret struct {
	// Sets the namespace the Secret is delivered to.
	// Required when gatewaySecret is set.
	// +optional
	Namespace string `json:"namespace,omitempty"`
	// Sets the name of the delivered Secret.
	// Required when gatewaySecret is set.
	// +optional
	Name string `json:"name,omitempty"`
}

// hasConnector reports whether the connector names something the platform can resolve. Trimmed,
// because it resolves by exact name.
func (o *ObservabilityIntegration) hasConnector() bool {
	return strings.TrimSpace(o.Connector) != ""
}

func (o *ObservabilityIntegration) isConfigured() bool {
	return o != nil && o.Enabled && o.hasConnector()
}

// DeliveryTarget returns where the metrics-writer Secret should be delivered, and nil when nothing
// is delivered at all, which keeps "off" distinguishable from "default target". For a configured
// integration it returns the configured GatewaySecret, or the default target when none is set.
func (o *ObservabilityIntegration) DeliveryTarget() *GatewaySecret {
	if !o.isConfigured() {
		return nil
	}
	if o.GatewaySecret != nil {
		return o.GatewaySecret
	}
	return &GatewaySecret{
		Namespace: constants.DefaultObservabilityNamespace,
		Name:      constants.DefaultMetricsWriterSecretName,
	}
}
