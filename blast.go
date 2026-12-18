// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Razman Zaidi
// Skyworth bootloader multicast upgrade: the protocol and the sender.
// See PROTOCOL.md for the packet layout.
package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"net"
	"sort"
	"sync"
	"time"

	"golang.org/x/net/ipv4"
)

const (
	headerLen  = 24
	payloadLen = 1024
	packetLen  = headerLen + payloadLen // the bootloader drops anything shorter
	group      = "224.0.0.22:666"       // PC -> box, link-local, TTL 1
	replyPort  = 777                    // box -> PC
)

var magic = []byte("SKYWORTH")

func totalBlocks(size int) int { return (size + payloadLen - 1) / payloadLen }

// buildPacket returns the 1048-byte packet for 1-based block of data.
func buildPacket(data []byte, block int) []byte {
	total := totalBlocks(len(data))
	p := make([]byte, packetLen)
	p[0] = 1
	if block == total {
		p[0] = 2
	}
	binary.LittleEndian.PutUint16(p[2:], uint16(block))
	copy(p[4:12], magic)
	binary.LittleEndian.PutUint32(p[18:], uint32(len(data)))
	start := (block - 1) * payloadLen
	copy(p[headerLen:], data[start:min(start+payloadLen, len(data))])
	return p
}

// parseReply decodes a box status datagram: "SKYWORTH", MAC, opcode (1 = done).
func parseReply(b []byte) (mac string, opcode byte, ok bool) {
	if len(b) < 15 || !bytes.Equal(b[:8], magic) {
		return "", 0, false
	}
	m := b[8:14]
	return fmt.Sprintf("%02X:%02X:%02X:%02X:%02X:%02X", m[0], m[1], m[2], m[3], m[4], m[5]), b[14], true
}

// looksLikeTclinux: EN75xx Skyworth boards take a tclinux image (HDR2 header).
func looksLikeTclinux(data []byte) bool { return bytes.HasPrefix(data, []byte("HDR2")) }

type Iface struct {
	Name string `json:"name"`
	IP   string `json:"ip"`
	Up   bool   `json:"up"`
}

// Ifaces lists wired-capable IPv4 interfaces that can send multicast.
func Ifaces() []Iface {
	var out []Iface
	all, _ := net.Interfaces()
	for _, i := range all {
		if i.Flags&net.FlagLoopback != 0 || i.Flags&net.FlagMulticast == 0 {
			continue
		}
		addrs, _ := i.Addrs()
		for _, a := range addrs {
			if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil {
				out = append(out, Iface{i.Name, n.IP.String(), i.Flags&net.FlagRunning != 0})
				break
			}
		}
	}
	return out
}

type Box struct {
	MAC    string    `json:"mac"`
	IP     string    `json:"ip"`
	Opcode byte      `json:"opcode"`
	Done   bool      `json:"done"`
	Seen   time.Time `json:"seen"`
}

type State struct {
	Running bool    `json:"running"`
	File    string  `json:"file"`
	Size    int     `json:"size"`
	Blocks  int     `json:"blocks"`
	Block   int     `json:"block"`
	Pass    int     `json:"pass"`
	Iface   string  `json:"iface"`
	GapMs   float64 `json:"gapMs"`
	Link    string  `json:"link"`   // "" when sending fine, else why not
	Listen  string  `json:"listen"` // "" when replies can be heard, else why not
	Warning string  `json:"warning"`
	Signed  string  `json:"signed"` // where the official copy was found; "" when not checked or not official
	Boxes   []Box   `json:"boxes"`
	Started int64   `json:"started"`
}

type Blaster struct {
	mu    sync.Mutex
	st    State
	boxes map[string]*Box
	stop  chan struct{}
	done  sync.WaitGroup
}

func NewBlaster() *Blaster {
	b := &Blaster{boxes: map[string]*Box{}}
	go b.listen()
	return b
}

func (b *Blaster) State() State {
	b.mu.Lock()
	defer b.mu.Unlock()
	s := b.st
	s.Boxes = nil
	for _, x := range b.boxes {
		s.Boxes = append(s.Boxes, *x)
	}
	sort.Slice(s.Boxes, func(i, j int) bool { return s.Boxes[i].MAC < s.Boxes[j].MAC })
	return s
}

// Start sends data round and round on iface until Stop.
func (b *Blaster) Start(name string, data []byte, iface string, gap time.Duration, signed string) error {
	if len(data) == 0 {
		return fmt.Errorf("the firmware file is empty")
	}
	if totalBlocks(len(data)) > 0xffff {
		return fmt.Errorf("file too big: %d MiB (64 MiB at most)", len(data)>>20)
	}
	ifi, err := net.InterfaceByName(iface)
	if err != nil {
		return fmt.Errorf("network port %q: %v", iface, err)
	}
	b.Stop()
	b.mu.Lock()
	warn := ""
	if !looksLikeTclinux(data) {
		warn = "This file has no tclinux (HDR2) header. For AlphaWRT on a GN630V use the *-tclinux-factory.bin, never the sysupgrade.bin. Other Skyworth models: use their stock firmware file."
	}
	b.st = State{Running: true, File: name, Size: len(data), Blocks: totalBlocks(len(data)),
		Iface: iface, GapMs: float64(gap.Microseconds()) / 1000, Warning: warn, Signed: signed,
		Listen: b.st.Listen, Started: time.Now().Unix()}
	b.boxes = map[string]*Box{}
	b.stop = make(chan struct{})
	b.mu.Unlock()
	b.done.Add(1)
	go b.send(data, ifi, gap, b.stop)
	return nil
}

func (b *Blaster) Stop() {
	b.mu.Lock()
	if b.stop != nil {
		close(b.stop)
		b.stop = nil
	}
	b.mu.Unlock()
	b.done.Wait()
	b.mu.Lock()
	b.st.Running = false
	b.mu.Unlock()
}

func (b *Blaster) set(f func(*State)) {
	b.mu.Lock()
	f(&b.st)
	b.mu.Unlock()
}

func openSender(ifi *net.Interface) (*ipv4.PacketConn, error) {
	c, err := net.ListenPacket("udp4", "0.0.0.0:0")
	if err != nil {
		return nil, err
	}
	c.(*net.UDPConn).SetWriteBuffer(1 << 20)
	p := ipv4.NewPacketConn(c)
	p.SetMulticastTTL(1)
	p.SetMulticastLoopback(false)
	if err := p.SetMulticastInterface(ifi); err != nil {
		c.Close()
		return nil, err
	}
	return p, nil
}

func (b *Blaster) send(data []byte, ifi *net.Interface, gap time.Duration, stop chan struct{}) {
	defer b.done.Done()
	dst, _ := net.ResolveUDPAddr("udp4", group)
	total := totalBlocks(len(data))
	var conn *ipv4.PacketConn
	defer func() {
		if conn != nil {
			conn.Close()
		}
	}()
	// Note: paced by elapsed time, not a sleep per packet: Windows timers
	// are too coarse for a 2 ms gap.
	t0, sent := time.Now(), 0
	for block, pass := 1, 1; ; {
		select {
		case <-stop:
			return
		default:
		}
		if conn == nil {
			var err error
			if conn, err = openSender(ifi); err != nil {
				b.set(func(s *State) { s.Link = "Waiting for the network port: " + err.Error() })
				time.Sleep(500 * time.Millisecond)
				continue
			}
		}
		if ahead := time.Duration(sent)*gap - time.Since(t0); ahead > 0 {
			time.Sleep(min(ahead, 10*time.Millisecond))
			continue
		}
		if _, err := conn.WriteTo(buildPacket(data, block), nil, dst); err != nil {
			// link down while the box is powered off, cable out, etc.: reopen
			b.set(func(s *State) { s.Link = "Can't send (is the cable in?): " + err.Error() })
			conn.Close()
			conn = nil
			time.Sleep(500 * time.Millisecond)
			t0, sent = time.Now(), 0
			continue
		}
		sent++
		if block%64 == 0 || block == total {
			bl, ps := block, pass
			b.set(func(s *State) { s.Block, s.Pass, s.Link = bl, ps, "" })
		}
		if block++; block > total {
			block, pass = 1, pass+1
		}
	}
}

// listen collects box replies on UDP 777 for the life of the program.
func (b *Blaster) listen() {
	c, err := net.ListenUDP("udp4", &net.UDPAddr{Port: replyPort})
	if err != nil {
		b.set(func(s *State) {
			s.Listen = fmt.Sprintf("Can't listen on UDP port %d (%v), so the box can't report back. Flashing still works: watch the box's lights instead. On Linux, run with sudo to see replies.", replyPort, err)
		})
		return
	}
	buf := make([]byte, 2048)
	for {
		n, from, err := c.ReadFromUDP(buf)
		if err != nil {
			continue
		}
		mac, op, ok := parseReply(buf[:n])
		if !ok {
			continue
		}
		b.mu.Lock()
		x := b.boxes[mac]
		if x == nil {
			x = &Box{MAC: mac}
			b.boxes[mac] = x
		}
		x.IP, x.Opcode, x.Seen = from.IP.String(), op, time.Now()
		x.Done = x.Done || op == 1
		b.mu.Unlock()
	}
}
