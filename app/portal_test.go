package app

import (
	"testing"

	"remlink-client/base"
)

func TestIsConnectedMatchesStatusString(t *testing.T) {
	c := &ConnectionManager{svc: Services{Config: base.NewConfig()}}
	c.status = base.StatusConnected
	if got := c.getStatus()["status"]; got != base.StatusConnected.String() {
		t.Fatalf("status string mismatch: %v", got)
	}
	if !c.isConnected() {
		t.Fatal("isConnected should be true when status is connected")
	}
	c.status = base.StatusIdle
	if c.isConnected() {
		t.Fatal("isConnected should be false when status is idle")
	}
}
