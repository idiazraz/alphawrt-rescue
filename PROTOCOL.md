# Skyworth multicast upgrade protocol

Worked out from Skyworth's Windows upgrade tool, which this project does not
ship. AlphaWRT Rescue implements it in `blast.go`.

Source: `SkyMulticastUpgrade.exe`, PE32 i386 GUI, statically-linked MFC
(VS2010), no packer. sha256 `7b0a3539…e6a3`. Decoded with radare2; all socket
logic lives in one region `0x404600–0x404d90`.

## Transport

| Direction | Socket | Address | Notes |
|---|---|---|---|
| PC → box (firmware) | UDP | `224.0.0.22:666` | `sendto` flags `MSG_DONTROUTE` (stays on segment), `SO_SNDBUF`=1 MiB, `SO_BROADCAST` on, egress bound to the chosen NIC IP |
| box → PC (status) | UDP port `777` | — | Windows tool uses a raw socket and filters IP proto 17 + len ≥ 284 + port 777; a plain UDP bind to `0.0.0.0:777` receives the same datagrams |

`224.0.0.22` is normally the IGMPv3 group; the bootloader reuses it as a
link-local data group (TTL 1, never routed).

## Firmware packet — fixed 1048 bytes (0x418)

24-byte header + 1024-byte payload. Built once (static fields), then only the
per-block fields change. `0x506ca0` = memcpy, `0x5067f0` = memset (zero-pad).

| Offset | Size | Field |
|---|---|---|
| 0 | 1 | type: `1` = data / more blocks, `2` = **last block** (`setge`+`inc` on block==total) |
| 1 | 1 | 0 |
| 2–3 | 2 | block number, **little-endian, 1-based** |
| 4–11 | 8 | `"SKYWORTH"` magic |
| 12–17 | 6 | 0 (reserved) |
| 18–21 | 4 | total file size, little-endian |
| 22–23 | 2 | 0 |
| 24–1047 | 1024 | firmware payload; chunk = file[(block-1)*1024 : +1024], last block zero-padded |

`total_blocks = ceil(filesize / 1024)` (asm: `(size + (size&1023)) >> 10`).

## Send loop

Blocks `1..N` sent in order, then the counter **wraps back to 1 and repeats**
— the tool blasts continuously until the user hits Stop, so a box powered on
mid-stream still catches a full cycle. Pacing: `GetTickCount`, progress
updated every 200 ms; the UI "Packet rate" / "Interval" sliders set the
inter-packet delay (Rescue's `-gap`, default 2 ms).

## Box reply — 256-byte UDP payload on port 777

The Windows tool receives on a raw socket and filters: IP proto 17, UDP dest
port 777, UDP payload length exactly 256 (total IP packet ≥ 284), and the
payload's first 8 bytes == `"SKYWORTH"`. It then posts the 256 bytes to the
dialog (msg `0x403`, handler `0x402c80`), which decodes:

| Offset | Size | Field |
|---|---|---|
| 0–7 | 8 | `"SKYWORTH"` echoed back |
| 8–13 | 6 | device **MAC** (formatted `%02X:%02X:%02X:%02X:%02X:%02X`) |
| 14 | 1 | **opcode / status**: `1` = upgrade success (→ "Upgrade successful machine" list); any other value → `"mac: %s, invalid opcode: %d"` (in-progress / error / ack code) |
| 15–255 | 241 | unused by the tool |

In Rescue a plain UDP socket bound to `0.0.0.0:777` receives the
256-byte payload directly (no IP/UDP headers), so it parses from offset 0.
`parseReply()` implements exactly this. The meaning of non-1 opcodes beyond
"not done yet" still wants confirming against a real box.

## What the bootloader does with it

From how EN75xx bootloaders handle multicast upgrade in general (Skyworth's
build differs in the tag and its place in the header):

- It only listens during its boot countdown, so the sender must already be
  running when the box is powered on. The first valid packet keeps it in
  upgrade mode, and the LEDs change.
- Packets shorter than 1048 bytes are ignored.
- Blocks must arrive in sequence. A missing block throws away what it has
  and it starts over from the next packet, which is why the sender cycles,
  and why a longer gap helps on a lossy link.
- Once it holds a whole image it checks the size against the flash, checks the
  image header and checksum, writes it, and reports success.

## Not verified on hardware

Decoded statically only. Confirm against a real Skyworth box in recovery mode
before trusting: the group/port, that the bootloader accepts this exact
framing, and the reply layout.
