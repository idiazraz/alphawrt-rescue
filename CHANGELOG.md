# Changelog

## Unreleased

### Added
- **Checks the firmware is official before sending.** A file from a signed AlphaWRT release goes out as before, and the app shows which release it came from. Anything else (a rebranded copy, your own build, stock firmware) needs a "send anyway" first, or `-allow-unsigned` without the browser. It checks against the release's `SHA256SUMS` and `SHA256SUMS.sig` next to the file, or online on GitHub.
- **Signed releases.** Each release now has a `SHA256SUMS.sig` signed with the AlphaWRT release key, so you can check that a download is an official image (see "Check that a download is official" in the README).

### Changed
- Confirmed working on a GN630V (thanks to the user in #1). The README drops the "not yet tested" warning and adds their tips: power-cycle if the router doesn't take the file, what the lights show while flashing, and holding reset if it still shows `SKYMESH-…` after.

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
