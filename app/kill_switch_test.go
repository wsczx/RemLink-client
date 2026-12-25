package app

import "testing"

func TestDisableKillSwitchNoRecursion(t *testing.T) {
	if err := ApplyKillSwitch(false); err != nil {
		t.Fatal(err)
	}
	disableKillSwitchSafe()
	if killSwitchOn.Load() {
		t.Fatal("kill switch should be off")
	}
}
