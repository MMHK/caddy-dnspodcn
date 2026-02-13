// Copyright 2020 CleverGo. All rights reserved.
// Use of this source code is governed by a MIT style license that can be found
// in the LICENSE file.

package caddydnspodcn

import (
	"context"
	"strconv"
	"strings"

	"github.com/caddyserver/caddy/v2"
	"github.com/caddyserver/caddy/v2/caddyconfig/caddyfile"
	"github.com/libdns/libdns"
	"github.com/mmhk/dnspodcn"
)

// formatDomain removes the dot suffix of a domain.
func formatDomain(domain string) string {
	if domain[len(domain)-1] == '.' {
		return domain[:len(domain)-1]
	}
	return domain
}

// Interface guards
var (
	_ caddyfile.Unmarshaler = (*Module)(nil)
	_ caddy.Provisioner     = (*Module)(nil)
)

func init() {
	caddy.RegisterModule(&Module{})
}

// Module wraps dnspodcn.Provider.
type Module struct {
	*dnspodcn.Provider
}

// deleteAllRecords deletes all records matching the given name and type.
// This is used to clean up all _acme-challenge records, even if there are multiple.
func (m *Module) deleteAllRecords(ctx context.Context, zone string, rec libdns.Record) error {
	// Query all records with the same name and type
	records, err := m.Provider.GetRecords(ctx, zone)
	if err != nil {
		return err
	}

	// Find matching records
	var toDelete []libdns.Record
	for _, r := range records {
		if r.Name == rec.Name && r.Type == rec.Type {
			toDelete = append(toDelete, r)
		}
	}

	if len(toDelete) == 0 {
		return nil // No records to delete
	}

	// Delete each matching record directly using the underlying Client
	domain := formatDomain(zone)
	for _, r := range toDelete {
		recordId, _ := strconv.Atoi(r.ID)
		req := dnspodcn.NewDeleteRecordRequest(domain, recordId)
		_, err := m.Provider.Client.DeleteRecord(ctx, req)
		if err != nil {
			return err
		}
	}
	return nil
}

// CaddyModule returns the Caddy module information.
func (m *Module) CaddyModule() caddy.ModuleInfo {
	return caddy.ModuleInfo{
		ID: "dns.providers.dnspodcn",
		New: func() caddy.Module {
			return &Module{new(dnspodcn.Provider)}
		},
	}
}

// Provision sets up the module. Implements caddy.Provisioner.
func (m *Module) Provision(ctx caddy.Context) error {
	repl := caddy.NewReplacer()
	m.Provider.Client.SecretId = repl.ReplaceAll(m.Provider.Client.SecretId, "")
	m.Provider.Client.SecretKey = repl.ReplaceAll(m.Provider.Client.SecretKey, "")
	return nil
}

// DeleteRecords deletes the given records from the zone.
// This override ensures that all _acme-challenge records are cleaned up,
// even if there are multiple records with the same name.
func (m *Module) DeleteRecords(ctx context.Context, zone string, recs []libdns.Record) ([]libdns.Record, error) {
	var result []libdns.Record
	for _, rec := range recs {
		// For ACME challenge records, ensure we delete all matching records
		if strings.HasPrefix(rec.Name, "_acme-challenge") {
			if err := m.deleteAllRecords(ctx, zone, rec); err != nil {
				return nil, err
			}
			result = append(result, rec)
		} else {
			// For non-ACME records, use the default behavior
			deleted, err := m.Provider.DeleteRecords(ctx, zone, []libdns.Record{rec})
			if err != nil {
				return nil, err
			}
			result = append(result, deleted...)
		}
	}
	return result, nil
}

// AppendRecords creates the requested records in the given zone.
// For ACME challenge records, we first clean up any existing records
// to avoid duplicates.
func (m *Module) AppendRecords(ctx context.Context, zone string, recs []libdns.Record) ([]libdns.Record, error) {
	var result []libdns.Record
	for _, rec := range recs {
		// For ACME challenge records, clean up existing records first
		if strings.HasPrefix(rec.Name, "_acme-challenge") {
			_ = m.deleteAllRecords(ctx, zone, rec) // Ignore error, best effort cleanup
		}

		created, err := m.Provider.AppendRecords(ctx, zone, []libdns.Record{rec})
		if err != nil {
			return nil, err
		}
		result = append(result, created...)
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
	// Ensure Client is initialized
	if m.Provider.Client == nil {
		m.Provider.Client = &dnspodcn.Client{}
	}

	for d.Next() {
		if d.NextArg() {
			m.Provider.Client.SecretId = d.Val()
		}
		if d.NextArg() {
			m.Provider.Client.SecretKey = d.Val()
		}
		if d.NextArg() {
			return d.ArgErr()
		}
		for nesting := d.Nesting(); d.NextBlock(nesting); {
			switch d.Val() {
			case "secret_id":
				if m.Provider.Client.SecretId != "" {
					return d.Err("Secret ID already set")
				}
				if d.NextArg() {
					m.Provider.Client.SecretId = d.Val()
				}
				if d.NextArg() {
					return d.ArgErr()
				}
			case "secret_key":
				if m.Provider.Client.SecretKey != "" {
					return d.Err("Secret key already set")
				}
				if d.NextArg() {
					m.Provider.Client.SecretKey = d.Val()
				}
				if d.NextArg() {
					return d.ArgErr()
				}
			default:
				return d.Errf("unrecognized subdirective '%s'", d.Val())
			}
		}
	}
	if m.Provider.Client.SecretId == "" || m.Provider.Client.SecretKey == "" {
		return d.Err("missing Secret ID or Secret Key")
	}
	return nil
}
