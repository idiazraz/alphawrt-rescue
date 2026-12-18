// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Razman Zaidi
// Check that a firmware file is an official AlphaWRT image: its sha256 must be
// listed in a release's SHA256SUMS, signed with the AlphaWRT release key
// (usign/signify format, the same key as alphawrt-release.pub).
package main

import (
	"bufio"
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// releaseKey is the second line of alphawrt-release.pub.
const releaseKey = "RWTr5UwLGAhhwsRlYJ9qQl1Z9VqUXCMGL56qVueaMDOSkQy7V7BPpn6E"

// Repos whose GitHub releases carry official AlphaWRT images.
var releaseRepos = []string{"idiazraz/gn630v-alphawrt", "idiazraz/alphawrt-sk-g7220", "idiazraz/alphawrt-gn630e"}

// blob decodes the second line of a usign file: "Ed", an 8-byte key number, then n bytes.
func blob(file []byte, n int) ([]byte, error) {
	lines := strings.Split(strings.TrimSpace(string(file)), "\n")
	if len(lines) < 2 || !strings.HasPrefix(lines[0], "untrusted comment:") {
		return nil, fmt.Errorf("not a signify/usign file")
	}
	b, err := base64.StdEncoding.DecodeString(strings.TrimSpace(lines[1]))
	if err != nil || len(b) != 10+n || string(b[:2]) != "Ed" {
		return nil, fmt.Errorf("not a signify/usign file")
	}
	return b, nil
}

// signedSums reports whether sig is a valid release-key signature of sums.
func signedSums(sums, sig []byte) bool {
	k, _ := base64.StdEncoding.DecodeString(releaseKey)
	s, err := blob(sig, ed25519.SignatureSize)
	return err == nil && bytes.Equal(s[2:10], k[2:10]) && ed25519.Verify(k[10:], sums, s[10:])
}

// listed reports whether the sha256 of data appears in sums.
func listed(sums, data []byte) bool {
	h := sha256.Sum256(data)
	want := hex.EncodeToString(h[:])
	sc := bufio.NewScanner(bytes.NewReader(sums))
	for sc.Scan() {
		if f := strings.Fields(sc.Text()); len(f) >= 2 && strings.EqualFold(f[0], want) {
			return true
		}
	}
	return false
}

// verify returns where the official copy of data was found, or an error
// saying why it isn't known to be official. It looks next to the file first
// (SHA256SUMS and SHA256SUMS.sig, for offline use), then at the official
// GitHub releases. Only public files are downloaded; nothing about the
// user's file is sent anywhere.
func verify(data []byte, path string) (string, error) {
	if path != "" {
		dir := filepath.Dir(path)
		sums, err1 := os.ReadFile(filepath.Join(dir, "SHA256SUMS"))
		sig, err2 := os.ReadFile(filepath.Join(dir, "SHA256SUMS.sig"))
		if err1 == nil && err2 == nil && signedSums(sums, sig) && listed(sums, data) {
			return "signed SHA256SUMS next to the file", nil
		}
	}
	c := &http.Client{Timeout: 15 * time.Second}
	get := func(url string) ([]byte, error) {
		r, err := c.Get(url)
		if err != nil {
			return nil, err
		}
		defer r.Body.Close()
		if r.StatusCode != 200 {
			return nil, fmt.Errorf("%s: %s", url, r.Status)
		}
		return io.ReadAll(io.LimitReader(r.Body, 1<<20))
	}
	reached := false
	for _, repo := range releaseRepos {
		body, err := get("https://api.github.com/repos/" + repo + "/releases?per_page=100")
		if err != nil {
			continue
		}
		reached = true
		var rels []struct {
			Tag    string `json:"tag_name"`
			Assets []struct {
				Name string `json:"name"`
				URL  string `json:"browser_download_url"`
			} `json:"assets"`
		}
		if json.Unmarshal(body, &rels) != nil {
			continue
		}
		for _, rel := range rels {
			urls := map[string]string{}
			for _, a := range rel.Assets {
				urls[a.Name] = a.URL
			}
			if urls["SHA256SUMS"] == "" || urls["SHA256SUMS.sig"] == "" {
				continue
			}
			sums, err1 := get(urls["SHA256SUMS"])
			sig, err2 := get(urls["SHA256SUMS.sig"])
			if err1 == nil && err2 == nil && signedSums(sums, sig) && listed(sums, data) {
				return "release " + rel.Tag + " of " + repo, nil
			}
		}
	}
	if !reached {
		return "", fmt.Errorf("couldn't check the signature: no internet, and no signed SHA256SUMS next to the file")
	}
	return "", fmt.Errorf("not an official AlphaWRT image: it isn't in any signed AlphaWRT release")
}
