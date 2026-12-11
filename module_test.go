// Copyright 2020 CleverGo. All rights reserved.
// Use of this source code is governed by a MIT style license that can be found
// in the LICENSE file.

package caddydnspodcn

import (
	"strings"
	"testing"

	caddy "github.com/caddyserver/caddy/v2"
	"github.com/caddyserver/caddy/v2/caddyconfig/caddyfile"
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
			m := &Module{}
			err := m.UnmarshalCaddyfile(dispenser)
			if err != nil {
				t.Errorf("UnmarshalCaddyfile failed with %v", err)
				return
			}

			if tc.wantID != m.SecretID {
				t.Errorf("Expected SecretId to be '%s' but got '%s'", tc.wantID, m.SecretID)
			}
			if tc.wantKey != m.SecretKey {
				t.Errorf("Expected SecretKey to be '%s' but got '%s'", tc.wantKey, m.SecretKey)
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
			m := &Module{}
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
	t.Setenv("DNSPOD_TEST_SECRET_ID", "secret-id")
	t.Setenv("DNSPOD_TEST_SECRET_KEY", "secret-key")

	m := &Module{
		SecretID:  "{env.DNSPOD_TEST_SECRET_ID}",
		SecretKey: "{env.DNSPOD_TEST_SECRET_KEY}",
	}

	if err := m.Provision(caddy.Context{}); err != nil {
		t.Fatalf("Provision failed with %v", err)
	}
	if m.SecretID != "secret-id" {
		t.Errorf("expected SecretID to be 'secret-id', got '%s'", m.SecretID)
	}
	if m.SecretKey != "secret-key" {
		t.Errorf("expected SecretKey to be 'secret-key', got '%s'", m.SecretKey)
	}
	if m.provider == nil {
		t.Fatal("expected provider to be initialized")
	}
}

func TestProvisionRequiresCredentials(t *testing.T) {
	m := &Module{}
	if err := m.Provision(caddy.Context{}); err == nil {
		t.Fatal("expected Provision to fail without credentials")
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
