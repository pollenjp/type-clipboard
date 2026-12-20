package usagesvg

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"
)

// ---- マウスの動きとなぞった先 ----

func bezier(x1, y1, x2, y2 float64) func(float64) float64 {
	curve := func(a, b, u float64) float64 {
		oneMinusU := 1 - u
		return 3*a*u*oneMinusU*oneMinusU + 3*b*u*u*oneMinusU + u*u*u
	}
	return func(x float64) float64 {
		lo, hi := 0.0, 1.0
		for range 40 {
			mid := (lo + hi) / 2
			if curve(x1, x2, mid) < x {
				lo = mid
			} else {
				hi = mid
			}
		}
		return curve(y1, y2, (lo+hi)/2)
	}
}

var easeMove = bezier(0.4, 0.1, 0.2, 1)

func cursorAt(sc Scene, t float64) point {
	pos := sc.cursor
	for _, mv := range sc.moves {
		if t < mv.start {
			return pos
		}
		if t <= mv.end {
			k := easeMove((t - mv.start) / (mv.end - mv.start))
			return point{
				x: pos.x + (mv.to.x-pos.x)*k,
				y: pos.y + (mv.to.y-pos.y)*k,
			}
		}
		pos = mv.to
	}
	return pos
}

func inside(x, y, rx, ry, rw, rh float64) bool {
	return rx <= x && x < rx+rw && ry <= y && y < ry+rh
}

func windowAt(x, y float64) string {
	if inside(x, y, appX, appY, appW, appH) {
		return ""
	}
	for _, wid := range zOrder {
		w, ok := windowByID(wid)
		if !ok {
			continue
		}
		if inside(x, y, float64(w.x), float64(w.y), float64(w.w), float64(w.h)) {
			return wid
		}
	}
	return ""
}

func rowAt(x, y float64) string {
	top := float64(listY + headerH)
	if !inside(x, y, cx, top, cw, float64(rowH*len(listRows))) {
		return ""
	}
	idx := int(math.Floor((y - top) / rowH))
	return listRows[idx].winID
}

func round4(v float64) float64 {
	return math.RoundToEven(v*1e4) / 1e4
}

type snap struct {
	t float64
	s state
}

func simulate(sc Scene) []snap {
	samples := make(map[float64]struct{})
	if sc.hover != "" {
		for _, mv := range sc.moves {
			n := int(math.RoundToEven((mv.end - mv.start) / 0.01))
			for i := range n + 1 {
				samples[round4(mv.start+float64(i)*0.01)] = struct{}{}
			}
		}
	}

	events := slices.Clone(sc.events)
	slices.SortStableFunc(events, func(a, b eventSpec) int {
		return cmp.Compare(a.at, b.at)
	})

	timeSet := make(map[float64]struct{}, len(samples)+len(events))
	for t := range samples {
		timeSet[t] = struct{}{}
	}
	for _, ev := range events {
		timeSet[round4(ev.at)] = struct{}{}
	}
	times := make([]float64, 0, len(timeSet))
	for t := range timeSet {
		times = append(times, t)
	}
	slices.Sort(times)

	cur := sc.base
	snaps := []snap{{t: 0.0, s: sc.base}}
	k := 0
	for _, t := range times {
		next := cur
		for k < len(events) && round4(events[k].at) <= t {
			next = events[k].apply(next)
			k++
		}
		if _, ok := samples[t]; ok {
			p := cursorAt(sc, t)
			switch {
			case sc.hover == "list" && !next.busy:
				next.cand = rowAt(p.x, p.y)
			case sc.hover == "pick" && next.picking:
				next.cand = windowAt(p.x, p.y)
			}
		}
		if next != cur {
			if snaps[len(snaps)-1].t == t {
				snaps[len(snaps)-1] = snap{t: t, s: next}
			} else {
				snaps = append(snaps, snap{t: t, s: next})
			}
			cur = next
		}
	}
	return snaps
}

// ---- 動き (CSS の @keyframes) ----

type easeSpec struct {
	dur    float64
	timing string
}

type timelineEntry struct {
	t float64
	v string
}

type keyframeStop struct {
	t      float64
	v      string
	timing string
}

type motion struct {
	d     float64
	snaps []snap
	rules []string
	names map[string]string
}

func newMotion(sc Scene) *motion {
	return &motion{
		d:     sc.duration,
		snaps: simulate(sc),
		names: make(map[string]string),
	}
}

func (m *motion) timeline(fn func(state) string) []timelineEntry {
	tl := make([]timelineEntry, 0, len(m.snaps))
	for _, sn := range m.snaps {
		v := fn(sn.s)
		if len(tl) == 0 || tl[len(tl)-1].v != v {
			tl = append(tl, timelineEntry{t: sn.t, v: v})
		}
	}
	return tl
}

func (m *motion) never(fn func(state) string) bool {
	tl := m.timeline(fn)
	return len(tl) == 1 && tl[0].t == 0.0 && tl[0].v == cssHidden
}

func (m *motion) attr(fn func(state) string, ease easeSpec, cls string) string {
	tl := m.timeline(fn)
	if len(tl) == 1 {
		if cls != "" {
			return fmt.Sprintf(` class="%s" style="%s"`, cls, tl[0].v)
		}
		return fmt.Sprintf(` style="%s"`, tl[0].v)
	}
	stops := make([]keyframeStop, 0, len(tl)*2)
	prev := ""
	for i, entry := range tl {
		switch {
		case i == 0:
			stops = append(stops, keyframeStop{t: 0.0, v: entry.v, timing: timingStep})
		case ease.timing != "":
			until := m.d
			if i+1 < len(tl) {
				until = tl[i+1].t
			}
			stops = append(stops, keyframeStop{t: entry.t, v: prev, timing: ease.timing})
			stops = append(stops, keyframeStop{t: entry.t + min(ease.dur, until-entry.t), v: entry.v, timing: timingStep})
		default:
			stops = append(stops, keyframeStop{t: entry.t, v: entry.v, timing: timingStep})
		}
		prev = entry.v
	}
	return m.custom(stops, cls)
}

func (m *motion) custom(stops []keyframeStop, cls string) string {
	merged := make([]keyframeStop, 0, len(stops)+1)
	for _, st := range stops {
		if len(merged) > 0 && math.Abs(merged[len(merged)-1].t-st.t) < 1e-6 {
			merged[len(merged)-1] = st
		} else {
			merged = append(merged, st)
		}
	}
	if merged[len(merged)-1].t < m.d-1e-6 {
		merged = append(merged, keyframeStop{t: m.d, v: merged[len(merged)-1].v, timing: ""})
	}
	var body strings.Builder
	for _, st := range merged {
		body.WriteString(num(st.t / m.d * 100))
		body.WriteString("%{")
		body.WriteString(st.v)
		if st.timing != "" {
			body.WriteString(";animation-timing-function:")
			body.WriteString(st.timing)
		}
		body.WriteByte('}')
	}
	bodyStr := body.String()
	name, ok := m.names[bodyStr]
	if !ok {
		name = fmt.Sprintf("a%d", len(m.names)+1)
		m.names[bodyStr] = name
		m.rules = append(m.rules, fmt.Sprintf("@keyframes %s{%s}", name, bodyStr))
		m.rules = append(m.rules, fmt.Sprintf(".%s{%s;animation:%s %ss infinite}", name, merged[len(merged)-1].v, name, num(m.d)))
	}
	classAttr := strings.TrimSpace(cls + " " + name)
	return fmt.Sprintf(` class="%s"`, classAttr)
}

func (m *motion) pulse(at float64, on, off string, length float64, timing, cls string) string {
	return m.custom([]keyframeStop{
		{t: 0.0, v: off, timing: timingStep},
		{t: at, v: on, timing: timing},
		{t: at + length, v: off, timing: timingStep},
	}, cls)
}
