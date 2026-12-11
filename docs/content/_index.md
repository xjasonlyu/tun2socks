---
title: tun2socks
layout: hextra-home
---

<div class="hx:w-full hx:flex hx:flex-col hx:items-center hx:text-center hx:mt-8">

{{< hextra/hero-badge link="https://github.com/xjasonlyu/tun2socks" >}}
  <div class="hx:w-2 hx:h-2 hx:rounded-full hx:bg-primary-400"></div>
  <span>Free, open source</span>
  {{< icon name="arrow-circle-right" attributes="height=14" >}}
{{< /hextra/hero-badge >}}

<div class="hx:mt-6 hx:mb-6">
{{< hextra/hero-headline style="font-size: clamp(2.5rem, 7vw, 5rem); line-height: 1.05; letter-spacing: -0.04em;" >}}
  Route every packet&nbsp;<br class="hx:sm:block hx:hidden" />through your proxy
{{< /hextra/hero-headline >}}
</div>

<div class="hx:mb-12">
{{< hextra/hero-subtitle style="font-size: clamp(1.125rem, 2.2vw, 1.5rem); line-height: 1.5;" >}}
  tun2socks turns any proxy into a system-wide tunnel,&nbsp;<br class="hx:sm:block hx:hidden" />powered by the gVisor user-space TCP/IP stack.
{{< /hextra/hero-subtitle >}}
</div>

<div class="hx:mb-6 hx:flex hx:flex-wrap hx:justify-center" style="gap: 0.75rem">
{{< hextra/hero-button text="Get Started" link="docs" style="font-size: 1.0625rem; padding: 0.875rem 1.75rem;" >}}
{{< hextra/hero-button text="Download" link="https://github.com/xjasonlyu/tun2socks/releases" style="font-size: 1.0625rem; padding: 0.875rem 1.75rem; background: transparent; color: inherit; border: 1px solid rgba(127,127,127,.4)" >}}
</div>

</div>

<div class="hx:mt-12"></div>

{{< hextra/feature-grid >}}
  {{< hextra/feature-card
    title="Universal Proxying"
    icon="globe-alt"
    subtitle="Transparently routes all network traffic from any application through a proxy."
    link="docs/getting-started/examples"
  >}}
  {{< hextra/feature-card
    title="Multi-Protocol"
    icon="switch-horizontal"
    subtitle="Supports HTTP, SOCKS4, SOCKS5, Shadowsocks, SSH and Relay proxies with optional authentication."
    link="docs/usage/proxy-protocols"
  >}}
  {{< hextra/feature-card
    title="Cross-Platform"
    icon="desktop-computer"
    subtitle="Runs on Linux, macOS, Windows, FreeBSD and OpenBSD with platform-specific optimizations."
    link="docs/getting-started/install"
  >}}
  {{< hextra/feature-card
    title="Gateway Mode"
    icon="server"
    subtitle="Acts as a Layer 3 gateway to route traffic from other devices on the same network."
    link="docs/getting-started/docker#gateway-mode"
  >}}
  {{< hextra/feature-card
    title="Full IPv6 Compatibility"
    icon="globe"
    subtitle="Natively supports IPv6, and tunnels IPv4 over IPv6 and vice versa."
    link="docs/networking/interfaces-and-routes"
  >}}
  {{< hextra/feature-card
    title="User-Space Networking"
    icon="lightning-bolt"
    subtitle="Leverages the gVisor network stack for enhanced performance and flexibility."
    link="docs/usage/memory-optimization"
  >}}
{{< /hextra/feature-grid >}}

