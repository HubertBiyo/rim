package win32

import "testing"

func TestEnumMonitorsNoCallbackLeak(t *testing.T) {
	for i := 0; i < 2500; i++ {
		mons := EnumMonitors()
		if len(mons) == 0 {
			t.Fatalf("expected at least one monitor on iteration %d", i)
		}
	}
}

func TestIsSystemLightThemeDoesNotPanic(t *testing.T) {
	_ = IsSystemLightTheme()
}
