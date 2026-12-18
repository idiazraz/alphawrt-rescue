// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Razman Zaidi
package main

import (
	"bytes"
	"testing"
)

func TestPacket(t *testing.T) {
	data := bytes.Repeat([]byte{0xAB}, 2*1024+10) // 3 blocks, last one short
	if totalBlocks(len(data)) != 3 {
		t.Fatal("block count")
	}
	p := buildPacket(data, 1)
	if len(p) != 1048 || p[0] != 1 || p[2] != 1 || p[3] != 0 || string(p[4:12]) != "SKYWORTH" {
		t.Fatalf("first header % x", p[:24])
	}
	if p[18] != 0x0a || p[19] != 0x08 || p[20] != 0 || p[21] != 0 { // 2058 LE
		t.Fatalf("size % x", p[18:22])
	}
	last := buildPacket(data, 3)
	if last[0] != 2 || last[2] != 3 || last[24+9] != 0xAB || last[24+10] != 0 || len(last) != 1048 {
		t.Fatal("last block type, number or padding")
	}
	if !bytes.Equal(buildPacket(data, 2)[24:], data[1024:2048]) {
		t.Fatal("payload")
	}
}

func TestReply(t *testing.T) {
	r := make([]byte, 256)
	copy(r, "SKYWORTH")
	copy(r[8:], []byte{0x00, 0x1a, 0x2b, 0x3c, 0x4d, 0x5e})
	r[14] = 1
	mac, op, ok := parseReply(r)
	if !ok || mac != "00:1A:2B:3C:4D:5E" || op != 1 {
		t.Fatal(mac, op, ok)
	}
	if _, _, ok := parseReply([]byte("NOTSKYWO.......")); ok {
		t.Fatal("bad magic accepted")
	}
}
