// Copyright 2020 CleverGo. All rights reserved.
// Use of this source code is governed by a MIT style license that can be found
// in the LICENSE file.

package caddydnspodcn

import (
	"context"
	"fmt"
	"strings"

	"github.com/caddyserver/caddy/v2"
	"github.com/caddyserver/caddy/v2/caddyconfig/caddyfile"
	"github.com/libdns/libdns"
	"github.com/mmhk/dnspodcn"
)

// Interface guards
var (
	_ caddyfile.Unmarshaler = (*Module)(nil)
	_ caddy.Provisioner     = (*Module)(nil)
	_ libdns.RecordGetter   = (*Module)(nil)
	_ libdns.RecordAppender = (*Module)(nil)
	_ libdns.RecordSetter   = (*Module)(nil)
	_ libdns.RecordDeleter  = (*Module)(nil)
)

func init() {
	caddy.RegisterModule(&Module{})
}

// Module is a Caddy DNS provider module backed by dnspodcn.
type Module struct {
	SecretID  string `json:"secret_id,omitempty"`
	SecretKey string `json:"secret_key,omitempty"`

	provider *dnspodcn.Provider
}

// CaddyModule returns the Caddy module information.
func (m *Module) CaddyModule() caddy.ModuleInfo {
	return caddy.ModuleInfo{
		ID: "dns.providers.dnspodcn",
		New: func() caddy.Module {
			return new(Module)
		},
	}
}

// Provision sets up the module. It expands placeholders and creates the
// underlying DNSPod provider.
func (m *Module) Provision(ctx caddy.Context) error {
	repl := caddy.NewReplacer()
	m.SecretID = repl.ReplaceAll(m.SecretID, "")
	m.SecretKey = repl.ReplaceAll(m.SecretKey, "")

	if m.SecretID == "" || m.SecretKey == "" {
		return fmt.Errorf("missing Secret ID or Secret Key")
	}

	client := dnspodcn.NewClient(m.SecretID, m.SecretKey)
	m.provider = &dnspodcn.Provider{Client: client}
	return nil
}

func (m *Module) getProvider() (*dnspodcn.Provider, error) {
	if m.provider == nil {
		return nil, fmt.Errorf("dnspodcn provider is not provisioned")
	}
	return m.provider, nil
}

// deleteAllRecords deletes every default-line record matching the name and
// type of rec. This is used to clean up duplicate _acme-challenge records.
func (m *Module) deleteAllRecords(ctx context.Context, zone string, rec libdns.Record) ([]libdns.Record, error) {
	provider, err := m.getProvider()
	if err != nil {
		return nil, err
	}
	rr := rec.RR()
	return provider.DeleteRecords(ctx, zone, []libdns.Record{
		libdns.RR{Name: rr.Name, Type: rr.Type},
	})
}

// GetRecords returns the records in the zone.
func (m *Module) GetRecords(ctx context.Context, zone string) ([]libdns.Record, error) {
	provider, err := m.getProvider()
	if err != nil {
		return nil, err
	}
	return provider.GetRecords(ctx, zone)
}

// AppendRecords creates the requested records. For ACME challenge records, it
// first removes any existing records with the same name and type.
func (m *Module) AppendRecords(ctx context.Context, zone string, recs []libdns.Record) ([]libdns.Record, error) {
	provider, err := m.getProvider()
	if err != nil {
		return nil, err
	}

	var result []libdns.Record
	for _, rec := range recs {
		rr := rec.RR()
		if strings.HasPrefix(rr.Name, "_acme-challenge") {
			_, _ = m.deleteAllRecords(ctx, zone, rec) // Best effort cleanup.
		}

		created, err := provider.AppendRecords(ctx, zone, []libdns.Record{rec})
		if err != nil {
			return result, err
		}
		result = append(result, created...)
	}
	return result, nil
}

// SetRecords updates the records in the zone. For each (name, type) pair, the
// input records replace the existing RRset on the default line.
func (m *Module) SetRecords(ctx context.Context, zone string, recs []libdns.Record) ([]libdns.Record, error) {
	provider, err := m.getProvider()
	if err != nil {
		return nil, err
	}
	return provider.SetRecords(ctx, zone, recs)
}

// DeleteRecords deletes the given records. For ACME challenge records, all
// matching records are removed so stale duplicates do not accumulate.
func (m *Module) DeleteRecords(ctx context.Context, zone string, recs []libdns.Record) ([]libdns.Record, error) {
	provider, err := m.getProvider()
	if err != nil {
		return nil, err
	}

	var result []libdns.Record
	for _, rec := range recs {
		rr := rec.RR()
		if strings.HasPrefix(rr.Name, "_acme-challenge") {
			deleted, err := m.deleteAllRecords(ctx, zone, rec)
			if err != nil {
				return result, err
			}
			result = append(result, deleted...)
			continue
		}

		deleted, err := provider.DeleteRecords(ctx, zone, []libdns.Record{rec})
		if err != nil {
			return result, err
		}
		result = append(result, deleted...)
	}
	return result, nil
}

// UnmarshalCaddyfile sets up the DNS provider from Caddyfile tokens. Syntax:
//
//	dnspodcn [<secret_id> <secret_key>] {
//	    secret_id <secret_id>
//	    secret_key <secret_key>
//	}
func (m *Module) UnmarshalCaddyfile(d *caddyfile.Dispenser) error {
	for d.Next() {
		if d.NextArg() {
			m.SecretID = d.Val()
		}
		if d.NextArg() {
			m.SecretKey = d.Val()
		}
		if d.NextArg() {
			return d.ArgErr()
		}
		for nesting := d.Nesting(); d.NextBlock(nesting); {
			switch d.Val() {
			case "secret_id":
				if m.SecretID != "" {
					return d.Err("Secret ID already set")
				}
				if d.NextArg() {
					m.SecretID = d.Val()
				}
				if d.NextArg() {
					return d.ArgErr()
				}
			case "secret_key":
				if m.SecretKey != "" {
					return d.Err("Secret key already set")
				}
				if d.NextArg() {
					m.SecretKey = d.Val()
				}
				if d.NextArg() {
					return d.ArgErr()
				}
			default:
				return d.Errf("unrecognized subdirective '%s'", d.Val())
			}
		}
	}
	if m.SecretID == "" || m.SecretKey == "" {
		return d.Err("missing Secret ID or Secret Key")
	}
	return nil
}
