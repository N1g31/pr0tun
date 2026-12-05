# ⚠️Fork of Gluetun VPN client with ProtonVpn only.

## Quick links

- [Setup](#setup)
- [Features](#features)
- [Issues](https://github.com/v1kt0r-ux/pr0tun1.2/issues)

## Features

- Based on Alpine 3.24 for a small Docker image of ??MB
- Supports: **ProtonVPN** servers
- Supports OpenVPN
- Supports Wireguard both kernelspace and userspace

  - For custom Wireguard configurations using [the custom provider](https://github.com/qdm12/gluetun-wiki/blob/main/setup/providers/custom.md)
- Supports AmneziaWG only with the custom provider for now
- DNS over TLS baked in with service provider(s) of your choice
- DNS fine blocking of malicious/ads hostnames and IP addresses, with live update every 24 hours
- Choose the vpn network protocol, `udp` or `tcp`
- Built in firewall kill switch that only allows traffic through the VPN, to the VPN server, and to allowed LAN devices
- Built in Shadowsocks proxy server (protocol based on SOCKS5 with an encryption layer, tunnels TCP+UDP)
- Built in Socks5 proxy server (tunnels TCP+UDP) - partial credits to @angelakis and @adjscent
- Built in HTTP proxy (tunnels HTTP and HTTPS through TCP)
- [Connect other containers to it](https://github.com/qdm12/gluetun-wiki/blob/main/setup/connect-a-container-to-gluetun.md)
- [Connect LAN devices to it](https://github.com/qdm12/gluetun-wiki/blob/main/setup/connect-a-lan-device-to-gluetun.md)
- Compatible with amd64, i686 (32 bit), **ARM** 64 bit, ARM 32 bit v6 and v7, and even ppc64le 🎆

## Setup

The image is published to the GitHub container registry as `ghcr.io/v1kt0r-ux/pr0tun1.2`:

- `latest` is built from the `master` branch
- `pr-<number>` is built for each pull request

Requirements:

- Docker with the [Compose plugin](https://docs.docker.com/compose/install/)
- A ProtonVPN account, with either:
  - your [OpenVPN / IKEv2 credentials](https://account.protonvpn.com/account-password#openvpn) (not your account login); or
  - a [WireGuard private key](https://account.protonvpn.com/downloads#wireguard-configuration) from a generated WireGuard configuration

### Docker Compose

Create a `docker-compose.yml`:

```yml
services:
  gluetun:
    image: ghcr.io/v1kt0r-ux/pr0tun1.2:latest
    container_name: gluetun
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
    volumes:
      - ./gluetun:/gluetun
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
      - TZ=Europe/London
    restart: unless-stopped
```

Then start it and follow the logs:

```sh
docker compose up -d
docker compose logs -f gluetun
```

To route another container through the VPN, add `network_mode: "service:gluetun"` to that service and publish its ports on the `gluetun` service instead.

### Docker run

Wireguard:

```sh
docker run -d --name gluetun \
  --cap-add=NET_ADMIN \
  --device /dev/net/tun:/dev/net/tun \
  -p 127.0.0.1:8888:8888/tcp -p 127.0.0.1:8388:8388/tcp -p 127.0.0.1:8388:8388/udp \
  -v "$(pwd)/gluetun:/gluetun" \
  -e VPN_SERVICE_PROVIDER=protonvpn \
  -e VPN_TYPE=wireguard \
  -e WIREGUARD_PRIVATE_KEY=your_private_key \
  -e TZ=Europe/London \
  --restart unless-stopped \
  ghcr.io/v1kt0r-ux/pr0tun1.2:latest
```

OpenVPN:

```sh
docker run -d --name gluetun \
  --cap-add=NET_ADMIN \
  --device /dev/net/tun:/dev/net/tun \
  -p 127.0.0.1:8888:8888/tcp -p 127.0.0.1:8388:8388/tcp -p 127.0.0.1:8388:8388/udp \
  -v "$(pwd)/gluetun:/gluetun" \
  -e VPN_SERVICE_PROVIDER=protonvpn \
  -e VPN_TYPE=openvpn \
  -e OPENVPN_USER=your_openvpn_username \
  -e OPENVPN_PASSWORD=your_openvpn_password \
  -e TZ=Europe/London \
  --restart unless-stopped \
  ghcr.io/v1kt0r-ux/pr0tun1.2:latest
```

The HTTP proxy and Shadowsocks are off by default. If you enable them with `HTTPPROXY=on` or `SHADOWSOCKS=on`, also set `HTTPPROXY_USER` and `HTTPPROXY_PASSWORD` or `SHADOWSOCKS_PASSWORD`, otherwise anyone reaching the published ports can use your VPN connection.

Check the VPN public IP address with `docker exec gluetun wget -qO- https://ipinfo.io/ip`.

### Custom provider

Any other Wireguard or OpenVPN server can be used with `VPN_SERVICE_PROVIDER=custom`, see [the custom provider documentation](https://github.com/qdm12/gluetun-wiki/blob/main/setup/providers/custom.md).

### Build the image yourself

```sh
git clone https://github.com/v1kt0r-ux/pr0tun1.2.git
cd pr0tun1.2
docker build -t pr0tun1.2 .
```

Then replace `ghcr.io/v1kt0r-ux/pr0tun1.2:latest` with `pr0tun1.2` in the examples above.

All available options are listed as `ENV` instructions in the [Dockerfile](Dockerfile).

- **DISCLAIMER:**
- **this is a personal project. Due credit goes to Upstream and they provide the documentation, refer to it. i take no credit. You are responsible for how you use this fork**

## License

[![MIT](https://img.shields.io/github/license/v1kt0r-ux/pr0tun1.2)](https://github.com/v1kt0r-ux/pr0tun1.2/blob/master/LICENSE)
