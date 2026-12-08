package bunny

import (
	"fmt"
	"strconv"

	"github.com/caddyserver/caddy/v2"
	"github.com/caddyserver/caddy/v2/caddyconfig/caddyfile"
	"github.com/libdns/bunny"
	"github.com/libdns/libdns"
	"go.uber.org/zap"
)

// Provider lets Caddy read and manipulate DNS records hosted by this DNS provider.
type Provider struct{ *bunny.Provider }

func init() {
	caddy.RegisterModule(Provider{})
}

// CaddyModule returns the Caddy module information.
func (Provider) CaddyModule() caddy.ModuleInfo {
	return caddy.ModuleInfo{
		ID:  "dns.providers.bunny",
		New: func() caddy.Module { return &Provider{new(bunny.Provider)} },
	}
}

// Provision sets up the module. Implements caddy.Provisioner.
func (p *Provider) Provision(ctx caddy.Context) error {
	p.Provider.AccessKey = caddy.NewReplacer().ReplaceAll(p.Provider.AccessKey, "")

	if p.Provider.ZoneIDs != nil && len(p.Provider.ZoneIDs) == 0 {
		return fmt.Errorf("zone_ids is empty: list at least one Bunny.net DNS zone ID, or omit it")
	}
	for _, id := range p.Provider.ZoneIDs {
		if id <= 0 {
			return fmt.Errorf("invalid zone_id %d: must be a positive Bunny.net DNS zone ID", id)
		}
	}

	// Set up the logger. This will automatically enable debug in the provider.
	p.Logger = func(msg string, records []libdns.Record) {
		if len(records) > 1 {
			ctx.Logger(p).Debug(msg, zap.Any("records", records))
		} else if len(records) > 0 {
			ctx.Logger(p).Debug(msg, zap.Any("record", records[0]))
		} else {
			ctx.Logger(p).Debug(msg)
		}
	}
	return nil
}

// UnmarshalCaddyfile sets up the DNS provider from Caddyfile tokens. Syntax:
//
//	bunny [<access_token>] {
//	    access_key <access_token>
//	    zone_id <id> [<id>...]
//	}
//
// zone_id may be repeated. When set, the provider only uses these zones and never lists zones,
// which API keys limited to selected DNS zones are not allowed to do.
//
// Expansion of placeholders in the API token is left to the JSON config caddy.Provisioner (above).
func (p *Provider) UnmarshalCaddyfile(d *caddyfile.Dispenser) error {
	for d.Next() {
		if d.NextArg() {
			p.Provider.AccessKey = d.Val()
		}
		if d.NextArg() {
			return d.ArgErr()
		}
		for nesting := d.Nesting(); d.NextBlock(nesting); {
			switch d.Val() {
			case "access_key":
				if d.NextArg() {
					p.Provider.AccessKey = d.Val()
				}
				if d.NextArg() {
					return d.ArgErr()
				}
			case "zone_id":
				args := d.RemainingArgs()
				if len(args) == 0 {
					return d.ArgErr()
				}
				for i, arg := range args {
					id, err := strconv.Atoi(arg)
					if err != nil || id <= 0 {
						// Don't echo the value: a mistyped {$VAR} could expand to a secret.
						return d.Errf("invalid zone_id argument %d: must be a positive Bunny.net DNS zone ID ({env.*} placeholders are not supported, use {$VAR})", i+1)
					}
					p.Provider.ZoneIDs = append(p.Provider.ZoneIDs, id)
				}
			default:
				return d.Errf("unrecognized subdirective '%s'", d.Val())
			}
		}
	}
	if p.Provider.AccessKey == "" {
		return d.Err("missing access key")
	}
	return nil
}

// Interface guards
var (
	_ caddyfile.Unmarshaler = (*Provider)(nil)
	_ caddy.Provisioner     = (*Provider)(nil)
)
