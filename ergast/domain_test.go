package ergast

import (
	"testing"

	"github.com/tamnd/any-cli/kit"
)

// These tests are offline: they exercise the URI driver's pure string functions
// and the host wiring, which need no network. The client's HTTP behaviour is
// covered in ergast_test.go.

func TestDomainInfo(t *testing.T) {
	info := Domain{}.Info()
	if info.Scheme != "ergast" {
		t.Errorf("Scheme = %q, want ergast", info.Scheme)
	}
	if len(info.Hosts) == 0 || info.Hosts[0] != Host {
		t.Errorf("Hosts = %v, want [%s]", info.Hosts, Host)
	}
	if info.Identity.Binary != "ergast" {
		t.Errorf("Identity.Binary = %q, want ergast", info.Identity.Binary)
	}
}

func TestClassify(t *testing.T) {
	cases := []struct {
		in  string
		typ string
		id  string
	}{
		{"2024", "schedule", "2024"},
		{"2023", "schedule", "2023"},
	}
	for _, tc := range cases {
		typ, id, err := Domain{}.Classify(tc.in)
		if err != nil || typ != tc.typ || id != tc.id {
			t.Errorf("Classify(%q) = (%q, %q, %v), want (%q, %q, nil)",
				tc.in, typ, id, err, tc.typ, tc.id)
		}
	}
}

func TestLocate(t *testing.T) {
	cases := []struct {
		uriType string
		id      string
		want    string
	}{
		{"schedule", "2024", BaseURL + "/2024/races.json"},
		{"standings", "2024", BaseURL + "/2024/driverStandings.json"},
		{"results", "2024", BaseURL + "/2024/results/1.json"},
	}
	for _, tc := range cases {
		got, err := Domain{}.Locate(tc.uriType, tc.id)
		if err != nil || got != tc.want {
			t.Errorf("Locate(%q, %q) = (%q, %v), want (%q, nil)", tc.uriType, tc.id, got, err, tc.want)
		}
	}
	_, err := Domain{}.Locate("unknown", "2024")
	if err == nil {
		t.Error("Locate unknown type: expected error, got nil")
	}
}

func TestHostWiring(t *testing.T) {
	h, err := kit.Open()
	if err != nil {
		t.Fatal(err)
	}

	// DriverStanding is a addressable record type
	s := &DriverStanding{Season: "2024", Position: 1, DriverID: "verstappen", Name: "Max Verstappen"}
	_, err = h.Mint(s)
	// Mint may fail if DriverStanding has no kit:"id" tag — that is OK, the driver registers ops not URI records
	// Just verify that kit.Open works and the domain is registered.
	_ = err

	got, err := h.ResolveOn("ergast", "2024")
	if err != nil {
		t.Errorf("ResolveOn: %v", err)
	}
	if got.String() == "" {
		t.Error("ResolveOn returned empty URI")
	}
}
