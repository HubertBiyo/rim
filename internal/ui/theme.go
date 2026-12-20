package ui

import (
	"strconv"
	"strings"

	"github.com/HubertBiyo/rim/internal/model"
	"github.com/HubertBiyo/rim/internal/win32"
)

type Palette struct {
	IsLight       bool
	PanelBg       uint32
	PanelBorder   uint32
	CardBg        uint32
	CardBorder    uint32
	TextPrimary   uint32
	TextSecondary uint32
	TextMuted     uint32
	RingTrack     uint32
	RingCenter    uint32
	BarTrack      uint32
	Divider       uint32
	HoverBg       uint32
}

func GetPalette(surface model.SurfaceStyle, glassOpacity int) Palette {
	if surface == model.SurfaceAuto {
		if win32.IsSystemLightTheme() {
			surface = model.SurfaceLight
		} else {
			surface = model.SurfaceObsidian
		}
	}
	if surface == model.SurfaceLight {
		return Palette{
			IsLight:       true,
			PanelBg:       win32.ARGB(242, 245, 246, 249),
			PanelBorder:   win32.ARGB(0, 0, 0, 0),
			CardBg:        win32.ARGB(250, 250, 251, 253),
			CardBorder:    win32.ARGB(28, 0, 0, 0),
			TextPrimary:   win32.ARGB(255, 20, 22, 26),
			TextSecondary: win32.ARGB(255, 84, 90, 102),
			TextMuted:     win32.ARGB(255, 130, 136, 148),
			RingTrack:     win32.ARGB(56, 0, 0, 0),
			RingCenter:    win32.ARGB(255, 236, 238, 243),
			BarTrack:      win32.ARGB(56, 0, 0, 0),
			Divider:       win32.ARGB(255, 226, 230, 236),
			HoverBg:       win32.ARGB(30, 0, 0, 0),
		}
	}
	alpha := uint8(228)
	if surface == model.SurfaceTranslucent {
		if glassOpacity < 25 {
			glassOpacity = 25
		}
		if glassOpacity > 100 {
			glassOpacity = 100
		}
		alpha = uint8(float64(glassOpacity) * 2.55)
	}
	return Palette{
		IsLight:       false,
		PanelBg:       win32.ARGB(alpha, 22, 23, 27),
		PanelBorder:   win32.ARGB(0, 0, 0, 0),
		CardBg:        win32.ARGB(244, 24, 26, 31),
		CardBorder:    win32.ARGB(36, 255, 255, 255),
		TextPrimary:   win32.ARGB(255, 255, 255, 255),
		TextSecondary: win32.ARGB(255, 174, 180, 192),
		TextMuted:     win32.ARGB(255, 120, 126, 138),
		RingTrack:     win32.ARGB(64, 255, 255, 255),
		RingCenter:    win32.ARGB(255, 28, 30, 36),
		BarTrack:      win32.ARGB(64, 255, 255, 255),
		Divider:       win32.ARGB(34, 255, 255, 255),
		HoverBg:       win32.ARGB(28, 255, 255, 255),
	}
}

func UsageColor(usedFraction float64, isExhausted bool, warningThresholdPct int, isLight bool, customHex string) uint32 {
	if isExhausted || usedFraction >= 0.90 {
		if isLight {
			return win32.ARGB(255, 255, 59, 48)
		}
		return win32.ARGB(255, 255, 69, 58)
	}
	if customHex != "" {
		if c, ok := ParseHexARGB(customHex); ok {
			return c
		}
	}
	if usedFraction >= 0.80 {
		if isLight {
			return win32.ARGB(255, 224, 168, 0)
		}
		return win32.ARGB(255, 255, 214, 10)
	}
	if isLight {
		return win32.ARGB(255, 20, 22, 26)
	}
	return win32.ARGB(255, 255, 255, 255)
}

func ParseHexARGB(hex string) (uint32, bool) {
	s := strings.TrimPrefix(strings.TrimSpace(hex), "#")
	if len(s) != 6 {
		return 0, false
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return 0, false
	}
	r := uint8((v >> 16) & 0xFF)
	g := uint8((v >> 8) & 0xFF)
	b := uint8(v & 0xFF)
	return win32.ARGB(255, r, g, b), true
}

func BrandColorARGB(rgb uint32, isLight bool) uint32 {
	if rgb == 0 {
		if isLight {
			return win32.ARGB(255, 24, 26, 32)
		}
		return win32.ARGB(255, 236, 240, 246)
	}
	return win32.RGBAlpha(rgb, 255)
}
