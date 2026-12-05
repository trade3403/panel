package main

import "testing"

func TestValidateUID(t *testing.T) {
	for _, tc := range []struct {
		uid  int
		euid int
		ok   bool
	}{
		{1000, 1000, true},
		{0, 0, false},
		{1000, 0, false},
		{0, 1000, false},
		{1000, 1001, false},
		{-1, -1, false},
	} {
		if got := validateUID(tc.uid, tc.euid) == nil; got != tc.ok {
			t.Errorf("validateUID(%d, %d) = %v; want %v", tc.uid, tc.euid, got, tc.ok)
		}
	}
}

func TestListenAddress(t *testing.T) {
	if listenAddress != "127.0.0.1:17800" {
		t.Fatal("development listener must remain fixed to loopback")
	}
}
