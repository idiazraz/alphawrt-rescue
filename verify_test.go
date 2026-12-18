// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Razman Zaidi
package main

import (
	"os"
	"strings"
	"testing"
)

// testdata holds the real SHA256SUMS, SHA256SUMS.sig and manifest of
// gn630v-alphawrt v0.5.1.
func TestVerify(t *testing.T) {
	sums, _ := os.ReadFile("testdata/SHA256SUMS")
	sig, _ := os.ReadFile("testdata/SHA256SUMS.sig")
	man, _ := os.ReadFile("testdata/alphawrt-0.5.1-gn630v.manifest")
	if !signedSums(sums, sig) {
		t.Fatal("good signature rejected")
	}
	if signedSums(append([]byte("x"), sums...), sig) {
		t.Fatal("signature accepted for changed SHA256SUMS")
	}
	if !listed(sums, man) || listed(sums, append(man, 'x')) {
		t.Fatal("hash lookup")
	}

	repos := releaseRepos
	releaseRepos = nil // offline: only the files next to it count
	defer func() { releaseRepos = repos }()
	if got, err := verify(man, "testdata/alphawrt-0.5.1-gn630v.manifest"); err != nil {
		t.Fatalf("official file refused: %v", err)
	} else if !strings.Contains(got, "next to the file") {
		t.Fatal(got)
	}
	if _, err := verify(append(man, 'x'), "testdata/x"); err == nil {
		t.Fatal("changed file accepted")
	}
}

// The online path, against the real GitHub releases.
func TestVerifyOnline(t *testing.T) {
	if testing.Short() || os.Getenv("CI") != "" { // keep CI off the GitHub API rate limit
		t.Skip("network")
	}
	man, _ := os.ReadFile("testdata/alphawrt-0.5.1-gn630v.manifest")
	got, err := verify(man, "")
	if err != nil || !strings.Contains(got, "v0.5.1") {
		t.Fatalf("got %q, %v", got, err)
	}
	if _, err := verify([]byte("not firmware"), ""); err == nil || !strings.Contains(err.Error(), "not an official") {
		t.Fatalf("unsigned file: %v", err)
	}
}
