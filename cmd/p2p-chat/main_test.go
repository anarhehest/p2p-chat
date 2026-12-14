package main

import "testing"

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
