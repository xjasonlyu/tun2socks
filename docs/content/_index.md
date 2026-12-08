---
title: tun2socks
layout: hextra-home
---

{{< hextra/hero-container
  image="images/icon.png"
  imageTitle="tun2socks"
  imageLink="docs"
  imageWidth="300"
  imageHeight="300"
  imageClass="hx:max-md:hidden"
>}}

{{< hextra/hero-badge link="https://github.com/xjasonlyu/tun2socks" >}}
  <div class="hx:w-2 hx:h-2 hx:rounded-full hx:bg-primary-400"></div>
  <span>Free, open source</span>
  {{< icon name="arrow-circle-right" attributes="height=14" >}}
{{< /hextra/hero-badge >}}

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

<div class="hx:mb-6 hx:flex hx:flex-wrap" style="gap: 0.75rem">
{{< hextra/hero-button text="Get Started" link="docs" >}}
{{< hextra/hero-button text="Download" link="https://github.com/xjasonlyu/tun2socks/releases" style="background: transparent; color: inherit; border: 1px solid rgba(127,127,127,.4)" >}}
</div>

{{< /hextra/hero-container >}}

<div class="hx:mt-12 hx:mb-4">
{{< hextra/hero-section heading="h3" >}}One command to tunnel everything{{< /hextra/hero-section >}}
</div>

<div class="hx:w-full">

```sh
tun2socks --device tun://tun0 --proxy socks5://host:port
```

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
    link="docs/usage/proxy-models"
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
    link="docs/networking/interface-and-routes"
  >}}
  {{< hextra/feature-card
    title="User-Space Networking"
    icon="lightning-bolt"
    subtitle="Leverages the gVisor network stack for enhanced performance and flexibility."
    link="docs/usage/memory-optimization"
  >}}
{{< /hextra/feature-grid >}}

<div class="hx:mt-16 hx:mb-4">
{{< hextra/hero-section heading="h3" >}}Fast by design{{< /hextra/hero-section >}}
</div>

<div class="hx:mb-6 hx:text-gray-600 hx:dark:text-gray-400">
  Over a 10G link with 10 parallel connections, tun2socks reaches about 70% of the raw upload speed and 78% of the raw download speed, ahead of other tun2socks implementations.
</div>

<a href="docs/benchmarks/" class="hx:w-full hx:block">
  <img src="images/benchmark.png" alt="tun2socks benchmark" width="1980" height="610" style="width: 100%; height: auto; border-radius: 1rem;" />
</a>

<div class="hx:mt-6">
{{< hextra/hero-button text="See benchmarks" link="docs/benchmarks" >}}
</div>
