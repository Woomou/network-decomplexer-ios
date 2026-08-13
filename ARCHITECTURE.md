# Network Decomplexer iOS and macOS architecture

Network Decomplexer is a GPL-3.0 iOS 18+ and macOS 15+ fork of the NetBird iOS client. It is
being converted from a route-driven VPN into a single-tunnel, local-policy
enterprise network agent.

## Packet ownership

There must be exactly one `NEPacketTunnelProvider` and one system `utun`.
Mihomo will own packet ingestion, DNS mapping, GeoSite/GeoIP classification and
public egress transports. NetBird runs with `NB_USE_NETSTACK_MODE=true`; its
WireGuard interface therefore lives in userspace and is exposed as the
`NETBIRD` outbound for enterprise destinations.

```text
iOS utun
  -> local domain/IP policy
     -> DIRECT
     -> NETBIRD userspace WireGuard netstack
     -> SMART_EGRESS
        -> Hysteria2
        -> Trojan TLS
        -> NetBird Relay egress
        -> DIRECT (public fail-open only)
```

The first macOS product uses Mac Catalyst so the iOS and macOS apps share the
same Packet Tunnel, policy engine and identity lifecycle. A native macOS System
Extension is a later distribution option for login-window or machine-wide
operation and must not create a second concurrent tunnel.

NetBird management, relay and WireGuard identity remain authoritative for
enterprise access. Mihomo does not replace NetBird ACLs and Kubernetes does not
make per-request routing decisions.

## Repository layout

- `Packages/DecomplexerPolicy`: signed manifest verification, immutable GeoDB
  installation and path scoring shared by the app and extension.
- `mobile-core/policy`: local suffix/CIDR classifier and DNS answer cache.
- `mobile-core/mihomo`: pinned Mihomo Hysteria2 and Trojan TLS adapters.
- `mobile-core/dataplane`: explicit outbound router and ordered failover.
- `netbird-core`: submodule pinned to the public Network Decomplexer NetBird
  fork with iOS netstack support.
- `Infrastructure/cloud-functions`: pinned private development contract for
  policy schemas, GeoDB generation and K3S egress manifests; never embedded in
  an application product.

## Current validation

- Swift package tests cover signature rejection, expiration, atomic artifact
  replacement and path-switch hysteresis.
- Go tests cover CN/global directionality, enterprise precedence, DNS TTL,
  GeoDB loading, Mihomo adapter construction and fallback order.
- The full Xcode app build currently requires installing the iOS 26.5 platform
  into the local Xcode 26.6 installation. The absence of that SDK is a build
  environment blocker, not a passing app-build result.

## Remaining integration gate

The next gate is the packet pump that connects the `NEPacketTunnelProvider`
file descriptor to Mihomo and registers NetBird's netstack dialer as a Mihomo
outbound. Do not publish a TestFlight build until TCP, UDP, DNS, Wi-Fi/cellular
roaming and 24-hour extension stability pass on a physical iPhone.
