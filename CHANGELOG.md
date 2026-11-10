# Changelog

## Unreleased

## 0.1.0 (2026-11-10, test release)

### Added
- Reflash a Skyworth router from its bootloader over a network cable, using Skyworth's multicast upgrade.
- One program each for Windows, macOS and Linux (x86-64 and ARM), with nothing to install. It opens in the browser, in the AlphaWRT look, in light or dark.
- Choose the firmware and the network port, set the gap between packets, and see each router that reports back and whether it's flashed.
- Warns when the file isn't a tclinux image, the usual mistake of picking the sysupgrade file.
- `-file` and `-port` run it without a browser, for a machine without a desktop.

### Known issues
- Not yet tested on a router.
- The binaries aren't signed, so Windows and macOS warn when you first open them. The README says how to get past that.
