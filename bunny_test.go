package bunny

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/caddyserver/caddy/v2"
	"github.com/caddyserver/caddy/v2/caddyconfig/caddyfile"
	"github.com/libdns/bunny"
)

type testCase struct {
	input  string
	setenv string
	expect string
}

func TestUnmarshalCaddyFile(t *testing.T) {
	tests := []testCase{
		{
			input: `bunny {
				access_key A123
			}`,
			expect: "A123",
		}, {
			input: `bunny {
				access_key {env.BUNNY_ACCESS_KEY}
			}`,
			setenv: "321",
			expect: "321",
		}, {
			input:  `bunny 123`,
			expect: "123",
		},
	}

	for i, tc := range tests {
		t.Run(fmt.Sprintf("test case %d", i), func(t *testing.T) {
			dispenser := caddyfile.NewTestDispenser(tc.input)
			p := Provider{Provider: &bunny.Provider{}}

			err := p.UnmarshalCaddyfile(dispenser)
			if err != nil {
				t.Errorf("UnmarshalCaddyfile failed with %v", err)
				return
			}

			os.Setenv("BUNNY_ACCESS_KEY", tc.setenv)

			err = p.Provision(caddy.Context{})
			if err != nil {
				t.Errorf("Provision failed with %v", err)
				return
			}

			if tc.expect != p.Provider.AccessKey {
				t.Errorf("Expected AccessKey to be '%s' but got '%s'", tc.expect, p.Provider.AccessKey)
			}
		})
	}
}

func TestUnmarshalCaddyfileZoneIDs(t *testing.T) {
	tests := []struct {
		input  string
		expect []int
	}{
		{input: `bunny 123`, expect: nil},
		{input: `bunny 123 {
				zone_id 822960
			}`, expect: []int{822960}},
		{input: `bunny {
				access_key 123
				zone_id 823146 886712
			}`, expect: []int{823146, 886712}},
		{input: `bunny 123 {
				zone_id 1
				zone_id 2 3
			}`, expect: []int{1, 2, 3}},
	}

	for i, tc := range tests {
		t.Run(fmt.Sprintf("test case %d", i), func(t *testing.T) {
			p := Provider{Provider: &bunny.Provider{}}

			if err := p.UnmarshalCaddyfile(caddyfile.NewTestDispenser(tc.input)); err != nil {
				t.Fatalf("UnmarshalCaddyfile failed with %v", err)
			}
			if err := p.Provision(caddy.Context{}); err != nil {
				t.Fatalf("Provision failed with %v", err)
			}

			if !slices.Equal(tc.expect, p.Provider.ZoneIDs) {
				t.Errorf("Expected ZoneIDs %v but got %v", tc.expect, p.Provider.ZoneIDs)
			}
		})
	}
}

func TestUnmarshalCaddyfileInvalidZoneID(t *testing.T) {
	for i, input := range []string{
		"bunny 123 {\n zone_id\n}",
		"bunny 123 {\n zone_id abc\n}",
		"bunny 123 {\n zone_id 0\n}",
		"bunny 123 {\n zone_id -5\n}",
		"bunny 123 {\n zone_id 12 x\n}",
	} {
		t.Run(fmt.Sprintf("test case %d", i), func(t *testing.T) {
			p := Provider{Provider: &bunny.Provider{}}

			err := p.UnmarshalCaddyfile(caddyfile.NewTestDispenser(input))
			if err == nil {
				t.Fatalf("expected an error for %q, got ZoneIDs %v", input, p.Provider.ZoneIDs)
			}
			if strings.Contains(err.Error(), "abc") {
				t.Errorf("error echoes the invalid value: %v", err)
			}
		})
	}
}

func TestJSONZoneIDs(t *testing.T) {
	p := Provider{Provider: &bunny.Provider{}}
	if err := json.Unmarshal([]byte(`{"access_key":"123","zone_ids":[823146,886712]}`), &p); err != nil {
		t.Fatal(err)
	}
	if err := p.Provision(caddy.Context{}); err != nil {
		t.Fatalf("Provision failed with %v", err)
	}
	if !slices.Equal([]int{823146, 886712}, p.Provider.ZoneIDs) {
		t.Errorf("unexpected ZoneIDs %v", p.Provider.ZoneIDs)
	}

	out, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), `"zone_ids":[823146,886712]`) {
		t.Errorf("zone_ids missing from JSON: %s", out)
	}

	bad := Provider{Provider: &bunny.Provider{}}
	if err := json.Unmarshal([]byte(`{"access_key":"123","zone_ids":[0]}`), &bad); err != nil {
		t.Fatal(err)
	}
	if err := bad.Provision(caddy.Context{}); err == nil {
		t.Error("expected Provision to reject zone ID 0")
	}

	empty := Provider{Provider: &bunny.Provider{}}
	if err := json.Unmarshal([]byte(`{"access_key":"123","zone_ids":[]}`), &empty); err != nil {
		t.Fatal(err)
	}
	if err := empty.Provision(caddy.Context{}); err == nil || !strings.Contains(err.Error(), "zone_ids is empty") {
		t.Errorf("expected Provision to reject empty zone_ids, got %v", err)
	}
}
