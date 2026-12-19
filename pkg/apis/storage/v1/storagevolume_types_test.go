package v1

import (
	"slices"
	"strings"
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestParseStorageVolumes(t *testing.T) {
	for _, test := range []struct {
		name  string
		value string
		want  []string
		err   string
	}{
		{name: "unset", value: ""},
		{name: "blank", value: "  "},
		{name: "one", value: "datasets", want: []string{"datasets"}},
		{name: "ordered", value: "scratch,datasets", want: []string{"scratch", "datasets"}},
		{name: "spaces trimmed", value: " datasets , scratch ", want: []string{"datasets", "scratch"}},
		{name: "dotted name", value: "team.datasets", want: []string{"team.datasets"}},
		{name: "empty entry", value: "datasets,,scratch", err: "entry 2 is empty"},
		{name: "trailing comma", value: "datasets,", err: "entry 2 is empty"},
		{name: "leading comma", value: ",datasets", err: "entry 1 is empty"},
		{name: "twice", value: "datasets,scratch,datasets", err: `"datasets" is named twice`},
		{name: "twice after trimming", value: "datasets, datasets", err: `"datasets" is named twice`},
		{name: "upper case", value: "Datasets", err: `"Datasets" is not a valid storage volume name`},
		{name: "path separator", value: "data/sets", err: `"data/sets" is not a valid storage volume name`},
		{name: "mount pair", value: "datasets:/mnt/datasets", err: "is not a valid storage volume name"},
		{name: "too long", value: strings.Repeat("a", 254), err: "is not a valid storage volume name"},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := ParseStorageVolumes(test.value)
			if test.err != "" {
				if err == nil || !strings.Contains(err.Error(), test.err) {
					t.Fatalf("err = %v, want it to contain %q", err, test.err)
				}
				if got != nil {
					t.Fatalf("got %v next to an error", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !slices.Equal(got, test.want) {
				t.Fatalf("got %v, want %v", got, test.want)
			}
		})
	}
}

func TestSetStorageVolumes(t *testing.T) {
	obj := &metav1.ObjectMeta{Annotations: map[string]string{"other": "kept"}}
	SetStorageVolumes(obj, "datasets", "scratch")
	if got := obj.Annotations[StorageVolumesAnnotation]; got != "datasets,scratch" {
		t.Fatalf("annotation = %q", got)
	}
	names, err := StorageVolumes(obj.Annotations)
	if err != nil || !slices.Equal(names, []string{"datasets", "scratch"}) {
		t.Fatalf("round trip = %v, %v", names, err)
	}
	SetStorageVolumes(obj)
	if _, ok := obj.Annotations[StorageVolumesAnnotation]; ok || obj.Annotations["other"] != "kept" {
		t.Fatalf("annotations after clearing = %v", obj.Annotations)
	}

	empty := &metav1.ObjectMeta{}
	SetStorageVolumes(empty)
	if empty.Annotations != nil {
		t.Fatalf("clearing an object without annotations wrote %v", empty.Annotations)
	}
}
