# nginx-waf-feeds

Threat feed updater service for nginx-waf module.

## Overview

nginx-waf-feeds is a standalone Go daemon that automatically downloads and updates
IP threat feeds for use with nginx-waf. It fetches IP lists from various sources
and keeps them up-to-date on a configurable schedule.

## Features

- Multiple feed sources with independent schedules
- Automatic updates via cron expressions
- Content validation before applying updates
- Atomic file writes (no partial updates)
- nginx reload triggering after updates
- Structured logging and Prometheus metrics
- Single-run mode for use with system cron

## Architecture

```
External Feeds ──> nginx-waf-feeds ──> IP List Files ──> nginx-waf
  (HTTP/HTTPS)      (Go daemon)      (/etc/nginx/...)    (C module)
```

## Quick Start

```bash
# Build
make build

# Configure
cp conf/config.example.yaml /etc/nginx-waf-feeds/config.yaml
# Edit configuration...

# Run
./nginx-waf-feeds -config /etc/nginx-waf-feeds/config.yaml

# Single run (for system cron)
./nginx-waf-feeds -config /etc/nginx-waf-feeds/config.yaml --once
```

## Configuration

See [conf/config.example.yaml](conf/config.example.yaml) for a complete example.

## Installation

### From OBS packages (recommended)

Available for Fedora, openSUSE, Debian, and Ubuntu via
[OBS](https://build.opensuse.org/package/show/home:rumenx/nginx-waf-feeds).

### From source

```bash
make build
sudo make install
sudo cp conf/config.example.yaml /etc/nginx-waf-feeds/config.yaml
sudo cp dist/nginx-waf-feeds.service /etc/systemd/system/
sudo systemctl enable --now nginx-waf-feeds
```

## Related Projects

### nginx-waf Ecosystem

- [nginx-waf](https://github.com/RumenDamyanov/nginx-waf) - Core nginx module (required)
- [nginx-waf-api](https://github.com/RumenDamyanov/nginx-waf-api) - REST API for list management
- [nginx-waf-lua](https://github.com/RumenDamyanov/nginx-waf-lua) - OpenResty Lua integration
- [nginx-waf-ui](https://github.com/RumenDamyanov/nginx-waf-ui) - Web management interface

### Other Nginx Modules

- [nginx-torblocker](https://github.com/RumenDamyanov/nginx-torblocker) - Control access from Tor exit nodes
- [nginx-cf-realip](https://github.com/RumenDamyanov/nginx-cf-realip) - Automatic Cloudflare IP list fetcher for real client IP restoration
- [nginx-gone](https://github.com/RumenDamyanov/nginx-gone) - Return HTTP 410 Gone for permanently removed URIs

## License

BSD 3-Clause License - see [LICENSE.md](LICENSE.md) for details.
