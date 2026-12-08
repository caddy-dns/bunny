Bunny.net module for Caddy
===========================

This package contains a DNS provider module for [Caddy](https://github.com/caddyserver/caddy). It can be used to manage DNS records with Bunny.net accounts.

## Caddy module name

```
dns.providers.bunny
```

## Config examples

To use this module for the ACME DNS challenge, [configure the ACME issuer in your Caddy JSON](https://caddyserver.com/docs/json/apps/tls/automation/policies/issuer/acme/) like so:

```json
{
	"module": "acme",
	"challenges": {
		"dns": {
			"provider": {
				"name": "bunny",
				"access_key": "{env.BUNNY_API_KEY}",
			}
		}
	}
}
```

or with the Caddyfile:

```
tls {
	dns bunny {env.BUNNY_API_KEY}
}
```

You can replace `{env.BUNNY_API_KEY}` with the actual auth token if you prefer to put it directly in your config instead of an environment variable.

## Authenticating

To authenticate you need to supply a Bunny.net [API Key](https://dash.bunny.net/account/settings).

### Scoped API keys

A Bunny.net [scoped API key](https://bunny.net/docs/api-reference/scoped-api-keys) limited to selected DNS zones cannot list zones, so tell the module which zones it may use with `zone_id` (repeatable, or several IDs on one line):

```
tls {
	dns bunny {env.BUNNY_API_KEY} {
		zone_id 12345
	}
}
```

or in JSON: `"zone_ids": [12345]`. Zone IDs are numbers, so runtime placeholders such as `{env.BUNNY_ZONE_ID}` don't work here; a Caddyfile environment variable like `{$BUNNY_ZONE_IDS}` does, and may hold several space-separated IDs. Grant the key `DnsZone.Read` and `DnsZone.Update`, limited to these zones. A name outside the configured zones fails, and the error lists the configured zones. Every configured zone must be readable by the key: if one cannot be fetched (deleted, or not allowed for the key), certificates for all names fail until it is removed from the list.

To validate a name in a zone the key cannot reach, delegate its challenge: add a CNAME `_acme-challenge.example.com` pointing to a name in a configured zone, and set [`dns_challenge_override_domain`](https://caddyserver.com/docs/caddyfile/directives/tls#dns_challenge_override_domain) to that name.

## Debugging

When global debug mode is enabled, this module logs additional information.
