package ui

import (
	"testing"

	"github.com/HubertBiyo/rim/internal/win32"
)

func TestBatteryPillColors(t *testing.T) {
	white := win32.ARGB(255, 255, 255, 255)
	dark := win32.ARGB(255, 18, 19, 23)
	yellow := win32.ARGB(255, 255, 214, 10)
	red := win32.ARGB(255, 255, 69, 58)

	cases := []struct {
		name      string
		isLight   bool
		hasRead   bool
		isStale   bool
		fillCol   uint32
		wantTrack uint32
		wantTxt   uint32
	}{
		{
			name:      "dark theme white fill uses medium-light track and unified dark text",
			isLight:   false,
			hasRead:   true,
			fillCol:   white,
			wantTrack: win32.ARGB(124, 255, 255, 255),
			wantTxt:   dark,
		},
		{
			name:      "dark theme yellow fill uses medium-light track and unified dark text",
			isLight:   false,
			hasRead:   true,
			fillCol:   yellow,
			wantTrack: win32.ARGB(124, 255, 255, 255),
			wantTxt:   dark,
		},
		{
			name:      "dark theme red fill uses dark track and unified white text",
			isLight:   false,
			hasRead:   true,
			fillCol:   red,
			wantTrack: win32.ARGB(56, 255, 255, 255),
			wantTxt:   white,
		},
		{
			name:      "light theme dark fill uses medium-dark track and unified white text",
			isLight:   true,
			hasRead:   true,
			fillCol:   win32.ARGB(255, 20, 22, 26),
			wantTrack: win32.ARGB(138, 0, 0, 0),
			wantTxt:   white,
		},
		{
			name:      "stale reading dims unified ink",
			isLight:   false,
			hasRead:   true,
			isStale:   true,
			fillCol:   white,
			wantTrack: win32.ARGB(124, 255, 255, 255),
			wantTxt:   win32.ARGB(190, 18, 19, 23),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gotTrack, _, gotTxt := batteryPillColors(tc.isLight, tc.hasRead, tc.isStale, tc.fillCol, 1.0, white)
			if gotTrack != tc.wantTrack || gotTxt != tc.wantTxt {
				t.Fatalf("got track=%#08x txt=%#08x, want track=%#08x txt=%#08x", gotTrack, gotTxt, tc.wantTrack, tc.wantTxt)
			}
		})
	}
}
