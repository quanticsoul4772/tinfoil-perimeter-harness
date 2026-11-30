package connconfig

import "testing"

// When the shipped connection config serves none of the SDK's hosts, a test-supplied config for the same preset
// that serves them is added and marked test-supplied (spec FR-017, decisions.md D-CL-01).
func TestTestSuppliedConfigWhenShippedServesNone(t *testing.T) {
	for _, tc := range []struct{ preset, host string }{
		{"tinfoil", "inference.tinfoil.sh"},
		{"aws_s3", "s3-external-1.amazonaws.com"},
	} {
		configs, err := ForHosts(tc.preset, []string{tc.host})
		if err != nil {
			t.Fatalf("%s: %v", tc.preset, err)
		}
		if len(configs) != 2 {
			t.Fatalf("%s: %d configs, want 2 (shipped, test-supplied)", tc.preset, len(configs))
		}
		if configs[0].Kind != Shipped || configs[1].Kind != TestSupplied {
			t.Fatalf("%s: kinds %q, %q; want %q, %q", tc.preset, configs[0].Kind, configs[1].Kind, Shipped, TestSupplied)
		}
		if ok, err := configs[0].Serves(tc.host); err != nil || ok {
			t.Fatalf("%s shipped config serves %s = %v, %v; want false", tc.preset, tc.host, ok, err)
		}
		if ok, err := configs[1].Serves(tc.host); err != nil || !ok {
			t.Fatalf("%s test-supplied config serves %s = %v, %v; want true", tc.preset, tc.host, ok, err)
		}
		if configs[1].Preset != tc.preset {
			t.Fatalf("test-supplied config is for preset %q, want %q", configs[1].Preset, tc.preset)
		}
	}
}

// A shipped config that serves the SDK's host is used alone.
func TestShippedConfigServingHostIsUsedAlone(t *testing.T) {
	configs, err := ForHosts("openai", []string{"api.openai.com"})
	if err != nil {
		t.Fatal(err)
	}
	if len(configs) != 1 || configs[0].Kind != Shipped {
		t.Fatalf("configs = %+v, want only the shipped config", configs)
	}
	if ok, err := configs[0].Serves("api.openai.com"); err != nil || !ok {
		t.Fatalf("shipped openai config serves api.openai.com = %v, %v; want true", ok, err)
	}
}

// A test-supplied config given in full: the Tinfoil SDK group uses connector/tinfoil's own credential slot
// (decisions.md D-IM-09), so the credential placeholder variant is bound the way the Perimeter's tinfoil connection
// binds it (spec FR-006, FR-017).
func TestSuppliedConfig(t *testing.T) {
	raw := []byte(`{"slots":[{"value":"TINFOIL_API_KEY","origin":"https://inference.tinfoil.sh","path":"/v1",` +
		`"header":"Authorization","prefix":"Bearer "}]}`)
	c, err := Supplied("tinfoil", raw)
	if err != nil {
		t.Fatal(err)
	}
	if c.Kind != TestSupplied || c.Preset != "tinfoil" || string(c.Raw) != string(raw) {
		t.Fatalf("config = %+v, want test-supplied tinfoil with the given raw config", c)
	}
	if ok, err := c.Serves("inference.tinfoil.sh"); err != nil || !ok {
		t.Fatalf("serves inference.tinfoil.sh = %v, %v; want true", ok, err)
	}
	if _, err := Supplied("tinfoil", []byte(`{"slots":[{"value":"","origin":"https://x"}]}`)); err == nil {
		t.Fatal("a config the Perimeter rejects was accepted")
	}
}

// ForHost: for a call whose host the shipped config does not claim, a test-supplied config for the same preset is the
// shipped config with each slot origin set to that host, so the credential slot is kept and "{origin}" operations are
// on that host (spec FR-006, FR-017; decisions.md D-IM-21).
func TestForHost(t *testing.T) {
	c, err := ForHost("aws_bedrock", "bedrock-runtime.us-east-1.amazonaws.com")
	if err != nil {
		t.Fatal(err)
	}
	if c.Kind != TestSupplied || c.Preset != "aws_bedrock" {
		t.Fatalf("config = %+v, want test-supplied aws_bedrock", c)
	}
	want := `{"slots":[{"origin":"https://bedrock-runtime.us-east-1.amazonaws.com","path":"/","sigv4":{"region":"us-east-1",` +
		`"secret":"secret_key","service":"bedrock","session":"session_token"},"value":"access_key"}]}`
	if string(c.Raw) != want {
		t.Fatalf("raw config\n%s\nwant\n%s", c.Raw, want)
	}
	if ok, err := c.Serves("bedrock-runtime.us-east-1.amazonaws.com"); err != nil || !ok {
		t.Fatalf("serves bedrock-runtime.us-east-1.amazonaws.com = %v, %v; want true", ok, err)
	}
	if ok, err := c.Serves("example.com"); err != nil || ok {
		t.Fatalf("serves example.com = %v, %v; want false (the shipped origin is replaced)", ok, err)
	}
}

// ForHost takes a host in any case (an SDK puts a member value such as harness-RequestRoute-v into the host): host
// names are case-insensitive and the Perimeter requires a lowercase slot origin.
func TestForHostLowercase(t *testing.T) {
	c, err := ForHost("s3", "harness-RequestRoute-v.example.com")
	if err != nil {
		t.Fatal(err)
	}
	if ok, err := c.Serves("harness-requestroute-v.example.com"); err != nil || !ok {
		t.Fatalf("serves harness-requestroute-v.example.com = %v, %v; want true", ok, err)
	}
}
