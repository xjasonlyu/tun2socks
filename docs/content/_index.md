---
title: tun2socks
layout: hextra-home
---

<div class="hx:mt-6 hx:mb-6">
{{< hextra/hero-headline >}}
  Route every packet&nbsp;<br class="hx:sm:block hx:hidden" />through your proxy
{{< /hextra/hero-headline >}}
</div>

<div class="hx:mb-12">
{{< hextra/hero-subtitle >}}
  tun2socks turns any proxy into a system-wide tunnel,&nbsp;<br class="hx:sm:block hx:hidden" />powered by the gVisor user-space TCP/IP stack.
{{< /hextra/hero-subtitle >}}
</div>

<div class="hx:mb-6">
{{< hextra/hero-button text="Get Started" link="docs" >}}
</div>

<div class="hx:mt-6"></div>

{{< hextra/feature-grid >}}
  {{< hextra/feature-card
    title="Universal Proxying"
    icon="globe-alt"
    subtitle="Transparently routes all network traffic from any application through a proxy."
  >}}
  {{< hextra/feature-card
    title="Multi-Protocol"
    icon="switch-horizontal"
    subtitle="Supports HTTP, SOCKS, Shadowsocks, SSH and Relay proxies with optional authentication."
    link="docs/usage/proxy-models"
  >}}
  {{< hextra/feature-card
    title="Cross-Platform"
    icon="desktop-computer"
    subtitle="Runs on Linux, macOS, Windows, FreeBSD and OpenBSD with platform-specific optimizations."
    link="docs/getting-started/examples"
  >}}
  {{< hextra/feature-card
    title="Gateway Mode"
    icon="server"
    subtitle="Acts as a Layer 3 gateway to route traffic from other devices on the same network."
  >}}
  {{< hextra/feature-card
    title="Full IPv6 Compatibility"
    icon="globe"
    subtitle="Natively supports IPv6, and tunnels IPv4 over IPv6 and vice versa."
  >}}
  {{< hextra/feature-card
    title="User-Space Networking"
    icon="lightning-bolt"
    subtitle="Leverages the gVisor network stack for enhanced performance and flexibility."
    link="docs/benchmarks"
  >}}
{{< /hextra/feature-grid >}}
