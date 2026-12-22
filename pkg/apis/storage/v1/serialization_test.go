package v1

import (
	"encoding/json"
	"strings"
	"testing"
)

// omitempty never omits a struct, so a nested struct held by value is written out even when
// nothing was set, and the difference shows nowhere but in the serialized object. These pin which
// of the machine validation fields disappear when unset and which are there whatever happens.
func TestMachineValidationFieldsOmitWhatIsUnset(t *testing.T) {
	for _, test := range []struct {
		name    string
		object  any
		key     string
		present bool
	}{
		{
			name:   "a profile that selects no machine",
			object: MachineValidationProfileSpec{},
			key:    "machines",
		},
		{
			name:   "a provider whose machines are not validated out of band",
			object: NodeProviderNICo{Endpoints: &NICoEndpoints{API: ServiceEndpoint{URL: "https://nico.example.com"}}},
			key:    "bmcProxy",
		},
		{
			name:    "the REST API endpoint, which every endpoints block names",
			object:  NICoEndpoints{},
			key:     "api",
			present: true,
		},
		{
			name:   "a tenant that never reached its provider",
			object: TenantNICoStatus{},
			key:    "api",
		},
		{
			name:   "a machine never checked against a profile",
			object: MachineStatus{},
			key:    "validation",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			encoded, err := json.Marshal(test.object)
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.Contains(string(encoded), `"`+test.key+`"`); got != test.present {
				if test.present {
					t.Fatalf("%q is missing: %s", test.key, encoded)
				}
				t.Fatalf("%q is written although nothing set it: %s", test.key, encoded)
			}
		})
	}
}

func TestMachineNodeTypeKeepsSelectingNoMachineApartFromSelectingAll(t *testing.T) {
	for name, test := range map[string]struct {
		stored   string
		selector bool
	}{
		"no machines block":        {stored: `{}`},
		"a block with no selector": {stored: `{"machines":{}}`},
		"an empty selector":        {stored: `{"machines":{"selector":{}}}`, selector: true},
	} {
		t.Run(name, func(t *testing.T) {
			spec := MachineNodeTypeSpec{}
			if err := json.Unmarshal([]byte(test.stored), &spec); err != nil {
				t.Fatal(err)
			}
			encoded, err := json.Marshal(spec)
			if err != nil {
				t.Fatal(err)
			}
			var roundTrip MachineNodeTypeSpec
			if err := json.Unmarshal(encoded, &roundTrip); err != nil {
				t.Fatal(err)
			}
			if got := roundTrip.Machines.Selector != nil; got != test.selector {
				t.Fatalf("selector set = %t, want %t", got, test.selector)
			}
		})
	}
}

func TestMachineValidationProfileKeepsSelectingNoMachineApartFromSelectingAll(t *testing.T) {
	for name, test := range map[string]struct {
		stored   string
		selector bool
	}{
		"no machines block":        {stored: `{}`},
		"a block with no selector": {stored: `{"machines":{}}`},
		"an empty selector":        {stored: `{"machines":{"selector":{}}}`, selector: true},
	} {
		t.Run(name, func(t *testing.T) {
			spec := MachineValidationProfileSpec{}
			if err := json.Unmarshal([]byte(test.stored), &spec); err != nil {
				t.Fatal(err)
			}
			encoded, err := json.Marshal(spec)
			if err != nil {
				t.Fatal(err)
			}
			if string(encoded) != test.stored {
				t.Fatalf("stored %s, written back as %s", test.stored, encoded)
			}
			if got := spec.Machines != nil && spec.Machines.Selector != nil; got != test.selector {
				t.Fatalf("selector set = %t, want %t", got, test.selector)
			}
		})
	}
}
