// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Razman Zaidi
// AlphaWRT Rescue: reflash a Skyworth router from its bootloader over the
// network (Skyworth's multicast upgrade), from Linux, macOS or Windows.
//
//	alphawrt-rescue                           opens the app in your browser
//	alphawrt-rescue -file fw.bin -port eth0   no browser, prints progress
//
// Only signed official AlphaWRT images are sent without asking (see verify.go).
package main

import (
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"time"
)

//go:embed web
var webFS embed.FS

var version = "dev"

const maxFirmware = 64 << 20

func main() {
	file := flag.String("file", "", "firmware to send (no browser)")
	port := flag.String("port", "", "network port the router is on, e.g. eth0, en5, Ethernet")
	gap := flag.Float64("gap", 2, "milliseconds between packets")
	addr := flag.String("listen", "127.0.0.1:0", "address for the app's web page")
	noOpen := flag.Bool("no-browser", false, "don't open the browser")
	unsigned := flag.Bool("allow-unsigned", false, "send a file that isn't a signed official AlphaWRT image (stock firmware, your own build)")
	flag.Parse()

	b := NewBlaster()
	if *file != "" {
		headless(b, *file, *port, *gap, *unsigned)
		return
	}

	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatal(err)
	}
	url := "http://" + ln.Addr().String() + "/"
	fmt.Printf("AlphaWRT Rescue %s\nOpen %s in your browser. Keep this window open; close it to quit.\n", version, url)
	if !*noOpen {
		openBrowser(url)
	}
	log.Fatal(http.Serve(ln, handler(b, ln.Addr().String())))
}

func handler(b *Blaster, host string) http.Handler {
	web, _ := fs.Sub(webFS, "web")
	mux := http.NewServeMux()
	mux.Handle("GET /", http.FileServerFS(web))
	mux.HandleFunc("GET /api/state", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"state": b.State(), "ports": Ifaces(), "version": version, "os": runtime.GOOS})
	})
	mux.HandleFunc("POST /api/start", func(w http.ResponseWriter, r *http.Request) {
		data, err := io.ReadAll(io.LimitReader(r.Body, maxFirmware+1))
		if err == nil && len(data) > maxFirmware {
			err = fmt.Errorf("file too big (64 MiB at most)")
		}
		gap, _ := strconv.ParseFloat(r.URL.Query().Get("gap"), 64)
		signed := ""
		if err == nil {
			if signed, err = verify(data, ""); err != nil && r.URL.Query().Get("unsigned") != "1" {
				http.Error(w, err.Error(), http.StatusConflict) // the page asks before sending it anyway
				return
			}
			err = b.Start(filepath.Base(r.URL.Query().Get("name")), data, r.URL.Query().Get("port"),
				time.Duration(max(gap, 0.1)*float64(time.Millisecond)), signed)
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeJSON(w, b.State())
	})
	mux.HandleFunc("POST /api/stop", func(w http.ResponseWriter, r *http.Request) {
		b.Stop()
		writeJSON(w, b.State())
	})
	// Only this app's own page may drive it: a web page elsewhere can't set
	// X-AlphaWRT without a CORS preflight (never answered), and a rebound
	// DNS name fails the Host check.
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h, p, _ := net.SplitHostPort(r.Host)
		_, want, _ := net.SplitHostPort(host)
		if p != want || (h != "127.0.0.1" && h != "localhost" && r.Host != host) || (r.Method == "POST" && r.Header.Get("X-AlphaWRT") != "1") {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		mux.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(v)
}

func openBrowser(url string) {
	var c *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		c = exec.Command("open", url)
	case "windows":
		c = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		c = exec.Command("xdg-open", url)
		// under sudo, open the browser as the real user: browsers refuse root
		if u := os.Getenv("SUDO_USER"); u != "" && os.Geteuid() == 0 {
			c = exec.Command("sudo", "-u", u, "xdg-open", url)
		}
	}
	if err := c.Start(); err != nil {
		fmt.Println("Couldn't open a browser:", err)
	}
}

func headless(b *Blaster, file, port string, gap float64, allowUnsigned bool) {
	data, err := os.ReadFile(file)
	if err == nil && port == "" {
		err = fmt.Errorf("-port is required")
	}
	signed := ""
	if err == nil {
		if signed, err = verify(data, file); err != nil {
			if !allowUnsigned {
				fmt.Fprintln(os.Stderr, "Refused:", err)
				fmt.Fprintln(os.Stderr, "For stock firmware or a file you trust, run again with -allow-unsigned.")
				os.Exit(1)
			}
			fmt.Println("Warning:", err)
			err = nil
		} else {
			fmt.Println("Official AlphaWRT image:", signed)
		}
	}
	if err == nil {
		err = b.Start(filepath.Base(file), data, port, time.Duration(gap*float64(time.Millisecond)), signed)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		fmt.Fprintln(os.Stderr, "Network ports:")
		for _, i := range Ifaces() {
			fmt.Fprintf(os.Stderr, "  %-12s %s\n", i.Name, i.IP)
		}
		os.Exit(1)
	}
	if s := b.State(); s.Warning != "" {
		fmt.Println("Warning:", s.Warning)
	}
	fmt.Printf("Sending %s (%d blocks) on %s. Now power the router on. Ctrl-C to stop.\n", file, totalBlocks(len(data)), port)
	seen := map[string]bool{}
	for range time.Tick(time.Second) {
		s := b.State()
		msg := s.Link
		if msg == "" {
			msg = fmt.Sprintf("pass %d, block %d/%d", s.Pass, s.Block, s.Blocks)
		}
		fmt.Printf("\r%-70.70s", msg)
		if s.Listen != "" && !seen["listen"] {
			seen["listen"] = true
			fmt.Println("\n" + s.Listen)
		}
		for _, x := range s.Boxes {
			k := x.MAC + strconv.Itoa(int(x.Opcode))
			if !seen[k] {
				seen[k] = true
				st := fmt.Sprintf("status %d", x.Opcode)
				if x.Done {
					st = "FLASHED: power it off and on"
				}
				fmt.Printf("\n%s (%s): %s\n", x.MAC, x.IP, st)
			}
		}
	}
}
