package main

import (
	"log"
	"os"
	"path/filepath"
	"testing"
)

func TestResolveDisplayName(t *testing.T) {
	tests := []struct {
		name     string
		userName string
		peerID   string
		want     string
	}{
		{name: "explicit name wins", userName: "alice", peerID: "12D3KooWS8zkdEh7jAYmPxzLE8hxZ4Qy7vtBDUfiqJjKmysGazE1", want: "alice"},
		{name: "last six of peer id", userName: "", peerID: "abcdefghij", want: "efghij"},
		{name: "exactly six chars", userName: "", peerID: "abcdef", want: "abcdef"},
		{name: "shorter than six", userName: "", peerID: "abc", want: "abc"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := resolveDisplayName(tt.userName, tt.peerID); got != tt.want {
				t.Fatalf("resolveDisplayName(%q, %q) = %q, want %q", tt.userName, tt.peerID, got, tt.want)
			}
		})
	}
}

func TestValidatePort(t *testing.T) {
	for _, port := range []int{1, 9000, 65533} {
		if err := validatePort(port); err != nil {
			t.Fatalf("validatePort(%d) = %v, want nil", port, err)
		}
	}
	for _, port := range []int{-1, 0, 65534, 65535} {
		if err := validatePort(port); err == nil {
			t.Fatalf("validatePort(%d) = nil, want error", port)
		}
	}
}

func TestSetupLoggingRotatesLargeFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "p2p-chat.log")
	if err := os.WriteFile(path, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(path, maxLogSize+1); err != nil {
		t.Fatal(err)
	}

	out, flags := log.Writer(), log.Flags()
	t.Cleanup(func() {
		log.SetOutput(out)
		log.SetFlags(flags)
	})

	f, err := setupLogging(path)
	if err != nil {
		t.Fatalf("setupLogging: %v", err)
	}
	defer f.Close()

	if _, err := os.Stat(path + ".old"); err != nil {
		t.Fatalf("rotated file missing: %v", err)
	}
	if info, err := os.Stat(path); err != nil || info.Size() != 0 {
		t.Fatalf("new log file should be fresh, stat err=%v", err)
	}
}
