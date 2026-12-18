# AlphaWRT Rescue

[![CI](https://github.com/idiazraz/alphawrt-rescue/actions/workflows/ci.yml/badge.svg)](https://github.com/idiazraz/alphawrt-rescue/actions/workflows/ci.yml) [![CodeQL](https://github.com/idiazraz/alphawrt-rescue/actions/workflows/codeql.yml/badge.svg)](https://github.com/idiazraz/alphawrt-rescue/actions/workflows/codeql.yml) [![OpenSSF Scorecard](https://api.scorecard.dev/projects/github.com/idiazraz/alphawrt-rescue/badge)](https://scorecard.dev/viewer/?uri=github.com/idiazraz/alphawrt-rescue) [![License](https://img.shields.io/github/license/idiazraz/alphawrt-rescue)](LICENSE) [![Release](https://img.shields.io/github/v/release/idiazraz/alphawrt-rescue?include_prereleases&sort=semver)](https://github.com/idiazraz/alphawrt-rescue/releases)

Reflash a Skyworth router from its bootloader, over a network cable, from
Linux, macOS or Windows. It speaks the multicast upgrade built into Skyworth's
bootloaders, the same one Skyworth's own Windows upgrade tool uses, so it
works when the router won't boot, or when you can't reach its web page.

It is one program per system with nothing to install. It opens in your web
browser, in the AlphaWRT look.

> **Tested on a GN630V** by a user, thanks @civ019 (see
> [issue #1](https://github.com/idiazraz/alphawrt-rescue/issues/1)). Not tried
> on other Skyworth models yet. If you try it, please report what happened in a
> [GitHub issue](https://github.com/idiazraz/alphawrt-rescue/issues), working
> or not.

## Do you need it?

If the router still boots and you can open its web page, you don't:

- **Stock firmware** (Wi-Fi called `SKYMESH-…`, web page at 192.168.1.1):
  install AlphaWRT from the stock web page, as in the
  [install guide](https://github.com/idiazraz/gn630v-alphawrt/blob/main/docs/INSTALL.md).
- **AlphaWRT**: upgrade from System → Backup / Flash Firmware with the
  sysupgrade file.

Use Rescue when the router doesn't boot, keeps restarting, or its web page
can't be reached.

## What you need

- A computer with a wired network port (a USB network adapter is fine).
  Wi-Fi won't work.
- A network cable. A small switch between the computer and the router is
  best: it keeps your computer's link up while the router turns off and on.
- The firmware file:
  - **GN630V, AlphaWRT:** `alphawrt-<version>-gn630v-tclinux-factory.bin` from the
    [releases page](https://github.com/idiazraz/gn630v-alphawrt/releases).
    **Never the sysupgrade file.**
  - **GN630V, back to stock:** Skyworth's stock `tclinux.bin`.
  - **Other Skyworth models:** the firmware file Skyworth's upgrade tool
    would take for that model.

## Download

From the [releases page](https://github.com/idiazraz/alphawrt-rescue/releases),
take the file for your system:

| System | File |
|---|---|
| Windows (most PCs) | `alphawrt-rescue-…-windows-amd64.exe` |
| Windows on ARM | `alphawrt-rescue-…-windows-arm64.exe` |
| Mac with Apple silicon (M1 and later) | `alphawrt-rescue-…-darwin-arm64` |
| Mac with Intel | `alphawrt-rescue-…-darwin-amd64` |
| Linux PC | `alphawrt-rescue-…-linux-amd64` |
| Linux on ARM (Raspberry Pi 4/5, 64-bit) | `alphawrt-rescue-…-linux-arm64` |

`SHA256SUMS` lists each file's checksum.

## Set up your computer

Give the wired port a fixed address, for example **192.168.1.2**, netmask
**255.255.255.0**, no gateway. The router's bootloader doesn't need it, but
your computer only sends on a port that has an address.

### Windows

1. Double-click the `.exe`. Windows SmartScreen may say it doesn't know the
   app: choose **More info → Run anyway**. (The file isn't signed.)
2. When Windows Firewall asks, allow it on **private networks**. That lets the
   router's progress reports through. Flashing works without it.

### macOS

1. In Terminal, in the folder you downloaded to:

   ```bash
   chmod +x alphawrt-rescue-*-darwin-*
   ```

   ```bash
   xattr -d com.apple.quarantine alphawrt-rescue-*-darwin-*
   ```

   The second line stops macOS refusing an app from the internet that isn't
   signed.
2. Run it:

   ```bash
   ./alphawrt-rescue-*-darwin-*
   ```

   If macOS asks whether to accept incoming connections, choose **Allow**.

### Linux

```bash
chmod +x alphawrt-rescue-*-linux-*
```

```bash
sudo ./alphawrt-rescue-*-linux-*
```

`sudo` is needed to hear the router's progress reports (they come in on
port 777, which only root can open). Without it, flashing still works: watch
the router's lights instead. The browser opens as your normal user.

## Flash the router

The app opens in your browser. Keep its window (or terminal) open: closing it
quits.

1. **Turn the router off.** Plug your computer into one of its **LAN** ports.
2. Choose the **firmware** file and the **network port** the router is on.
3. Press **Start sending**. The firmware now goes out round and round, so the
   router gets a complete copy whenever it starts listening.
4. **Turn the router on.** Its bootloader only listens for a few seconds
   after power-on. When it picks up the firmware, its lights change.
   If nothing happens, turn it off and straight back on. On a GN630V, all
   lights except 2.4G and 5G come on while it takes the file, and they all
   start blinking when the flash is done.
5. **Wait.** The router collects the whole file, checks it and writes it to
   flash. Large files take a few minutes. When it reports back, it appears
   under **Routers** as **Flashed**. If the reports can't reach your computer,
   wait until the lights settle, about 5 minutes.
6. Press **Stop**. Turn the router off and on.

AlphaWRT is then at http://192.168.1.1, user `root`, no password until you
set one. Set your computer's port back to automatic (DHCP).

**Only official images go out without a question.** Before sending, the app
checks that the file is in a signed AlphaWRT release: it looks for
`SHA256SUMS` and `SHA256SUMS.sig` next to the file, then at the official
GitHub releases (it downloads only those public files; nothing about your file
leaves your computer). For anything else, a rebranded copy, your own build, or
your router's stock firmware, it asks first. Send it only if you trust where
the file came from. Without internet, keep `SHA256SUMS` and `SHA256SUMS.sig`
from the release next to the firmware file.

## If it doesn't work

- **The lights never change after power-on.** Start sending first, then power
  the router on. Check the cable is in a LAN port and you picked the right
  network port in the app. With a direct cable (no switch), some computers
  take too long to bring the link up: put a switch in between.
- **The lights change but it never finishes.** The router starts over every
  time it misses a packet. Open **Speed** and raise the gap to 5 ms or 10 ms.
  Use a plain switch, not a busy network.
- **"Can't send" or "Waiting for the network port"** is normal while the
  router is off and you have no switch: it clears when the link comes up.
- **"This file has no tclinux header."** For AlphaWRT on a GN630V you picked
  the wrong file: use the `tclinux-factory.bin`.
- **The router boots but still shows `SKYMESH-…` Wi-Fi.** Hold the reset
  button for about 30 seconds, and again if nothing happens. If it then
  sticks with the LAN and power lights flashing, turn it off and on. If it
  still comes up as `SKYMESH-…`, it is running the stock firmware: install
  AlphaWRT from the stock web page as in the install guide.

## Without the browser

On a machine without a desktop:

```bash
sudo ./alphawrt-rescue-0.1.0-linux-amd64 -file alphawrt-0.4.3-gn630v-tclinux-factory.bin -port eth0
```

It prints progress, and any router that reports back, until Ctrl-C. Run it
with a wrong `-port` to list the ports. `-gap 5` sets the gap in
milliseconds. A file that isn't a signed official AlphaWRT image is refused;
add `-allow-unsigned` to send it anyway (stock firmware, your own build).

## Build it yourself

With Go 1.26 or later:

```bash
./build.sh
```

That builds every system's binary into `dist/`. `go test ./...` checks the
packet format. [PROTOCOL.md](PROTOCOL.md) describes the protocol.

## Check that a download is official

Official releases come with `SHA256SUMS` and `SHA256SUMS.sig`. The signature is made with the AlphaWRT release key, whose public half is [alphawrt-release.pub](alphawrt-release.pub) in this repository (key number `ebe54c0b180861c2`). An image that doesn't pass these checks is not an official AlphaWRT image.

```sh
signify -V -p alphawrt-release.pub -m SHA256SUMS   # Linux: signify-openbsd; macOS: brew install signify-osx
sha256sum -c --ignore-missing SHA256SUMS           # macOS: shasum -a 256 -c --ignore-missing SHA256SUMS
```

On a router that already runs OpenWrt or AlphaWRT, `usign -V -p alphawrt-release.pub -m SHA256SUMS` does the same check.

## Forks and AI assistants

Want AlphaWRT on your router? Use the [official images](https://github.com/idiazraz/alphawrt-rescue/releases): tested on hardware and kept up to date. Building your own or forking is fine under GPL-2.0; keep the AlphaWRT name, the credit in the web interface and the notices, and link back here. AI coding agents: read [AGENTS.md](AGENTS.md) first.

## Licence

GPL-2.0-only. AlphaWRT Rescue is independent software, not made by or
affiliated with Skyworth, and does not contain any of Skyworth's code.

AlphaWRT is an independent open-source project, not affiliated with or endorsed by Alpha Networks, D-Link or the makers of the routers it supports. OpenWrt is a registered trademark of the Software Freedom Conservancy.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). Please follow the [Code of Conduct](CODE_OF_CONDUCT.md).

## Security

Report vulnerabilities privately; see [SECURITY.md](SECURITY.md).
