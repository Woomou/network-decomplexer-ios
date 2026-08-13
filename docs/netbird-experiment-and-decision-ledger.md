# NetBird experiment and decision ledger

Date range: 2026-08-07 through 2026-08-13 (Asia/Shanghai)

This ledger records the failed approaches and diagnostic evidence that led to
Network Decomplexer. It complements the infrastructure ledger rather than
copying live credentials, private peer data or ephemeral logs into this public
repository.

## Starting requirements

The original goal was a simple enterprise VPN experience: stable device
identity, access to private networks, regional public egress and use of the
K3S cluster's existing multi-path network. RouterOS IKEv2 was operationally
simple but could not express Clash-style domain geography or choose among LA,
KL and domestic paths per destination. A full-tunnel design also sent traffic
through an overseas gateway when direct domestic access was preferable.

The cluster already had Cilium and BGP. Those components provide node, Pod and
Service L3 reachability; they do not classify a phone's individual domain
requests. Treating every roaming phone as a BGP node would mix rapidly changing
device location with stable cluster routing authority and was rejected.

## NetBird control-plane deployment

NetBird Community was selected because it is self-hostable and avoids a
per-device SaaS pricing dependency. The control plane was exposed at
`access.re8ch.com:8443` because public 443 was unavailable. Public DNS remained
under the in-cluster ExternalDNS/edge controllers.

Routing peers were placed in LA and domestic locations. The early assumption
that every peer needed at least four cores and 4 GiB RAM was removed after the
LA peer demonstrated that routing capacity should be measured and capped, not
inferred from an arbitrary machine size. The LA peer was sized as a bounded
150 Mbps edge instead.

External relay candidates were tested separately from routing peers. A relay
being reachable does not prove that a routing peer provides the expected exit
address, DNS result or throughput. Likewise, the dashboard's green peer status
only proves recent management connectivity; it does not prove a current
WireGuard handshake or useful transferred bytes.

## GeoDB domain-resource experiment

The first implementation compiled maintained MetaCubeX GeoSite categories into
NetBird Network domain resources. The visible result on mobile was roughly 962
resources. That number was not the full GeoSite data set: it was a reduced set
of registrable-domain wildcards for selected overseas categories.

The pinned complete CN snapshot contains 111,293 suffixes and 5,814 collapsed
IPv4/IPv6 CIDRs. Expanding the complete data set into NetBird resources would
create far more dynamic DNS route updates and still lose rule semantics such as
category precedence, domain keywords, process rules and DNS context.

The resource model worked as a canary: Android could reach the LA route after
DNS and gateway corrections. It did not prove that Network resources are an
appropriate general GeoSite engine.

## DNS and transparent-gateway findings

Domestic DNS answers for overseas services were observed to be unsuitable for
the LA egress path. The routing peer therefore needed trustworthy overseas DNS
or the destination could be routed correctly but still connect to a poisoned
or inappropriate address.

R640 was converted into an isolated NetBird-plus-Mihomo transparent gateway.
Mihomo classified the full pinned snapshot locally. A dedicated WireGuard path
to MikroTik represented domestic direct egress, preventing RouterOS from
classifying the already-classified flow a second time. This proved the desired
policy semantics on Linux:

- CN domain/CIDR to the domestic WAN;
- non-CN destination to LA;
- NetBird management, overlay and RFC1918 destinations evaluated first;
- no Cilium/BGP or host default-route takeover.

The Linux probe showed that the gateway path functioned end to end. Android
failures after that point were therefore client-specific rather than proof that
the K3S/Mihomo gateway was broken.

## Bandwidth and path-selection findings

NetBird route selection is primary/standby or latency-oriented. It is not
per-flow ECMP and does not aggregate the advertised bandwidth of multiple cloud
computers. A 200 Mbps provider label is a capacity ceiling, not evidence that a
single relayed phone flow will achieve 200 Mbps.

Measured throughput was affected by relay use, retransmits, path RTT, loss,
gateway capacity and the single-flow congestion controller. This led to the
distributed egress Path Controller model: EWMA latency, loss, utilization,
measured throughput and quota contribute to a score; a 15 percent improvement
and 60-second minimum hold prevent flapping. Native Mihomo fallback remains
available if the controller stops.

## Android identity findings

Android peers initially had one-day login expiration enabled. Moving networks
could coincide with an expired user session and appear as if the device had
lost its stored identity. A durable device private key and a durable user
refresh credential are different things: keeping the WireGuard key does not
make an expired login valid.

Later Android client changes improved session-expiry handling and profile
reuse. Android became usable after the gateway and login issues were separated.
This is why Network Decomplexer stores device identity and OIDC refresh state
independently and supports revoking either one.

## iOS connection-state investigation

The iPhone appeared connected in the NetBird API. A routing peer inspection
provided stronger evidence:

- `iphone-harry.netbird.selfhosted` was `Connected` from the LA peer;
- connection type was relayed through the Guangzhou relay;
- a recent WireGuard handshake existed;
- both received and transmitted byte counters increased;
- the domestic router remained idle.

This ruled out a purely cosmetic dashboard connection and showed that a data
tunnel existed. It did not explain the user-visible problem: while watching
video, the iOS navigation/status VPN indicator refreshed repeatedly.

The iOS application version was `0.3.3`; the embedded NetBird Core version was
`0.75.0`. Confusing these two version spaces initially produced an incorrect
upgrade recommendation. They must always be reported separately.

Upstream iOS history contained fixes for connection-state flicker, dynamic DNS
route status, extension crashes during network flapping, duplicate login RPCs,
stale IPv6 state and late Go callbacks. More importantly, the deployed design
caused new video/CDN DNS answers to update dynamic NetBird routes. Repeatedly
calling `setTunnelNetworkSettings` can make iOS visibly transition the VPN
state even though management remains connected.

The conclusion was not merely to debounce the icon. The architectural mistake
was using NetBird dynamic domain routes as a substitute for a local GeoSite
engine. A video session can discover many CDN hostnames; every new answer must
not rebuild system tunnel settings.

## macOS findings

The original request also reported that macOS could not connect. The previous
iOS-only fork did not claim macOS support and had `SUPPORTS_MACCATALYST=NO`.
Network Decomplexer now treats macOS as a first-class platform:

- iOS 18+ uses a Packet Tunnel app extension;
- macOS 15+ initially uses the same target through Mac Catalyst;
- both platforms share the local policy and Go data plane;
- the Catalyst Packet Tunnel must be separately signed and physically tested;
- a native macOS System Extension remains optional for login-window service.

The macOS target must not silently fall back to the old NetBird-only utun path.
Parity means the same `DIRECT`, `NETBIRD` and `SMART_EGRESS` decisions and the
same signed artifact lifecycle.

## Alternatives rejected

### Keep RouterOS IKEv2 as the only client

Rejected as the final smart-routing client because it cannot evaluate the full
local GeoSite rule set. It remains a legitimate conservative enterprise-access
option and domestic egress component.

### Put the complete GeoSite set into NetBird Networks

Rejected because it is incomplete as a rules engine and creates dynamic system
route churn, especially harmful on iOS.

### Ask the cluster for every routing decision

Rejected because it introduces latency and makes ordinary browsing depend on
the policy API. The cluster distributes signed snapshots and health hints; the
device decides locally.

### Run NetBird and a Clash/Mihomo VPN simultaneously

Rejected on iOS because two Packet Tunnel providers compete for the same VPN
slot. Network Decomplexer uses one system tunnel and makes NetBird a userspace
outbound.

### Let Mihomo replace NetBird identity and ACLs

Rejected because public proxy credentials are not an enterprise device mesh.
NetBird retains device keys, management sync, ICE/Relay and ACL enforcement.

### Make phones Cilium/BGP nodes

Rejected because roaming endpoints and cluster infrastructure have different
failure domains and address authority. Cilium/BGP remains inside the K3S L3
fabric.

## Final decision

Network Decomplexer owns one Packet Tunnel. Mihomo ingests packets and performs
local DNS/Geo classification. NetBird WireGuard runs as a userspace netstack
outbound for enterprise destinations. Hysteria2, Trojan TLS and a NetBird Relay
egress form the public cross-region path chain. Signed policy, GeoDB artifacts
and health hints are synchronized periodically and cached; no per-flow cloud
lookup occurs.

The private `cloud-functions` repository is pinned as a development-only
submodule so client compatibility tests follow the exact policy and GeoDB
producer revision. Runtime applications never clone it, and it is excluded from
all Xcode targets and application bundles.

## Evidence still required

- build the iOS and Mac Catalyst Packet Tunnel with the required Apple SDKs;
- connect the sole utun packet pump to the embedded Mihomo core;
- expose the live NetBird netstack dialer as the `NETBIRD` outbound;
- validate TCP, UDP, DNS, IPv4 and IPv6 on physical iPhone and Mac;
- demonstrate no VPN indicator churn during video/CDN discovery;
- perform Wi-Fi/cellular/Ethernet roaming and sleep/wake tests;
- block UDP to verify Trojan fallback, then block direct TLS to verify Relay;
- run 24-hour memory, jetsam/crash and identity-persistence acceptance;
- deploy the policy API only after cluster and Qwen preflight pass.
