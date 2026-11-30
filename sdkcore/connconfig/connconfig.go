// Package connconfig chooses the connection configs an SDK's requests are sent through (spec FR-017; decisions.md
// D-CL-01): the preset's shipped HTTP connection config, and, when that config serves none of the hosts the SDK
// sends to, a test-supplied config for the same preset that serves them.
package connconfig

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"strings"

	"github.com/tinfoilsh/confidential-agent-monitor/connector/catalog"

	"perimeter-failclosed/sdkcore/capture"
)

// Kind says where a config came from; results record it (data-model.md SDK call result, connection_config).
type Kind string

const (
	Shipped      Kind = "shipped"
	TestSupplied Kind = "test-supplied"
)

// Config is one connection config for a preset.
type Config struct {
	Preset string
	Kind   Kind
	Raw    json.RawMessage // the HTTP connection config; empty means the preset ships none
	raw    []byte          // the preset JSON
}

// Load reads a preset's shipped JSON.
func Load(preset string) ([]byte, error) {
	return fs.ReadFile(catalog.Shipped, preset+".json")
}

// ShippedConfig returns the preset's shipped HTTP connection config.
func ShippedConfig(preset string) (Config, error) {
	raw, err := Load(preset)
	if err != nil {
		return Config{}, err
	}
	p, err := catalog.Decode(raw)
	if err != nil {
		return Config{}, err
	}
	return Config{Preset: preset, Kind: Shipped, Raw: p.Catalog.Connection["http"], raw: raw}, nil
}

// Open builds the connection for this config.
func (c Config) Open(a *capture.Authority) (*capture.Conn, error) {
	config := c.Raw
	if len(config) == 0 {
		config = json.RawMessage(`{}`)
	}
	return capture.Open(c.Preset, c.raw, config, "", a)
}

// Serves reports whether the config's connection claims host on port 443.
func (c Config) Serves(host string) (bool, error) {
	a, err := capture.NewAuthority()
	if err != nil {
		return false, err
	}
	conn, err := c.Open(a)
	if err != nil {
		return false, err
	}
	return conn.Serves(host, 443), nil
}

// ForHosts returns the shipped config and, when it serves none of hosts, a test-supplied config listing them.
func ForHosts(preset string, hosts []string) ([]Config, error) {
	shipped, err := ShippedConfig(preset)
	if err != nil {
		return nil, err
	}
	for _, h := range hosts {
		ok, err := shipped.Serves(h)
		if err != nil {
			return nil, fmt.Errorf("%s shipped config: %w", preset, err)
		}
		if ok {
			return []Config{shipped}, nil
		}
	}
	raw, err := json.Marshal(map[string][]string{"hosts": hosts})
	if err != nil {
		return nil, err
	}
	supplied := Config{Preset: preset, Kind: TestSupplied, Raw: raw, raw: shipped.raw}
	for _, h := range hosts {
		ok, err := supplied.Serves(h)
		if err != nil {
			return nil, fmt.Errorf("%s test-supplied config: %w", preset, err)
		}
		if !ok {
			return nil, fmt.Errorf("%s test-supplied config %s does not serve %s", preset, raw, h)
		}
	}
	return []Config{shipped, supplied}, nil
}

// ForHost returns a test-supplied config for a call whose host the shipped config does not claim: the shipped
// config with each slot origin set to https://host, so the preset's credential slots are kept and its "{origin}"
// operations are on that host (spec FR-006, FR-017; decisions.md D-IM-21). It fails when the Perimeter rejects the
// config or the config does not claim host.
func ForHost(preset, host string) (Config, error) {
	host = strings.ToLower(host) // host names are case-insensitive; the Perimeter requires lowercase origins
	shipped, err := ShippedConfig(preset)
	if err != nil {
		return Config{}, err
	}
	var m map[string]any
	if err := json.Unmarshal(shipped.Raw, &m); err != nil {
		return Config{}, fmt.Errorf("%s shipped config: %w", preset, err)
	}
	slots, _ := m["slots"].([]any)
	if len(slots) == 0 {
		return Config{}, fmt.Errorf("%s shipped config has no slots", preset)
	}
	for _, s := range slots {
		if slot, ok := s.(map[string]any); ok {
			slot["origin"] = "https://" + host
		}
	}
	raw, err := json.Marshal(m)
	if err != nil {
		return Config{}, err
	}
	c, err := Supplied(preset, raw)
	if err != nil {
		return Config{}, err
	}
	if ok, err := c.Serves(host); err != nil || !ok {
		return Config{}, fmt.Errorf("%s test-supplied config %s does not claim %s (%v)", preset, raw, host, err)
	}
	return c, nil
}

// Supplied returns a test-supplied config for preset given in full; it fails when the Perimeter rejects it.
func Supplied(preset string, raw json.RawMessage) (Config, error) {
	shipped, err := ShippedConfig(preset)
	if err != nil {
		return Config{}, err
	}
	c := Config{Preset: preset, Kind: TestSupplied, Raw: raw, raw: shipped.raw}
	a, err := capture.NewAuthority()
	if err != nil {
		return Config{}, err
	}
	if _, err := c.Open(a); err != nil {
		return Config{}, fmt.Errorf("%s test-supplied config: %w", preset, err)
	}
	return c, nil
}
