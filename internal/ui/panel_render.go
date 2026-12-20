package ui

import (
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
		iconSz := 10.5 * s
		batW := 28 * s
		batH := 12 * s
		batR := 3.2 * s
		batPad := 1.6 * s
		capW := 1.8 * s
		capH := 4.8 * s
		gap := 2.5 * s
		txtH := 12.5 * s
		groupH := iconSz + gap + batH + gap + txtH
		totalBatW := batW + 1.5*s + capW

		for i, slot := range p.slots {
			u := p.store.Usage(slot.provider)
			pinned := snap.PinnedWindows[string(slot.provider)]
			fracPtr, figText, isSpent, hasReading := u.RailFigure(pinned, snap.ShowsRemaining)
			info, _ := model.FindProvider(slot.provider)

			if i == p.hoveredIdx && p.cardVisible {
				c.FillRoundRect(slot.x+2*s, slot.y+2*s, slot.w-4*s, slot.h-4*s, 8*s, win32.ARGB(uint8(24*contentAlpha), 255, 255, 255))
			}

			bx0 := slot.cx - totalBatW/2
			groupTop := slot.cy - groupH/2
			iconY := groupTop
			by0 := iconY + iconSz + gap

			iconAlpha := uint8(255 * contentAlpha)
			if !hasReading {
				iconAlpha = uint8(110 * contentAlpha)
			}
			iconCol := win32.ARGB(iconAlpha, 255, 255, 255)
			if pal.IsLight {
				iconCol = win32.ARGB(iconAlpha, 20, 22, 26)
			}
			if !c.DrawSVGIcon(info.Icon, slot.cx-iconSz/2, iconY, iconSz, iconCol) {
				c.DrawText(info.DisplayName[:1], slot.cx-iconSz/2, iconY, iconSz, iconSz, 8.5*s, true, win32.AlignCenter, win32.AlignCenter, iconCol, false)
			}

			shellAlpha := uint8(96 * contentAlpha)
			trackCol := win32.ARGB(uint8(38*contentAlpha), 255, 255, 255)
			shellCol := win32.ARGB(shellAlpha, 255, 255, 255)
			if pal.IsLight {
				trackCol = win32.ARGB(uint8(32*contentAlpha), 0, 0, 0)
				shellCol = win32.ARGB(shellAlpha, 20, 22, 26)
			}
			c.FillRoundRect(bx0, by0, batW, batH, batR, trackCol)
			c.DrawRoundRect(bx0, by0, batW, batH, batR, 0.9*s, shellCol)
			c.FillRoundRect(bx0+batW+1.5*s, by0+(batH-capH)/2, capW, capH, 0.9*s, shellCol)

			isRef := snap.AnimatesActivity && p.isProviderSpinning(slot.provider, now)
			if fracPtr != nil {
				used := *fracPtr
				baseCol := UsageColor(used, isSpent, snap.WarningThreshold, pal.IsLight, snap.RingColors[string(slot.provider)])
				drawFrac := used
				if snap.ShowsRemaining && !isSpent {
					drawFrac = 1 - used
				}
				fillAlpha := contentAlpha
				if isRef {
					fillAlpha *= 0.45
				}
				if drawFrac > 0 {
					innerMaxW := batW - batPad*2
					innerH := batH - batPad*2
					fw := innerMaxW * clampF(float32(drawFrac), 0, 1)
					if fw < 2.4*s {
						fw = 2.4 * s
					}
					c.FillRoundRect(bx0+batPad, by0+batPad, fw, innerH, 1.8*s, win32.RGBAlpha(baseCol, uint8(255*fillAlpha)))
				}
			}

			txt := figText
			if txt == "" {
				txt = "—"
			}
			txtCol := win32.RGBAlpha(pal.TextPrimary, uint8(255*contentAlpha))
			if !hasReading {
				txtCol = win32.RGBAlpha(pal.TextPrimary, uint8(110*contentAlpha))
			} else if isSpent {
				txtCol = win32.RGBAlpha(UsageColor(1, true, snap.WarningThreshold, pal.IsLight, ""), uint8(255*contentAlpha))
			}
			if u.State == model.StateStale && hasReading {
				txtCol = win32.RGBAlpha(txtCol, uint8(180*contentAlpha))
			}
			lblY := by0 + batH + gap
			c.DrawText(txt, slot.cx-20*s, lblY, 40*s, txtH, 9.6*s, true, win32.AlignCenter, win32.AlignCenter, txtCol, true)
		}
	}

	// Hover detail card with UsageBubbleShape pointer
	if p.cardAlpha > 0.02 && p.hoveredIdx >= 0 && p.hoveredIdx < len(p.slots) && !p.dragging && open > 0.85 {
		p.drawDetailCard(c, snap, pal, p.slots[p.hoveredIdx], time.Now(), i18n.IsChinese())
	} else {
		p.cardRect = win32.RectF{}
	}

	c.CommitToWindow(p.hwnd, p.winX, p.winY)
}
