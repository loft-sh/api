package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object

// MachineNetworkMetrics are recent network samples of a machine's DPUs: the latency and loss of
// their pings to the other DPUs, and the packets and drops of their ports. A tenant reads them for
// the machines its tenant holds. Read-only; the platform reads the metrics store on every get.
// +subresource-request
type MachineNetworkMetrics struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Status MachineNetworkMetricsStatus `json:"status,omitempty"`
}

// MachineNetworkMetricsStatus holds the series of the machine's DPUs over the requested window.
type MachineNetworkMetricsStatus struct {
	// Source names the system the samples come from, such as NICo DPU telemetry.
	// +optional
	Source string `json:"source,omitempty"`

	// TelemetryNamespace names the family of the series, such as NICo/DPU.
	// +optional
	TelemetryNamespace string `json:"telemetryNamespace,omitempty"`

	// RetrievedAt is when the platform read the samples.
	RetrievedAt metav1.Time `json:"retrievedAt"`

	// WindowSeconds is how far back from RetrievedAt the samples go.
	WindowSeconds int64 `json:"windowSeconds"`

	// StepSeconds is the time between two samples of a series.
	StepSeconds int64 `json:"stepSeconds"`

	// DPUs are the source's IDs of the machine's DPUs.
	// +optional
	DPUs []string `json:"dpus,omitempty"`

	// Series are the samples per DPU, and per port for the packet series. A DPU that reported
	// nothing in the window has none.
	// +optional
	Series []MachineNetworkSeries `json:"series,omitempty"`
}

// MachineNetworkSeries is one metric of one DPU over the window.
type MachineNetworkSeries struct {
	// Name is latency, packet-loss, rx-packets, tx-packets, rx-drops or tx-drops.
	Name string `json:"name"`

	// Category is Performance (latency, packet-loss) or Packet (packets and drops of a port).
	Category string `json:"category"`

	// Unit of the values: ms, percent or packets/s.
	Unit string `json:"unit"`

	// Source is the metric the series is computed from.
	Source string `json:"source"`

	// DPU is the source's ID of the DPU the series is about.
	DPU string `json:"dpu"`

	// Device is the DPU port of a packet series, such as p0. Empty for the others.
	// +optional
	Device string `json:"device,omitempty"`

	// Samples are the values over the window, oldest first.
	// +optional
	Samples []MachineNetworkSample `json:"samples,omitempty"`
}

// MachineNetworkSample is one value of a series.
type MachineNetworkSample struct {
	// Time of the sample.
	Time metav1.Time `json:"time"`

	// Value is a decimal number in the series' unit.
	Value string `json:"value"`
}
