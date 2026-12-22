package ui

import (
	"strings"
	"time"

	"github.com/HubertBiyo/rim/internal/i18n"
	"github.com/HubertBiyo/rim/internal/model"
	"github.com/HubertBiyo/rim/internal/win32"
)

func (p *FloatingPanel) render() {
	if p.hwnd == 0 || p.winW <= 0 || p.winH <= 0 {
		return
	}
	snap := p.settings.Snapshot()
	enabled := p.settings.OrderedEnabled()
	if !snap.IsPanelVisible || len(enabled) == 0 {
		return
	}

	c := p.ensureCanvas()
	c.Clear(0)

	pal := GetPalette(snap.Surface, snap.GlassOpacity)
	s := p.scale
	dock := p.liveDock
	open := p.openness
	dim := p.idleDim
	if dim < 0.35 || dim > 1.0 {
		dim = 1.0
	}

	bx, by, bw, bh := p.railX, p.railY, p.railW, p.railH
	if dock.IsDocked() && open < 0.999 {
		sx, sy, sw, sh := p.sliverBounds(dock)
		bx = sx + (p.railX-sx)*open
		by = sy + (p.railY-sy)*open
		bw = sw + (p.railW-sw)*open
		bh = sh + (p.railH-sh)*open
	}

	fillColor := win32.RGBAlpha(pal.PanelBg, uint8(float32((pal.PanelBg>>24)&0xFF)*dim))
	borderColor := win32.RGBAlpha(pal.PanelBorder, uint8(float32((pal.PanelBorder>>24)&0xFF)*dim))
	if dock.IsDocked() && open < 0.25 {
		alert := false
		for _, id := range enabled {
			u := p.store.Usage(id)
			if u.State != model.StateUnavailable {
				if head := u.HeadlineWindow(snap.PinnedWindows[string(id)]); head != nil {
					if head.IsExhausted || head.UsedFraction >= 1 {
						fillColor = win32.ARGB(235, 196, 48, 56)
						alert = true
						break
					}
					if head.UsedFraction >= float64(snap.WarningThreshold)/100.0 {
						fillColor = win32.ARGB(230, 235, 102, 102)
						alert = true
					}
				}
			}
		}
		if !alert {
			fillColor = win32.RGBAlpha(pal.TextMuted, 115)
		}
	}

	berthPath := BuildDockBerthPath(dock, snap.UsesRoundEnds, open, bx, by, bw, bh, s)
	if berthPath != 0 {
		c.FillPath(berthPath, fillColor)
		if open >= 0.25 {
			c.DrawPath(berthPath, 1.0, borderColor, false)
		}
		win32.DeletePath(berthPath)
	}

	if open > 0.45 {
		contentAlpha := clampF((open-0.45)/0.55, 0, 1) * dim
		now := time.Now()
		horiz := dock.IsHorizontal()
		iconSz := 10.5 * s
		batW := 30 * s
		batH := 14 * s
		batR := 3.8 * s
		capW := 1.8 * s
		capH := 5 * s
		totalBatW := batW + 1.5*s + capW

		for i, slot := range p.slots {
			u := p.store.Usage(slot.provider)
			pinned := snap.PinnedWindows[string(slot.provider)]
			fracPtr, figText, isSpent, hasReading := u.RailFigure(pinned, snap.ShowsRemaining)
			info, _ := model.FindProvider(slot.provider)

			if i == p.hoveredIdx && p.cardVisible {
				c.FillRoundRect(slot.x+2*s, slot.y+2*s, slot.w-4*s, slot.h-4*s, 7*s, win32.ARGB(uint8(24*contentAlpha), 255, 255, 255))
			}

			var iconX, iconY, bx0, by0 float32
			if horiz {
				gap := 3.5 * s
				rowW := iconSz + gap + totalBatW
				left := slot.cx - rowW/2
				iconX = left
				iconY = slot.cy - iconSz/2
				bx0 = left + iconSz + gap
				by0 = slot.cy - batH/2
			} else {
				gap := 2.5 * s
				groupH := iconSz + gap + batH
				top := slot.cy - groupH/2
				iconX = slot.cx - iconSz/2
				iconY = top
				bx0 = slot.cx - totalBatW/2
				by0 = top + iconSz + gap
			}

			iconAlpha := uint8(255 * contentAlpha)
			if !hasReading {
				iconAlpha = uint8(110 * contentAlpha)
			}
			iconCol := win32.ARGB(iconAlpha, 255, 255, 255)
			if pal.IsLight {
				iconCol = win32.ARGB(iconAlpha, 20, 22, 26)
			}
			if !c.DrawSVGIcon(info.Icon, iconX, iconY, iconSz, iconCol) {
				c.DrawText(info.DisplayName[:1], iconX, iconY, iconSz, iconSz, 8.5*s, true, win32.AlignCenter, win32.AlignCenter, iconCol, false)
			}

			isRef := snap.AnimatesActivity && p.isProviderSpinning(slot.provider, now)
			drawFrac := 0.0
			fillRatio := float32(1.0)
			if isRef {
				fillRatio = 0.45
			}
			var fillCol uint32
			if fracPtr != nil {
				used := *fracPtr
				fillCol = UsageColor(used, isSpent, snap.WarningThreshold, pal.IsLight, snap.RingColors[string(slot.provider)])
				drawFrac = used
				if snap.ShowsRemaining && !isSpent {
					drawFrac = 1 - used
				}
			}

			trackCol, capCol, txtCol := batteryPillColors(pal.IsLight, hasReading, u.State == model.StateStale, fillCol, contentAlpha, pal.TextPrimary)
			bodyPath := win32.NewRoundRectPath(bx0, by0, batW, batH, batR)
			if bodyPath != 0 {
				c.FillPath(bodyPath, trackCol)
				if fracPtr != nil && drawFrac > 0 {
					fw := batW * clampF(float32(drawFrac), 0, 1)
					if fw < 2.2*s {
						fw = 2.2 * s
					}
					c.SetClipPath(bodyPath)
					c.FillRect(bx0, by0, fw, batH, win32.RGBAlpha(fillCol, uint8(255*contentAlpha*fillRatio)))
					c.ResetClip()
				}
				win32.DeletePath(bodyPath)
			}
			c.FillRoundRect(bx0+batW+1.5*s, by0+(batH-capH)/2, capW, capH, 0.9*s, capCol)

			txt := strings.TrimSuffix(figText, "%")
			if txt == "" {
				txt = "—"
			}
			c.DrawText(txt, bx0, by0, batW, batH, 9.0*s, true, win32.AlignCenter, win32.AlignCenter, txtCol, true)
		}
	}

	if p.cardAlpha > 0.02 && p.hoveredIdx >= 0 && p.hoveredIdx < len(p.slots) && !p.dragging && open > 0.85 {
		p.drawDetailCard(c, snap, pal, p.slots[p.hoveredIdx], time.Now(), i18n.IsChinese())
	} else {
		p.cardRect = win32.RectF{}
	}

	c.CommitToWindow(p.hwnd, p.winX, p.winY)
}

func batteryPillColors(isLight, hasReading, isStale bool, fillCol uint32, contentAlpha float32, textPrimary uint32) (uint32, uint32, uint32) {
	if !hasReading {
		if isLight {
			return win32.ARGB(uint8(38*contentAlpha), 0, 0, 0),
				win32.ARGB(uint8(72*contentAlpha), 20, 22, 26),
				win32.RGBAlpha(textPrimary, uint8(120*contentAlpha))
		}
		return win32.ARGB(uint8(42*contentAlpha), 255, 255, 255),
			win32.ARGB(uint8(72*contentAlpha), 255, 255, 255),
			win32.RGBAlpha(textPrimary, uint8(120*contentAlpha))
	}

	txtAlpha := uint8(255 * contentAlpha)
	if isStale {
		txtAlpha = uint8(190 * contentAlpha)
	}
	capCol := win32.ARGB(uint8(116*contentAlpha), 255, 255, 255)
	if isLight {
		capCol = win32.ARGB(uint8(116*contentAlpha), 20, 22, 26)
	}

	if isLightFill(fillCol) {
		trackCol := win32.ARGB(uint8(124*contentAlpha), 255, 255, 255)
		if isLight {
			trackCol = win32.ARGB(uint8(52*contentAlpha), 0, 0, 0)
		}
		return trackCol, capCol, win32.ARGB(txtAlpha, 18, 19, 23)
	}

	trackCol := win32.ARGB(uint8(56*contentAlpha), 255, 255, 255)
	if isLight {
		trackCol = win32.ARGB(uint8(138*contentAlpha), 0, 0, 0)
	}
	return trackCol, capCol, win32.ARGB(txtAlpha, 255, 255, 255)
}

func isLightFill(argb uint32) bool {
	r := float64((argb >> 16) & 0xFF)
	g := float64((argb >> 8) & 0xFF)
	b := float64(argb & 0xFF)
	return (0.299*r + 0.587*g + 0.114*b) > 165
}
