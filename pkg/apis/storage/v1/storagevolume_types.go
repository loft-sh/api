package v1

import (
	"fmt"
	"strings"

	agentstoragev1 "github.com/loft-sh/agentapi/v5/pkg/apis/loft/storage/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/validation"
)

const (
	// StorageVolumeConditionTypeProvisioned is true once the vendor tenant, its credentials and the
	// volume exist.
	StorageVolumeConditionTypeProvisioned = "Provisioned"
	// StorageVolumeConditionTypeSynced is true when the vendor section has been written in full;
	// false names the keys the vendor refused on update, so their change was not applied.
	StorageVolumeConditionTypeSynced = "Synced"
	// StorageVolumeConditionTypeEncryptionMatched is false while the storage system reports the
	// volume's encryption at rest otherwise than spec.encrypted, as for an adopted volume or one on
	// a storage system that encrypts every volume. The volume stays usable. Absent while they agree.
	StorageVolumeConditionTypeEncryptionMatched = "EncryptionMatched"
	// StorageVolumeConditionTypeObjectReady is true once the storage's bucket and the tenant's S3
	// identity exist. Only present when spec.protocols lists s3, or while the storage gives up a
	// bucket it had; file access does not depend on it.
	StorageVolumeConditionTypeObjectReady = "ObjectReady"
)

var StorageVolumeConditions = []agentstoragev1.ConditionType{
	StorageVolumeConditionTypeProvisioned,
	StorageVolumeConditionTypeSynced,
	StorageVolumeConditionTypeEncryptionMatched,
	StorageVolumeConditionTypeObjectReady,
}

// StorageVolumePhase is where a StorageVolume is in its lifecycle.
type StorageVolumePhase string

const (
	StorageVolumePhasePending   StorageVolumePhase = "Pending"
	StorageVolumePhaseAvailable StorageVolumePhase = "Available"
	StorageVolumePhaseFailed    StorageVolumePhase = "Failed"
)

// StorageVolumeMountsProperty is the NodeClaim property that lists the StorageVolumes a machine
// outside a cluster mounts at boot as comma separated <storage>:<path> pairs, for example
// "datasets:/mnt/datasets,scratch:/mnt/scratch". The <storage>=<path> form is accepted too. A
// cluster's nodes never mount through it: a claim with spec.vClusterRef may not set it, and one
// that gets it from its NodeType or NodeProvider ignores it.
const StorageVolumeMountsProperty = "vcluster.com/storage-mounts"

// StorageVolumeClientOptionsProperty carries a machine's WEKA client-mode mount options, comma
// separated in the mount option grammar, for example "num_cores=1" or "net=udp". They set up the
// client container the host's first mount creates (its NIC, dedicated cores and pinned memory),
// which every later mount and csi-wekafs reuse, so they belong to the machine and not to the storage
// tier. Only client-mode keys are accepted; a storage's own options stay in its mount section. VAST
// mounts over NFS, which has no client container, so its mount script ignores the property.
const StorageVolumeClientOptionsProperty = "vcluster.com/storage-client-options"

// StorageVolumesAnnotation is the VirtualClusterInstance annotation that attaches StorageVolumes of
// the instance's tenant to its cluster, as an ordered, comma separated list of names, for example
// "datasets,scratch". The first volume that attaches gives the cluster its default StorageClass.
// The platform delivers the vendor's driver and a StorageClass per volume through a hidden platform
// stack the instance owns, which needs the apps license feature and an owner on the instance or its
// project. Removing a name detaches its volume. Only a write to the instance sets it: a template's
// instance metadata does not.
const StorageVolumesAnnotation = "vcluster.com/storage-volumes"

// ParseStorageVolumes parses a StorageVolumesAnnotation value into its names, in order. Spaces
// around a name are trimmed, and a blank value names none. An empty entry, a name that is not a
// valid object name and a name given twice are refused.
func ParseStorageVolumes(value string) ([]string, error) {
	if strings.TrimSpace(value) == "" {
		return nil, nil
	}
	parts := strings.Split(value, ",")
	names := make([]string, 0, len(parts))
	seen := map[string]bool{}
	for i, part := range parts {
		name := strings.TrimSpace(part)
		if name == "" {
			return nil, fmt.Errorf("entry %d is empty", i+1)
		}
		if errs := validation.IsDNS1123Subdomain(name); len(errs) > 0 {
			return nil, fmt.Errorf("%q is not a valid storage volume name: %s", name, strings.Join(errs, "; "))
		}
		if seen[name] {
			return nil, fmt.Errorf("%q is named twice", name)
		}
		seen[name] = true
		names = append(names, name)
	}
	return names, nil
}

// StorageVolumes returns the volumes the StorageVolumesAnnotation in annotations names.
func StorageVolumes(annotations map[string]string) ([]string, error) {
	return ParseStorageVolumes(annotations[StorageVolumesAnnotation])
}

// SetStorageVolumes sets the StorageVolumesAnnotation of obj to names, and removes it for none.
func SetStorageVolumes(obj metav1.Object, names ...string) {
	annotations := obj.GetAnnotations()
	if len(names) == 0 {
		if _, ok := annotations[StorageVolumesAnnotation]; ok {
			delete(annotations, StorageVolumesAnnotation)
			obj.SetAnnotations(annotations)
		}
		return
	}
	if annotations == nil {
		annotations = map[string]string{}
	}
	annotations[StorageVolumesAnnotation] = strings.Join(names, ",")
	obj.SetAnnotations(annotations)
}

// +genclient
// +genclient:nonNamespaced
// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object
// +kubebuilder:resource:scope=Cluster
// +kubebuilder:printcolumn:name="Status",type="string",JSONPath=".status.phase"
// +kubebuilder:printcolumn:name="Profile",type="string",JSONPath=".spec.profile"
// +kubebuilder:printcolumn:name="Size",type="string",JSONPath=".spec.size"
// +kubebuilder:subresource:status

// StorageVolume is storage of one tier assigned to one tenant. A platform admin creates it with a
// profile and a size and assigns it with the tenant.vcluster.com/exclusive-to label, like a
// NetworkEnvironment. The first StorageVolume of a tenant on a storage system creates the tenant's
// StorageAccount there unless an admin created it first; every StorageVolume is one volume (a
// filesystem on WEKA) the tenant's clusters and machines mount.
// +k8s:openapi-gen=true
type StorageVolume struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   StorageVolumeSpec   `json:"spec,omitempty"`
	Status StorageVolumeStatus `json:"status,omitempty"`
}

func (a *StorageVolume) GetConditions() agentstoragev1.Conditions {
	return a.Status.Conditions
}

func (a *StorageVolume) SetConditions(conditions agentstoragev1.Conditions) {
	a.Status.Conditions = conditions
}

func (a *StorageVolume) GetOwner() *UserOrTeam {
	return a.Spec.Owner
}

func (a *StorageVolume) SetOwner(userOrTeam *UserOrTeam) {
	a.Spec.Owner = userOrTeam
}

func (a *StorageVolume) GetAccess() []Access {
	return a.Spec.Access
}

func (a *StorageVolume) SetAccess(access []Access) {
	a.Spec.Access = access
}

// StorageVolumeSpec defines the storage a tenant gets.
type StorageVolumeSpec struct {
	// DisplayName is the name that should be displayed in the UI
	// +optional
	DisplayName string `json:"displayName,omitempty"`

	// Owner holds the owner of this object
	// +optional
	Owner *UserOrTeam `json:"owner,omitempty"`

	// Access holds the access rights for users and teams
	// +optional
	Access []Access `json:"access,omitempty"`

	// Profile names the StorageProfile the storage is created from. Immutable.
	Profile string `json:"profile"`

	// Size is the capacity of the volume. Growing it grows the vendor quota first and the volume
	// after; shrinking is passed to the vendor, which refuses it when used data does not fit.
	Size resource.Quantity `json:"size"`

	// Weka is this storage's copy of the profile's volume-level WEKA documents, filled from the
	// profile when the storage is created and editable per customer from then on, so a profile
	// change only affects storages created after it. Empty means the profile's documents apply.
	// Tenant-level documents live on the tenant's StorageAccount.
	// +optional
	Weka *WekaVolumeSection `json:"weka,omitempty"`

	// Vast is this storage's copy of the profile's volume-level VAST documents, filled and edited
	// like Weka.
	// +optional
	Vast *VastVolumeSection `json:"vast,omitempty"`

	// Protocols are the protocols the storage offers, recorded from its profile when the storage is
	// created next to its copy of the vendor section, so a later edit of the profile's protocols
	// only affects storages created after it. s3 here gives the storage a bucket over its volume.
	// Fixed once recorded. A storage created before the record existed gets it from its profile on
	// its next reconcile.
	// +optional
	Protocols []StorageProtocol `json:"protocols,omitempty"`

	// Import adopts a volume that exists already instead of creating it, and creates the tenant's
	// StorageAccount in import mode when it does not exist yet. The platform never deletes what it
	// did not create.
	// +optional
	Import bool `json:"import,omitempty"`

	// Encrypted creates the volume encrypted at rest. On WEKA the client encrypts on the host and
	// a KMS has to wrap the key; a storage the platform creates is refused without one. On VAST
	// encryption is the cluster's, for every view, and a storage the platform creates is refused
	// unless the cluster encrypts with an external key manager. It wins over an encrypted key in
	// the vendor section, and the two have to agree at creation. Set at creation only, and a later
	// change is never applied: on WEKA the Synced condition reports it; on VAST Synced does not,
	// and the EncryptionMatched condition reports only whether the storage system's encryption
	// differs from this field. An imported storage keeps the encryption the storage system reports,
	// unchecked against the KMS, and the EncryptionMatched condition reports where that differs
	// from this field.
	// +optional
	Encrypted bool `json:"encrypted,omitempty"`
}

// StorageVolumeStatus holds what the platform observed on the vendor side.
type StorageVolumeStatus struct {
	// Phase is the lifecycle phase.
	// +optional
	Phase StorageVolumePhase `json:"phase,omitempty"`

	// Reason is a machine readable reason for the phase.
	// +optional
	Reason string `json:"reason,omitempty"`

	// Message is a human readable message for the phase.
	// +optional
	Message string `json:"message,omitempty"`

	// Conditions holds several conditions the storage might be in
	// +optional
	Conditions agentstoragev1.Conditions `json:"conditions,omitempty"`

	// Provider is the vendor behind the storage, resolved from the profile's connector.
	// +optional
	Provider StorageProviderKind `json:"provider,omitempty"`

	// ConnectorRef is the connector the storage was provisioned on, resolved from the profile.
	// +optional
	ConnectorRef string `json:"connectorRef,omitempty"`

	// StorageAccount names the StorageAccount that owns the vendor tenant and identities the storage
	// lives in.
	// +optional
	StorageAccount string `json:"storageAccount,omitempty"`

	// Volume identifies the vendor-side objects that back the storage.
	// +optional
	Volume *StorageVolumeVendor `json:"volume,omitempty"`

	// Capacity is the last observed size, used and available capacity of the volume.
	// +optional
	Capacity *StorageVolumeCapacity `json:"capacity,omitempty"`

	// Applied holds the volume document last written, so a change in the spec can be diffed against
	// what the vendor has.
	// +optional
	Applied *StorageVolumeApplied `json:"applied,omitempty"`

	// CredentialsSecret names the Secret in the platform namespace that holds the vendor tenant's
	// administrative, CSI and mount identities. It belongs to the StorageAccount and is shared by the
	// StorageVolumes of one tenant on one storage system.
	// +optional
	CredentialsSecret string `json:"credentialsSecret,omitempty"`

	// Encrypted is whether the vendor reports the volume as encrypted at rest.
	// +optional
	Encrypted *bool `json:"encrypted,omitempty"`

	// UsedBy lists the clusters the storage is delivered to, then the machines that mount it. The
	// platform writes the clusters from what each cluster's storage stack delivers; the machines,
	// NodeClaims whose vcluster.com/storage-mounts property names the storage, are listed when it is
	// served, by namespace and name. A tenant reads only the consumers it can see, and at most the
	// first 100 of them.
	// +optional
	UsedBy []StorageVolumeUser `json:"usedBy,omitempty"`

	// UsedByCount is how many consumers usedBy holds before it is cut to 100 entries.
	// +optional
	UsedByCount int `json:"usedByCount,omitempty"`

	// Object is the S3 bucket over the volume, recorded once object access is ready. It stays
	// recorded for the delete when object access fails, and while the storage system still serves a
	// bucket the storage gives up; a tenant reads it only while ObjectReady is True. Only for a
	// storage whose spec.protocols lists s3.
	// +optional
	Object *StorageVolumeObject `json:"object,omitempty"`
}

// StorageVolumeUserKindCluster is the kind of a cluster in usedBy.
const StorageVolumeUserKindCluster = "VirtualClusterInstance"

// StorageVolumeUserKindMachine is the kind of a machine outside a cluster in usedBy: the NodeClaim
// it is requested with.
const StorageVolumeUserKindMachine = "NodeClaim"

// StorageVolumeUser is one consumer a storage volume is delivered to.
type StorageVolumeUser struct {
	// Kind is the consumer's kind, VirtualClusterInstance for a cluster and NodeClaim for a machine.
	Kind string `json:"kind"`

	// Namespace is the consumer's namespace, its project's namespace.
	// +optional
	Namespace string `json:"namespace,omitempty"`

	// Name is the consumer's name.
	Name string `json:"name"`

	// Project is the project the consumer belongs to, filled in when the volume is served.
	// +optional
	Project string `json:"project,omitempty"`

	// DisplayName is the consumer's display name, filled in when the volume is served to a caller
	// that can read the consumer.
	// +optional
	DisplayName string `json:"displayName,omitempty"`

	// StorageClass is the class claims in the cluster name to use the storage. Empty for a machine.
	// +optional
	StorageClass string `json:"storageClass,omitempty"`

	// Default is true when that class is the cluster's default StorageClass. False for a machine.
	// +optional
	Default bool `json:"default,omitempty"`
}

// StorageVolumeObject is where a storage's data is reached over S3.
type StorageVolumeObject struct {
	// Endpoint is the S3 endpoint URL: the connector's S3 endpoint, or on VAST without one, the
	// first VIP of the tenant's pool.
	// +optional
	Endpoint string `json:"endpoint,omitempty"`
	// Bucket is the bucket over the storage's volume.
	// +optional
	Bucket string `json:"bucket,omitempty"`
	// PathStyle is true when clients address the bucket in the path rather than the host name.
	// +optional
	PathStyle bool `json:"pathStyle,omitempty"`
}

// StorageVolumeVendor identifies the vendor objects behind a StorageVolume.
type StorageVolumeVendor struct {
	// Tenant is the vendor-side tenant name.
	// +optional
	Tenant string `json:"tenant,omitempty"`
	// TenantUID is the vendor-side tenant identifier.
	// +optional
	TenantUID string `json:"tenantUID,omitempty"`
	// Name is the vendor-side volume name, a filesystem on WEKA and the view path on VAST.
	// +optional
	Name string `json:"name,omitempty"`
	// UID is the vendor-side volume identifier.
	// +optional
	UID string `json:"uid,omitempty"`
	// CreatedByPlatform is false for an imported volume, which the platform never deletes.
	// +optional
	CreatedByPlatform bool `json:"createdByPlatform,omitempty"`
}

// StorageVolumeCapacity is the observed capacity of a volume.
type StorageVolumeCapacity struct {
	// +optional
	Size *resource.Quantity `json:"size,omitempty"`
	// +optional
	Used *resource.Quantity `json:"used,omitempty"`
	// +optional
	Available *resource.Quantity `json:"available,omitempty"`
}

// StorageVolumeApplied holds the vendor document last written.
type StorageVolumeApplied struct {
	// Volume is the volume document as written, platform-owned keys included.
	// +optional
	Volume *runtime.RawExtension `json:"volume,omitempty"`
}

// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object

// StorageVolumeList contains a list of StorageVolume
type StorageVolumeList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []StorageVolume `json:"items"`
}

func init() {
	SchemeBuilder.Register(&StorageVolume{}, &StorageVolumeList{})
}
