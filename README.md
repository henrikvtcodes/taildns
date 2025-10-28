# TailDNS

TailDNS is a basic DNS server that serves machine names and cnames from your Tailnet.

```
TailDNS: a Tailscale integrated dns server that automatically serves names from your Tailnet

Usage:
  taildns [flags]

Flags:
  -k, --authkey string        Tailscale Auth Key - if provided, the Tailscale API will be used for record information
  -c, --cname-root string     The root domain for cname records (default "tailnet.internal")
      --cname-ttl uint32      The TTL in seconds for cname records (default 900)
  -h, --help                  help for taildns
  -l, --listen strings        Listen addresses (default [[::]:53,0.0.0.0:53])
  -m, --machine-root string   The root domain for machine records (default "m.tailnet.internal")
      --machine-ttl uint32    The TTL in seconds for machine records (default 3600)
  -r, --root string           Default root domain (default "tailnet.internal")
```

### Features

- Serves both A & AAAA for machines (MagicDNS only answers A queries)
- Answer queries for custom domains
- Requires minimal configuration
- Serve CNAMEs from Tailscale tags

## Credits

- [damomurf/coredns-tailscale](https://github.com/damomurf/coredns-tailscale) (Pulling information from tailscale, serving CNAMEs from tags)
