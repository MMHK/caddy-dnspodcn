// Copyright 2020 CleverGo. All rights reserved.
// Use of this source code is governed by a MIT style license that can be found
// in the LICENSE file.

package caddydnspodcn

import (
	"strings"
	"testing"

	caddy "github.com/caddyserver/caddy/v2"
	"github.com/caddyserver/caddy/v2/caddyconfig/caddyfile"
	"github.com/mmhk/dnspodcn"
)

func TestUnmarshalCaddyFileExtractsCredentials(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantID  string
		wantKey string
	}{
		{
			name:    "positional args",
			input:   `dnspodcn secret_id_xxx secret_key_xxx`,
			wantID:  "secret_id_xxx",
			wantKey: "secret_key_xxx",
		},
		{
			name: "block syntax",
			input: `dnspodcn {
secret_id secret_id_xxx
secret_key secret_key_xxx
}`,
			wantID:  "secret_id_xxx",
			wantKey: "secret_key_xxx",
		},
		{
			name: "mixed syntax",
			input: `dnspodcn secret_id_xxx {
secret_key secret_key_xxx
}`,
			wantID:  "secret_id_xxx",
			wantKey: "secret_key_xxx",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dispenser := caddyfile.NewTestDispenser(tc.input)
			m := &Module{Provider: &dnspodcn.Provider{Client: &dnspodcn.Client{}}}
			err := m.UnmarshalCaddyfile(dispenser)
			if err != nil {
				t.Errorf("UnmarshalCaddyfile failed with %v", err)
				return
			}

			if tc.wantID != m.Provider.Client.SecretId {
				t.Errorf("Expected SecretId to be '%s' but got '%s'", tc.wantID, m.Provider.Client.SecretId)
			}
			if tc.wantKey != m.Provider.Client.SecretKey {
				t.Errorf("Expected SecretKey to be '%s' but got '%s'", tc.wantKey, m.Provider.Client.SecretKey)
			}
		})
	}
}

func TestUnmarshalCaddyFileReportsErrorConditions(t *testing.T) {
	tests := []struct {
		name          string
		input         string
		expectedError string
	}{
		{
			name:          "too many positional args",
			input:         `dnspodcn id key extra`,
			expectedError: "wrong argument count",
		},
		{
			name:          "missing credentials",
			input:         `dnspodcn { }`,
			expectedError: "missing Secret ID or Secret Key",
		},
		{
			name:          "only secret_id",
			input:         `dnspodcn secret_id_xxx`,
			expectedError: "missing Secret ID or Secret Key",
		},
		{
			name:          "unknown subdirective",
			input:         `dnspodcn secret_id_xxx { secret_key xxx invalid }`,
			expectedError: "wrong argument count",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dispenser := caddyfile.NewTestDispenser(tc.input)
			m := &Module{Provider: &dnspodcn.Provider{Client: &dnspodcn.Client{}}}
			err := m.UnmarshalCaddyfile(dispenser)
			if err == nil {
				t.Errorf("expected error containing '%s' but got nil", tc.expectedError)
				return
			}
			if !strings.Contains(strings.ToLower(err.Error()), strings.ToLower(tc.expectedError)) {
				t.Errorf("expected error with '%s' but got '%s'", tc.expectedError, err.Error())
			}
		})
	}
}

func TestProvisionReplacesPlaceholders(t *testing.T) {
	m := &Module{Provider: &dnspodcn.Provider{Client: &dnspodcn.Client{}}}
	m.Provider.Client.SecretId = "{env.SECRET_ID}"
	m.Provider.Client.SecretKey = "{env.SECRET_KEY}"

	err := m.Provision(caddy.Context{})
	if err != nil {
		t.Errorf("Provision failed with %v", err)
	}

	if m.Provider.Client.SecretId != "" {
		t.Errorf("expected SecretId to be empty after provision, got '%s'", m.Provider.Client.SecretId)
	}
	if m.Provider.Client.SecretKey != "" {
		t.Errorf("expected SecretKey to be empty after provision, got '%s'", m.Provider.Client.SecretKey)
	}
}

func TestFormatDomain(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"example.com.", "example.com"},
		{"example.com", "example.com"},
		{"sub.example.com.", "sub.example.com"},
		{"sub.example.com", "sub.example.com"},
	}

	for _, tc := range tests {
		result := formatDomain(tc.input)
		if result != tc.expected {
			t.Errorf("formatDomain(%q) = %q, want %q", tc.input, result, tc.expected)
		}
	}
}

func TestCaddyModule(t *testing.T) {
	m := &Module{}
	info := m.CaddyModule()

	if info.ID != "dns.providers.dnspodcn" {
		t.Errorf("Expected module ID 'dns.providers.dnspodcn', got '%s'", info.ID)
	}

	module := info.New()
	if _, ok := module.(*Module); !ok {
		t.Errorf("Expected New() to return *Module")
	}
}
