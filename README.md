# pr0tun

pr0tun is a fork of [Gluetun](https://github.com/qdm12/gluetun) trimmed down to **ProtonVPN** and **custom** VPN servers.
It runs as a single Docker container that connects to the VPN and exposes the tunnel to other containers, LAN devices and proxy clients.

## Quick links

- [Setup](#setup)
- [Configuration](#configuration)
- [Issues](https://github.com/v1kt0r-ux/pr0tun/issues)

## Features

- VPN providers:
  - [ProtonVPN](https://protonvpn.com), with server filters (country, city, free, Secure Core, Tor, P2P/port forwarding, streaming)
  - Any other Wireguard, AmneziaWG or OpenVPN server with the custom provider
- VPN protocols:
  - Wireguard, kernelspace or userspace
  - OpenVPN 2.7 (default) or 2.5, over `udp` or `tcp`
  - AmneziaWG, with the custom provider only
- ProtonVPN port forwarding (NAT-PMP), with optional commands run when the port changes
- Firewall kill switch only allowing traffic through the VPN, to the VPN server and to allowed LAN subnets
- DNS over TLS or HTTPS with blocking of malicious (and optionally ads) hostnames and IP addresses, updated every 24 hours
- Built in proxies, all off by default:
  - HTTP proxy (HTTP and HTTPS through TCP)
  - Shadowsocks (TCP and UDP)
  - SOCKS5 (TCP and UDP)
- HTTP control server, health checks with automatic VPN restart and optional Prometheus metrics
- Alpine 3.24 based image for `amd64`, `386`, `arm64`, `arm/v6`, `arm/v7` and `ppc64le`

## Setup

The image is published to the GitHub container registry as `ghcr.io/v1kt0r-ux/pr0tun`:

- `latest` is built from the `master` branch
- `pr-<number>` is built for each pull request

Requirements:

- Docker, and the [Compose plugin](https://docs.docker.com/compose/install/) for the Compose example
- A ProtonVPN account, with either:
  - a [WireGuard private key](https://account.protonvpn.com/downloads#wireguard-configuration) from a generated WireGuard configuration; or
  - your [OpenVPN / IKEv2 credentials](https://account.protonvpn.com/account-password#openvpn), which are not your account login

### Docker Compose

Create a `docker-compose.yml`:

```yml
services:
  pr0tun:
    image: ghcr.io/v1kt0r-ux/pr0tun:latest
    container_name: pr0tun
    cap_add:
      - NET_ADMIN
    devices:
      - /dev/net/tun:/dev/net/tun
    ports:
      # Proxy ports are bound to localhost only, use a LAN IP instead of
      # 127.0.0.1 to share them, and always set proxy credentials.
      - 127.0.0.1:8888:8888/tcp # HTTP proxy
      - 127.0.0.1:8388:8388/tcp # Shadowsocks
      - 127.0.0.1:8388:8388/udp # Shadowsocks
      - 127.0.0.1:1080:1080/tcp # SOCKS5
    volumes:
      - ./pr0tun:/pr0tun
    environment:
      - VPN_SERVICE_PROVIDER=protonvpn
      # Wireguard:
      - VPN_TYPE=wireguard
      - WIREGUARD_PRIVATE_KEY=
      # OpenVPN (instead of Wireguard):
      # - VPN_TYPE=openvpn
      # - OPENVPN_USER=
      # - OPENVPN_PASSWORD=
      # Optional server filters:
      # - SERVER_COUNTRIES=Netherlands
      # - FREE_ONLY=on
      # Optional port forwarding (paid plans, add +pmp to OPENVPN_USER for OpenVPN):
      # - VPN_PORT_FORWARDING=on
      # Optional proxies, keep credentials set:
      # - HTTPPROXY=on
      # - HTTPPROXY_USER=
      # - HTTPPROXY_PASSWORD=
      # - SHADOWSOCKS=on
      # - SHADOWSOCKS_PASSWORD=
      # - SOCKS5_ENABLED=on
      # - SOCKS5_USER=
      # - SOCKS5_PASSWORD=
      - TZ=Europe/London
    restart: unless-stopped
```

Then start it and follow the logs:

```sh
docker compose up -d
docker compose logs -f pr0tun
```

To route another container through the VPN, add `network_mode: "service:pr0tun"` to that service and publish its ports on the `pr0tun` service instead.

### Docker run

Wireguard:

```sh
docker run -d --name pr0tun \
  --cap-add=NET_ADMIN \
  --device /dev/net/tun:/dev/net/tun \
  -p 127.0.0.1:8888:8888/tcp -p 127.0.0.1:8388:8388/tcp -p 127.0.0.1:8388:8388/udp \
  -v "$(pwd)/pr0tun:/pr0tun" \
  -e VPN_SERVICE_PROVIDER=protonvpn \
  -e VPN_TYPE=wireguard \
  -e WIREGUARD_PRIVATE_KEY=your_private_key \
  -e TZ=Europe/London \
  --restart unless-stopped \
  ghcr.io/v1kt0r-ux/pr0tun:latest
```

OpenVPN:

```sh
docker run -d --name pr0tun \
  --cap-add=NET_ADMIN \
  --device /dev/net/tun:/dev/net/tun \
  -p 127.0.0.1:8888:8888/tcp -p 127.0.0.1:8388:8388/tcp -p 127.0.0.1:8388:8388/udp \
  -v "$(pwd)/pr0tun:/pr0tun" \
  -e VPN_SERVICE_PROVIDER=protonvpn \
  -e VPN_TYPE=openvpn \
  -e OPENVPN_USER=your_openvpn_username \
  -e OPENVPN_PASSWORD=your_openvpn_password \
  -e TZ=Europe/London \
  --restart unless-stopped \
  ghcr.io/v1kt0r-ux/pr0tun:latest
```

Check the VPN public IP address with `docker exec pr0tun wget -qO- https://ipinfo.io/ip`.

### Custom provider

Any other Wireguard, AmneziaWG or OpenVPN server can be used with `VPN_SERVICE_PROVIDER=custom`:

- OpenVPN: mount your `.ovpn` file and set `VPN_TYPE=openvpn` and `OPENVPN_CUSTOM_CONFIG` to its path in the container
- Wireguard: set `VPN_TYPE=wireguard` and the `WIREGUARD_*` variables, or mount your configuration file at `/pr0tun/wireguard/wg0.conf`

See [the upstream custom provider documentation](https://github.com/qdm12/gluetun-wiki/blob/main/setup/providers/custom.md) for details.

### Build the image yourself

```sh
git clone https://github.com/v1kt0r-ux/pr0tun.git
cd pr0tun
docker build -t pr0tun .
```

Then replace `ghcr.io/v1kt0r-ux/pr0tun:latest` with `pr0tun` in the examples above.

## Configuration

All options and their defaults are listed as `ENV` instructions in the [Dockerfile](Dockerfile).
pr0tun keeps Gluetun's environment variables, so the [upstream Gluetun wiki](https://github.com/qdm12/gluetun-wiki) applies for any option not described here.

Notes:

- The data directory inside the container is `/pr0tun`, which holds the servers data and the control server authentication file. The legacy `/gluetun`, `/tmp/gluetun` and `/gluetun-entrypoint` paths are symlinks to their pr0tun equivalents, so existing volume mounts keep working.
- Prometheus metrics are prefixed with `pr0tun_` instead of `gluetun_`.
- The HTTP proxy, Shadowsocks and SOCKS5 servers are off by default. If you enable them, also set their credentials, otherwise anyone reaching the published ports can use your VPN connection.
- OpenVPN 2.7 is used by default. Set `OPENVPN_VERSION=2.5` to use OpenVPN 2.5 instead.
- Set `VERSION_INFORMATION=off` to disable the check for a newer pr0tun version, done once the VPN is connected.

## Disclaimer

This is a personal project. All credit goes to the [Gluetun](https://github.com/qdm12/gluetun) authors and contributors.
You are responsible for how you use this fork.

## License

[![MIT](https://img.shields.io/github/license/v1kt0r-ux/pr0tun)](https://github.com/v1kt0r-ux/pr0tun/blob/master/LICENSE)
