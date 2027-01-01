package config

import "testing"

func TestRequireLoopbackAddr(t *testing.T) {
	if err := requireLoopbackAddr("127.0.0.1:8080"); err != nil {
		t.Fatal(err)
	}
	if err := requireLoopbackAddr("[::1]:8080"); err != nil {
		t.Fatal(err)
	}
	if err := requireLoopbackAddr("0.0.0.0:8080"); err == nil {
		t.Fatal("public bind must fail")
	}
	if err := requireLoopbackAddr("localhost:8080"); err == nil {
		t.Fatal("hostname bind must fail")
	}
}
