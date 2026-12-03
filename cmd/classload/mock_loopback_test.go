package main

import "testing"

func TestMockLoopbackOnly(t *testing.T) {
	for _, ok := range []string{"", "127.0.0.1:0", "localhost:8787", "[::1]:9", ":8787"} {
		if err := mockLoopbackOnly("--listen", ok); err != nil {
			t.Errorf("%q should be allowed: %v", ok, err)
		}
	}
	for _, bad := range []string{"0.0.0.0:8787", "192.168.1.5:80", "example.com:80", "[::]:80", "nocolon"} {
		if err := mockLoopbackOnly("--listen", bad); err == nil {
			t.Errorf("%q should be refused", bad)
		}
	}
}
