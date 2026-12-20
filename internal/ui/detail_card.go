package ui

import (
	"math"
	"time"

	"github.com/HubertBiyo/rim/internal/i18n"
	"github.com/HubertBiyo/rim/internal/model"
	"github.com/HubertBiyo/rim/internal/win32"
)

func (p *FloatingPanel) drawDetailCard(c *win32.LayeredCanvas, snap model.AppSettings, pal Palette, slot slotRect, now time.Time, isZh bool) {
	s := p.scale
	a := p.cardAlpha
	u := p.store.Usage(slot.provider)
	info, _ := model.FindProvider(slot.provider)

	bodyW := 250 * s
	pad := 18 * s
	headerH := 20 * s
	rowGap := 14 * s
	ptrW := 20 * s
	ptrH := 40 * s
	hGap := 8 * s
	cornerR := 20 * s

	rowH := 46 * s
	if snap.UsageBarStyle == model.BarSegmented {
		rowH = 52 * s
	}
	if snap.ShowsForecast {
		rowH += 16 * s
	}

	numRows := len(u.Windows)
	if numRows > 6 {
		numRows = 6
	}
	bodyH := pad*2 + headerH
	if u.State == model.StateUnavailable && len(u.Windows) == 0 {
		bodyH += rowGap + 38*s
	} else {
		bodyH += float32(numRows) * (rowGap + rowH)
		if len(u.Windows) == 0 && u.CreditBalance != "" {
			bodyH += rowGap + 24*s
		} else if u.CreditBalance != "" && len(u.Windows) > 0 {
			bodyH += rowGap + 18*s
		}
	}
	if u.State == model.StateStale {
		bodyH += rowGap + 16*s
	}

	var bx, by, ptrCenter float32
	dock := p.liveDock
	if !dock.IsHorizontal() {
		if p.cardOpensRight {
			bx = p.railX + p.railW + hGap + ptrW
			p.cardRect = win32.RectF{X: bx - ptrW, Y: by, W: bodyW + ptrW, H: bodyH}
		} else {
			bx = p.railX - hGap - ptrW - bodyW
			p.cardRect = win32.RectF{X: bx, Y: by, W: bodyW + ptrW, H: bodyH}
		}
		by = clampF(slot.cy-bodyH/2, 4*s, maxF(4*s, float32(p.winH)-bodyH-4*s))
		ptrCenter = p.ptrCoord - by
		p.cardRect.Y = by
	} else {
		bx = clampF(slot.cx-bodyW/2, 4*s, maxF(4*s, float32(p.winW)-bodyW-4*s))
		if p.cardOpensDown {
			by = p.railY + p.railH + hGap + ptrW
			p.cardRect = win32.RectF{X: bx, Y: by - ptrW, W: bodyW, H: bodyH + ptrW}
		} else {
			by = p.railY - hGap - ptrW - bodyH
			p.cardRect = win32.RectF{X: bx, Y: by, W: bodyW, H: bodyH + ptrW}
		}
		ptrCenter = p.ptrCoord - bx
	}

	bubblePath := BuildUsageBubblePath(dock, p.cardOpensRight, p.cardOpensDown, snap.UsesRoundEnds,
		bx, by, bodyW, bodyH, ptrW, ptrH, cornerR, ptrCenter)
	if bubblePath != 0 {
		c.FillPath(bubblePath, win32.RGBAlpha(pal.CardBg, uint8(255*a)))
		if pal.IsLight || snap.Surface == model.SurfaceTranslucent {
			borderCol := win32.RGBAlpha(pal.CardBorder, uint8(float32((pal.CardBorder>>24)&0xFF)*a))
			c.DrawPath(bubblePath, 1.0, borderCol, false)
		}
		win32.DeletePath(bubblePath)
	}

	// Header: icon + "{Name} Usage" + optional plan badge
	iconSz := 16 * s
	iconCol := win32.RGBAlpha(pal.TextPrimary, uint8(255*a))
	title := i18n.TF("%s Usage", "%s 用量", info.DisplayName)
	c.DrawSVGIcon(info.Icon, bx+pad, by+pad+2*s, iconSz, iconCol)

	planW := float32(0)
	if u.Plan != "" {
		planW = 62 * s
	}
	c.DrawText(title, bx+pad+iconSz+8*s, by+pad, bodyW-pad*2-iconSz-8*s-planW, headerH, 14*s, true, win32.AlignNear, win32.AlignCenter, iconCol, true)
	if u.Plan != "" {
		pillX := bx + bodyW - pad - planW + 4*s
		c.FillRoundRect(pillX, by+pad+1*s, planW-4*s, 18*s, 9*s, win32.ARGB(uint8(32*a), 255, 255, 255))
		c.DrawText(u.Plan, pillX+4*s, by+pad+1*s, planW-12*s, 18*s, 10*s, true, win32.AlignCenter, win32.AlignCenter, win32.RGBAlpha(pal.TextSecondary, uint8(255*a)), true)
	}

	curY := by + pad + headerH + rowGap

	if u.State == model.StateUnavailable && len(u.Windows) == 0 {
		c.DrawText(u.Reason.Message(isZh), bx+pad, curY, bodyW-pad*2, 38*s, 12*s, false, win32.AlignNear, win32.AlignNear, win32.RGBAlpha(pal.TextSecondary, uint8(255*a)), false)
		return
	}

	if len(u.Windows) == 0 && u.CreditBalance != "" {
		c.DrawText(i18n.T("Credit balance", "可用余额"), bx+pad, curY, 100*s, 20*s, 12*s, false, win32.AlignNear, win32.AlignCenter, win32.RGBAlpha(pal.TextSecondary, uint8(255*a)), true)
		c.DrawText(u.CreditBalance, bx+pad+100*s, curY, bodyW-pad*2-100*s, 22*s, 14*s, true, win32.AlignFar, win32.AlignCenter, win32.RGBAlpha(pal.TextPrimary, uint8(255*a)), true)
		return
	}

	barW := bodyW - pad*2
	for idx := 0; idx < numRows; idx++ {
		w := u.Windows[idx]
		c.DrawText(w.DisplayName(isZh), bx+pad, curY, barW, 15*s, 11.5*s, false, win32.AlignNear, win32.AlignNear, win32.RGBAlpha(pal.TextPrimary, uint8(255*a)), true)
		curY += 15*s + 7*s

		fillCol := win32.RGBAlpha(UsageColor(w.UsedFraction, w.IsExhausted, snap.WarningThreshold, pal.IsLight, ""), uint8(255*a))
		fillFrac := w.UsedFraction
		if snap.ShowsRemaining && !w.IsExhausted {
			fillFrac = w.RemainingFraction()
		}

		if snap.UsageBarStyle == model.BarSegmented {
			barH := 12 * s
			tickW := 2.5 * s
			tickGap := 2.0 * s
			cnt := int((barW + tickGap) / (tickW + tickGap))
			if cnt < 4 {
				cnt = 4
			}
			lit := int(math.Round(fillFrac * float64(cnt)))
			if fillFrac > 0 && lit == 0 {
				lit = 1
			}
			trackCol := win32.RGBAlpha(pal.BarTrack, uint8(float32((pal.BarTrack>>24)&0xFF)*a))
			for t := 0; t < cnt; t++ {
				tx := bx + pad + float32(t)*(tickW+tickGap)
				col := trackCol
				if t < lit {
					col = fillCol
				}
				c.FillRoundRect(tx, curY, tickW, barH, 1.2*s, col)
			}
			curY += barH + 7*s
		} else {
			barH := 6 * s
			trackCol := win32.RGBAlpha(pal.BarTrack, uint8(float32((pal.BarTrack>>24)&0xFF)*a))
			c.FillRoundRect(bx+pad, curY, barW, barH, barH/2, trackCol)
			fw := float32(fillFrac) * barW
			if fillFrac > 0 && fw < barH {
				fw = barH
			}
			if fw > 0 {
				c.FillRoundRect(bx+pad, curY, fw, barH, barH/2, fillCol)
			}
			curY += barH + 7*s
		}

		pctStr := i18n.TF("%s Used", "已用 %s", w.PercentText(false))
		if snap.ShowsRemaining {
			pctStr = i18n.TF("%s Left", "剩余 %s", w.PercentText(true))
		}
		pctCol := win32.RGBAlpha(pal.TextSecondary, uint8(255*a))
		if w.IsExhausted || w.UsedFraction >= 1 {
			pctCol = fillCol
			pctStr = i18n.T("Exhausted", "已用尽")
		}
		rst := model.FormatResetCountdown(w.ResetsAt, now, isZh)
		c.DrawText(pctStr, bx+pad, curY, barW*0.44, 15*s, 11.5*s, false, win32.AlignNear, win32.AlignNear, pctCol, true)
		if rst != "" {
			c.DrawText(rst, bx+pad+barW*0.44, curY, barW*0.56, 15*s, 11.5*s, false, win32.AlignFar, win32.AlignNear, win32.RGBAlpha(pal.TextMuted, uint8(255*a)), true)
		}
		curY += 15 * s

		if snap.ShowsForecast {
			if eta, ok := w.ProjectedExhaustion(now); ok {
				mins := int(eta.Minutes())
				var etaStr string
				if mins >= 60 {
					etaStr = i18n.TF("At this pace, runs out in %dh %dm", "按当前速度约 %d小时%d分 后用尽", mins/60, mins%60)
				} else {
					etaStr = i18n.TF("At this pace, runs out in %dm", "按当前速度约 %d 分钟后用尽", mins)
				}
				c.DrawText(etaStr, bx+pad, curY+3*s, barW, 14*s, 10.5*s, false, win32.AlignNear, win32.AlignNear, win32.RGBAlpha(UsageColor(0.85, false, snap.WarningThreshold, pal.IsLight, ""), uint8(255*a)), true)
			}
			curY += 16 * s
		}
		curY += rowGap
	}

	if u.CreditBalance != "" && len(u.Windows) > 0 {
		c.DrawText(i18n.TF("Balance: %s", "余额：%s", u.CreditBalance), bx+pad, curY, barW, 16*s, 11*s, false, win32.AlignNear, win32.AlignNear, win32.RGBAlpha(pal.TextSecondary, uint8(255*a)), true)
		curY += 18 * s
	}
	if u.State == model.StateStale {
		c.DrawText(model.FormatObservedAgo(u.ObservedAt, now, isZh), bx+pad, curY, barW, 14*s, 10.5*s, false, win32.AlignNear, win32.AlignNear, win32.RGBAlpha(pal.TextMuted, uint8(255*a)), true)
	}
}
