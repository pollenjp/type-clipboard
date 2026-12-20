package usagesvg

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

const generatorComment = "<!-- go tool make-usage-svgs で作った。直すときは internal/usagesvg を直して作り直す -->"

func vis(on bool) string {
	if on {
		return cssShown
	}
	return cssHidden
}

func num(v float64) string {
	s := strconv.FormatFloat(v, 'f', 3, 64)
	s = strings.TrimRight(s, "0")
	s = strings.TrimRight(s, ".")
	return s
}

func pyFloat(v float64) string {
	s := strconv.FormatFloat(v, 'f', -1, 64)
	if !strings.Contains(s, ".") {
		s += ".0"
	}
	return s
}

func esc(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")
	return r.Replace(s)
}

func svgText(x, y float64, s, cls, anchor, attr string) string {
	if cls != "" && strings.Contains(attr, ` class="`) {
		// 動きの class (motion.attr) と字の class を 1 つの属性にまとめる
		attr = strings.Replace(attr, ` class="`, ` class="`+cls+" ", 1)
		cls = ""
	}
	var b strings.Builder
	b.WriteString(`<text x="`)
	b.WriteString(num(x))
	b.WriteString(`" y="`)
	b.WriteString(num(y))
	b.WriteByte('"')
	if cls != "" {
		b.WriteString(` class="`)
		b.WriteString(cls)
		b.WriteByte('"')
	}
	if anchor != "" {
		b.WriteString(` text-anchor="`)
		b.WriteString(anchor)
		b.WriteByte('"')
	}
	b.WriteString(attr)
	b.WriteByte('>')
	b.WriteString(esc(s))
	b.WriteString(`</text>`)
	return b.String()
}

// ---- 描く部品 ----

func captionButtons(w float64) string {
	y := float64(titleH) / 2
	a, b, c := w-66, w-42, w-18
	return `<g stroke="#555" stroke-width="1.1" fill="none">` +
		fmt.Sprintf(`<line x1="%s" y1="%s" x2="%s" y2="%s"/>`, num(a-4.5), pyFloat(y), num(a+4.5), pyFloat(y)) +
		fmt.Sprintf(`<rect x="%s" y="%s" width="9" height="9"/>`, num(b-4.5), pyFloat(y-4.5)) +
		fmt.Sprintf(`<path d="M%s,%sl9,9M%s,%sl-9,9"/></g>`, num(c-4.5), pyFloat(y-4.5), num(c+4.5), pyFloat(y-4.5))
}

func chrome(win winSpec, body []string, shadow bool) string {
	var b strings.Builder
	if shadow {
		fmt.Fprintf(&b, `<rect width="%d" height="%d" rx="8" fill="#fff" filter="url(#shadow)"/>`, win.w, win.h)
	}
	fmt.Fprintf(&b, `<g clip-path="url(#clip-%s)">`, win.id)
	fmt.Fprintf(&b, `<rect width="%d" height="%d" fill="#fff"/>`, win.w, win.h)
	fmt.Fprintf(&b, `<rect width="%d" height="%d" fill="%s"/>`, win.w, titleH, colorTitlebar)
	fmt.Fprintf(&b, `<line x1="0" y1="%s" x2="%d" y2="%s" stroke="%s"/>`, pyFloat(float64(titleH)-0.5), win.w, pyFloat(float64(titleH)-0.5), colorLine)
	b.WriteString(svgText(10, 18.5, win.title, "t12", "", ""))
	b.WriteString(captionButtons(float64(win.w)))
	for _, part := range body {
		b.WriteString(part)
	}
	b.WriteString(`</g>`)
	fmt.Fprintf(&b, `<rect x=".5" y=".5" width="%d" height="%d" rx="7.5" fill="none" stroke="%s"/>`, win.w-1, win.h-1, colorLine)
	return b.String()
}

func menuBar(win winSpec, items []string) []string {
	yLine := pyFloat(float64(titleH) + 21.5)
	out := make([]string, 0, len(items)+1)
	out = append(out, fmt.Sprintf(`<line x1="0" y1="%s" x2="%d" y2="%s" stroke="#e2e2e2"/>`, yLine, win.w, yLine))
	x := 10
	for _, item := range items {
		out = append(out, svgText(float64(x), float64(titleH+15), item, "t11 mu", "", ""))
		// かなを詰めるフォント (Yu Gothic UI) と詰めないフォントの間を取る
		x += utf8.RuneCountInString(item)*10 + 14
	}
	return out
}

func noteBody() []string {
	out := menuBar(winNote, []string{"ファイル", "編集", "表示"})
	lines := []string{"やること", "・VM の更新を当てる", "・コンソールから設定を確かめる", "・バックアップを取る"}
	for i, line := range lines {
		out = append(out, svgText(12, float64(titleH+42+i*20), line, "t12", "", ""))
	}
	return out
}

func vncBody() []string {
	w, h := winVNC.w, winVNC.h
	out := []string{
		fmt.Sprintf(`<rect x="8" y="%d" width="%d" height="20" rx="10" fill="%s"/>`, titleH+6, w-16, colorTitlebar),
		svgText(20, float64(titleH+20), "https://console.example/vm02", "t11 mu", "", ""),
		fmt.Sprintf(`<rect x="8" y="%d" width="%d" height="%d" rx="4" fill="#0b0d10"/>`, titleH+32, w-16, h-titleH-40),
	}
	lines := []string{"Ubuntu 24.04 LTS vm02 tty1", "", "vm02 login: admin", "Password:"}
	for i, line := range lines {
		if line != "" {
			out = append(out, svgText(18, float64(titleH+54+i*19), line, "t12 mono term", "", ""))
		}
	}
	out = append(out, fmt.Sprintf(`<rect class="blink" x="90" y="%d" width="7" height="13" fill="#c8d1dc"/>`, titleH+54+3*19-11))
	return out
}

func vmBody(m *motion) []string {
	w, h := winVM.w, winVM.h
	top := vmScreenY
	centerX := float64(w) / 2
	bx, by := pwX, pwY
	out := menuBar(winVM, []string{"ファイル", "操作", "メディア", "表示", "ヘルプ"})
	out = append(out, fmt.Sprintf(`<rect y="%d" width="%d" height="%d" fill="url(#vm-screen)"/>`, top, w, h-top))
	out = append(out, fmt.Sprintf(`<g%s>`, m.attr(func(s state) string { return vis(!s.welcome) }, easeSpec{dur: 0.5, timing: "ease"}, "")))
	out = append(out, fmt.Sprintf(`<circle cx="%s" cy="%d" r="26" fill="#fff" fill-opacity=".85"/>`, pyFloat(centerX), top+60))
	out = append(out, svgText(centerX, float64(top+106), "user", "t14 b wh", "middle", ""))
	out = append(out, fmt.Sprintf(`<rect x="%s" y="%d" width="200" height="28" rx="4" fill="#fff" fill-opacity=".95"/>`, pyFloat(bx), by))
	focus := m.attr(func(s state) string { return vis(s.pwFocus) }, easeSpec{}, "")
	out = append(out, fmt.Sprintf(`<rect x="%s" y="%d" width="198" height="26" rx="3.5" fill="none" stroke="%s" stroke-width="2"%s/>`, pyFloat(bx+1), by+1, colorBlue, focus))
	out = append(out, svgText(bx+9, float64(by)+18.5, "パスワード", "t13 ph", "", m.attr(func(s state) string { return vis(!s.pwFocus && s.typed == 0) }, easeSpec{}, "")))
	for i := range pwDots {
		idx := i
		dot := m.attr(func(s state) string { return vis(s.typed > idx) }, easeSpec{}, "")
		out = append(out, fmt.Sprintf(`<circle cx="%s" cy="%d" r="2.6" fill="#111"%s/>`, num(bx+12+float64(idx)*7.5), by+14, dot))
	}
	caret := m.attr(func(s state) string {
		return fmt.Sprintf("transform:translateX(%spx)", num(float64(min(s.typed, pwDots))*7.5))
	}, easeSpec{}, "")
	out = append(out, fmt.Sprintf(`<g%s><g%s><rect class="blink" x="%s" y="%d" width="1.4" height="16" fill="#111"/></g></g>`,
		m.attr(func(s state) string { return vis(s.pwFocus) }, easeSpec{}, ""), caret, pyFloat(bx+9), by+6))
	out = append(out, `</g>`)
	out = append(out, svgText(centerX, float64(top+128), "ようこそ", "t22 b wh", "middle",
		m.attr(func(s state) string { return vis(s.welcome) }, easeSpec{dur: 0.5, timing: "ease"}, "")))
	return out
}

func renderWindow(m *motion, win winSpec, shadow bool) string {
	var body []string
	switch win.id {
	case "note":
		body = noteBody()
	case "vnc":
		body = vncBody()
	case "vm":
		body = vmBody(m)
	}
	return chrome(win, body, shadow)
}

func desk(m *motion) []string {
	out := []string{fmt.Sprintf(`<rect width="%d" height="%d" fill="url(#desk)"/>`, canvasW, canvasH)}
	for i := len(zOrder) - 1; i >= 0; i-- {
		win, ok := windowByID(zOrder[i])
		if !ok {
			continue
		}
		out = append(out, fmt.Sprintf(`<g transform="translate(%d,%d)">%s</g>`, win.x, win.y, renderWindow(m, win, true)))
	}
	frontFn := func(s state) string { return vis(s.noteFront) }
	if !m.never(frontFn) {
		out = append(out, fmt.Sprintf(`<g transform="translate(%d,%d)"><g%s>%s</g></g>`, winNote.x, winNote.y, m.attr(frontFn, easeSpec{}, ""), renderWindow(m, winNote, true)))
	}
	// 候補 (橙) と打つ先 (青) の枠。窓の内側の縁に描く (src/win/frame.rs)
	frameColors := []struct {
		name  string
		color string
	}{
		{name: "orange", color: colorOrange},
		{name: "blue", color: colorBlue},
	}
	for _, win := range windows {
		for _, fc := range frameColors {
			want := frameSpec{winID: win.id, color: fc.name}
			fn := func(s state) string { return vis(frame(s) == want) }
			if m.never(fn) {
				continue
			}
			out = append(out, fmt.Sprintf(`<rect x="%d" y="%d" width="%d" height="%d" rx="6.5" fill="none" stroke="%s" stroke-width="4"%s/>`,
				win.x+2, win.y+2, win.w-4, win.h-4, fc.color, m.attr(fn, easeSpec{}, "")))
		}
	}
	// タスクバー
	out = append(out, fmt.Sprintf(`<rect y="%d" width="%d" height="%d" fill="#141820" fill-opacity=".82"/>`, taskbarY, canvasW, canvasH-taskbarY))
	for i := range 5 {
		out = append(out, fmt.Sprintf(`<rect x="%s" y="%d" width="16" height="16" rx="4" fill="#fff" fill-opacity=".55"/>`,
			pyFloat(float64(canvasW)/2-58+float64(i*24)), taskbarY+6))
	}
	out = append(out, svgText(canvasW-14, float64(taskbarY)+18.5, "12:00", "t11 wh", "end", ""))
	return out
}

func button(b box, label string) string {
	out := fmt.Sprintf(`<rect x="%s" y="%s" width="%d" height="%d" rx="4" fill="#fdfdfd" stroke="#b4b9c1"/>`,
		pyFloat(float64(b.x)+0.5), pyFloat(float64(b.y)+0.5), b.w-1, b.h-1)
	if label != "" {
		out += svgText(float64(b.x)+float64(b.w)/2, float64(b.y)+float64(b.h)/2+4.5, label, "t13", "middle", "")
	}
	return out
}

func refreshIcon(b box) string {
	centerX := float64(b.x) + float64(b.w)/2
	centerY := float64(b.y) + float64(b.h)/2
	r := 5.5
	return fmt.Sprintf(`<rect x="%s" y="%s" width="%d" height="%d" rx="4" fill="#fdfdfd" stroke="#b4b9c1"/>`,
		pyFloat(float64(b.x)+0.5), pyFloat(float64(b.y)+0.5), b.w-1, b.h-1) +
		fmt.Sprintf(`<path d="M%s,%sA%s,%s 0 1 1 %s,%s" fill="none" stroke="%s" stroke-width="1.4"/>`,
			num(centerX+r), num(centerY), pyFloat(r), pyFloat(r), num(centerX+r*0.5), num(centerY-r*0.87), colorInk) +
		fmt.Sprintf(`<path d="M%s,%sl3.4,1.6l-1.6,3.4" fill="none" stroke="%s" stroke-width="1.4"/>`,
			num(centerX+r*0.5-2.6), num(centerY-r*0.87-2.6), colorInk)
}

func pressOverlay(m *motion, sc Scene, name string) string {
	b, ok := buttonBox(name)
	if !ok {
		return ""
	}
	var out strings.Builder
	for _, pr := range sc.presses {
		if pr.which == name {
			fmt.Fprintf(&out, `<rect x="%d" y="%d" width="%d" height="%d" rx="4" fill="#000"%s/>`,
				b.x, b.y, b.w, b.h, m.pulse(pr.at, "opacity:.16", cssHidden, 0.18, timingStep, ""))
		}
	}
	return out.String()
}

func thumbnail(m *motion, win winSpec) string {
	s := min(float64(thumbW)/float64(win.w), float64(thumbH)/float64(win.h), 1.0)
	tx := float64(thumbX) + (float64(thumbW)-float64(win.w)*s)/2
	ty := float64(thumbY) + (float64(thumbH)-float64(win.h)*s)/2
	fn := func(st state) string { return vis(shown(st) == win.id) }
	if m.never(fn) {
		return ""
	}
	return fmt.Sprintf(`<g transform="translate(%s,%s) scale(%s)"><g%s>%s</g></g>`,
		num(tx), num(ty), num(s), m.attr(fn, easeSpec{}, ""), renderWindow(m, win, false))
}

func appWindow(m *motion, sc Scene) string {
	busy := m.attr(func(s state) string {
		if s.busy {
			return "opacity:.45"
		}
		return cssShown
	}, easeSpec{}, "")

	var out strings.Builder
	fmt.Fprintf(&out, `<rect x="%d" y="%d" width="%d" height="%d" rx="8" fill="#fff" filter="url(#shadow)"/>`, appX, appY, appW, appH)
	out.WriteString(`<g clip-path="url(#clip-app)">`)
	fmt.Fprintf(&out, `<rect x="%d" y="%d" width="%d" height="%d" fill="%s"/>`, appX, appY, appW, titleH, colorTitlebar)
	titleLine := pyFloat(float64(appY+titleH) - 0.5)
	fmt.Fprintf(&out, `<line x1="%d" y1="%s" x2="%d" y2="%s" stroke="%s"/>`, appX, titleLine, appX+appW, titleLine, colorLine)
	out.WriteString(svgText(cx, float64(appY)+18.5, "type-clipboard", "t12", "", ""))
	fmt.Fprintf(&out, `<g transform="translate(%d,%d)">%s</g>`, appX, appY, captionButtons(appW))
	// メニューの帯 (「ヘルプ」→「バージョン情報」。打っている間も使えるので薄くしない)
	out.WriteString(svgText(cx, float64(appY+titleH+14), "ヘルプ(H)", "t12", "", ""))
	menuLine := pyFloat(float64(appY+titleH+menuH) - 0.5)
	fmt.Fprintf(&out, `<line x1="%d" y1="%s" x2="%d" y2="%s" stroke="#e2e2e2"/>`, appX, menuLine, appX+appW, menuLine)
	out.WriteString(`</g>`)
	fmt.Fprintf(&out, `<rect x="%s" y="%s" width="%d" height="%d" rx="7.5" fill="none" stroke="%s"/>`,
		pyFloat(float64(appX)+0.5), pyFloat(float64(appY)+0.5), appW-1, appH-1, colorLine)

	// 打つ先・↻・クリックで選ぶ
	out.WriteString(svgText(cx, float64(pickBox.y+17), "打つ先", "t13 b", "", ""))
	pickX := float64(pickBox.x) + float64(pickBox.w)/2
	pickY := float64(pickBox.y) + 16.5
	fmt.Fprintf(&out, `<g%s>%s`, busy, refreshIcon(refreshBox))
	out.WriteString(button(pickBox, ""))
	out.WriteString(svgText(pickX, pickY, "クリックで選ぶ", "t13", "middle", m.attr(func(s state) string { return vis(!s.picking) }, easeSpec{}, "")))
	pickingFn := func(s state) string { return vis(s.picking) }
	if !m.never(pickingFn) {
		out.WriteString(svgText(pickX, pickY, "やめる (Esc)", "t13", "middle", m.attr(pickingFn, easeSpec{}, "")))
	}
	out.WriteString(pressOverlay(m, sc, "pick"))
	out.WriteString(`</g>`)

	// 窓の一覧
	head := listY + headerH
	fmt.Fprintf(&out, `<g%s>`, busy)
	fmt.Fprintf(&out, `<rect x="%s" y="%s" width="%d" height="%d" fill="#fff" stroke="#a6abb3"/>`,
		pyFloat(float64(cx)+0.5), pyFloat(float64(listY)+0.5), cw-1, listH-1)
	headLine := pyFloat(float64(head) - 0.5)
	fmt.Fprintf(&out, `<line x1="%d" y1="%s" x2="%d" y2="%s" stroke="#e5e5e5"/>`, cx+1, headLine, cr-1, headLine)
	exeLine := pyFloat(float64(exeX) - 0.5)
	fmt.Fprintf(&out, `<line x1="%s" y1="%d" x2="%s" y2="%d" stroke="#e5e5e5"/>`, exeLine, listY+4, exeLine, head-4)
	out.WriteString(svgText(cx+6, listY+15, "窓の題", "t12", "", ""))
	out.WriteString(svgText(exeX+6, listY+15, "exe", "t12", "", ""))
	for i, row := range listRows {
		y := head + i*rowH
		base := float64(y) + 14.5
		wid := row.winID
		inactiveFn := func(s state) string { return vis(wid != "" && s.target == wid && !s.listFocus) }
		activeFn := func(s state) string { return vis(wid != "" && s.target == wid && s.listFocus) }
		if !m.never(inactiveFn) {
			fmt.Fprintf(&out, `<rect x="%d" y="%d" width="%d" height="%d" fill="%s"%s/>`,
				cx+1, y, cw-2, rowH, colorSelectedInactive, m.attr(inactiveFn, easeSpec{}, ""))
		}
		fmt.Fprintf(&out, `<g clip-path="url(#clip-title)">%s</g>`, svgText(cx+6, base, row.title, "t12", "", ""))
		fmt.Fprintf(&out, `<g clip-path="url(#clip-exe)">%s</g>`, svgText(exeX+6, base, row.exe, "t12", "", ""))
		if !m.never(activeFn) {
			fmt.Fprintf(&out, `<g%s><rect x="%d" y="%d" width="%d" height="%d" fill="%s"/><g clip-path="url(#clip-title)">%s</g><g clip-path="url(#clip-exe)">%s</g></g>`,
				m.attr(activeFn, easeSpec{}, ""), cx+1, y, cw-2, rowH, colorSelected,
				svgText(cx+6, base, row.title, "t12 wh", "", ""),
				svgText(exeX+6, base, row.exe, "t12 wh", "", ""))
		}
	}
	out.WriteString(`</g>`)

	// プレビューの欄
	fmt.Fprintf(&out, `<rect x="%d" y="%d" width="%d" height="%d" fill="%s"/>`, cx, panelY, cw, panelH, colorPanel)
	panelBorders := []struct {
		name   string
		stroke string
		width  int
		dash   string
	}{
		{name: "empty", stroke: colorLine, width: 1, dash: ` stroke-dasharray="4 3"`},
		{name: "cand", stroke: colorOrange, width: 3, dash: ""},
		{name: "target", stroke: colorBlue, width: 3, dash: ""},
	}
	for _, pb := range panelBorders {
		borderName := pb.name
		fn := func(s state) string { return vis(role(s) == borderName) }
		if m.never(fn) {
			continue
		}
		half := float64(pb.width) / 2
		fmt.Fprintf(&out, `<rect x="%s" y="%s" width="%d" height="%d" fill="none" stroke="%s" stroke-width="%d"%s%s/>`,
			pyFloat(float64(cx)+half), pyFloat(float64(panelY)+half), cw-pb.width, panelH-pb.width, pb.stroke, pb.width, pb.dash, m.attr(fn, easeSpec{}, ""))
	}
	emptyFn := func(s state) string { return vis(role(s) == "empty") }
	if !m.never(emptyFn) {
		out.WriteString(svgText(float64(cx)+float64(cw)/2, float64(panelY)+float64(panelH)/2+4, "打つ先を選ぶと、ここに映る", "t12 mu", "middle", m.attr(emptyFn, easeSpec{}, "")))
	}
	for _, win := range windows {
		out.WriteString(thumbnail(m, win))
	}
	badgeTop := panelY + panelH - 6 - 20
	candFn := func(s state) string { return vis(role(s) == "cand") }
	if !m.never(candFn) {
		fmt.Fprintf(&out, `<g%s><rect x="%d" y="%d" width="40" height="20" rx="10" fill="%s"/>%s</g>`,
			m.attr(candFn, easeSpec{}, ""), cx+6, badgeTop, colorOrange, svgText(cx+26, float64(badgeTop)+14.5, "候補", "t12 b", "middle", ""))
	}
	targetFn := func(s state) string { return vis(role(s) == "target") }
	if !m.never(targetFn) {
		fmt.Fprintf(&out, `<g%s><rect x="%d" y="%d" width="66" height="20" rx="10" fill="%s"/>%s<circle cx="%d" cy="%d" r="3.5" fill="%s"/></g>`,
			m.attr(targetFn, easeSpec{}, ""), cx+6, badgeTop, colorBlue, svgText(cx+14, float64(badgeTop)+14.5, "打つ先", "t12 b wh", "", ""), cx+59, badgeTop+10, colorRed)
	}
	// プレビューの下の題と exe
	for _, win := range windows {
		wid := win.id
		fn := func(s state) string { return vis(shown(s) == wid) }
		if !m.never(fn) {
			out.WriteString(svgText(cx, float64(panelY+panelH+15), fmt.Sprintf("%s (%s)", win.title, win.exe), "t12 mu", "", m.attr(fn, easeSpec{}, "")))
		}
	}

	// 打ち方・配列・間隔・常に手前
	y := panelY + panelH + 37
	out.WriteString(svgText(cx, float64(y), "打ち方", "t13 b", "", ""))
	fmt.Fprintf(&out, `<g%s>`, busy)
	for i, label := range []string{"キーの位置 (VNC・RDP 向け)", "文字 (Unicode)"} {
		cy := y + 14 + i*18
		fmt.Fprintf(&out, `<circle cx="%d" cy="%d" r="6" fill="#fff" stroke="#555"/>`, cx+8, cy)
		if i == 0 {
			fmt.Fprintf(&out, `<circle cx="%d" cy="%d" r="3" fill="#333"/>`, cx+8, cy)
		}
		out.WriteString(svgText(cx+20, float64(cy)+4.5, label, "t13", "", ""))
	}
	y += 46
	out.WriteString(svgText(cx, float64(y+16), "打つ先の配列", "t13", "", ""))
	fmt.Fprintf(&out, `<rect x="760.5" y="%s" width="139" height="23" rx="3" fill="#fff" stroke="#a6abb3"/>`, pyFloat(float64(y)+0.5))
	out.WriteString(svgText(768, float64(y+16), "英語 (US)", "t13", "", ""))
	fmt.Fprintf(&out, `<path d="M884,%dl4,4l4,-4" fill="none" stroke="#444" stroke-width="1.3"/>`, y+10)
	out.WriteString(`</g>`)
	y += 29
	out.WriteString(svgText(cx, float64(y+16), "1 文字ごとの間隔 (ms)", "t13", "", ""))
	fmt.Fprintf(&out, `<g%s>`, busy)
	fmt.Fprintf(&out, `<rect x="760.5" y="%s" width="69" height="23" fill="#fff" stroke="#a6abb3"/>`, pyFloat(float64(y)+0.5))
	out.WriteString(svgText(768, float64(y+16), "30", "t13", "", ""))
	fmt.Fprintf(&out, `<rect x="813.5" y="%s" width="15" height="21" fill="#f0f0f0" stroke="#d0d0d0"/>`, pyFloat(float64(y)+1.5))
	fmt.Fprintf(&out, `<path d="M817.5,%dl3.5,-3.5l3.5,3.5M817.5,%dl3.5,3.5l3.5,-3.5" fill="none" stroke="#444" stroke-width="1.1"/>`, y+9, y+15)
	out.WriteString(`</g>`)
	y += 29
	fmt.Fprintf(&out, `<rect x="%s" y="%s" width="13" height="13" rx="2" fill="#fff" stroke="#555"/>`,
		pyFloat(float64(cx)+0.5), pyFloat(float64(y)+2.5))
	fmt.Fprintf(&out, `<path d="M%s,%dl3,3l5,-6" fill="none" stroke="%s" stroke-width="1.8"/>`, pyFloat(float64(cx)+3.5), y+9, colorInk)
	out.WriteString(svgText(cx+20, float64(y+13), "常に手前", "t13", "", ""))

	// クリップボード (文字数が変わったら、行を一瞬黄色にする)
	y += 22
	for i := 1; i < len(m.snaps); i++ {
		before := m.snaps[i-1].s
		cur := m.snaps[i]
		if cur.s.clip != before.clip {
			fmt.Fprintf(&out, `<rect x="%d" y="%d" width="160" height="18" rx="3" fill="#fde68a"%s/>`,
				cx-4, y, m.pulse(cur.t, cssShown, cssHidden, 1.4, "ease-in", ""))
		}
	}
	out.WriteString(svgText(cx, float64(y+13), "クリップボード: 空", "t13", "", m.attr(func(s state) string { return vis(s.clip == 0) }, easeSpec{}, "")))
	hasClipFn := func(s state) string { return vis(s.clip != 0) }
	if !m.never(hasClipFn) {
		out.WriteString(svgText(cx, float64(y+13), fmt.Sprintf("クリップボード: %d 文字", totalChars), "t13", "", m.attr(hasClipFn, easeSpec{}, "")))
	}

	// クリップボードを打つ・試し打ち
	fmt.Fprintf(&out, `<g%s>`, busy)
	out.WriteString(button(typeBtnBox, "クリップボードを打つ"))
	out.WriteString(button(trialBtnBox, "試し打ち"))
	out.WriteString(pressOverlay(m, sc, "type"))
	out.WriteString(`</g>`)

	// 状態の行と進み具合
	y = typeBtnBox.y + typeBtnBox.h + 20
	var statuses []statusState
	var kinds []string
	for _, sn := range m.snaps {
		if !slices.Contains(statuses, sn.s.status) {
			statuses = append(statuses, sn.s.status)
		}
		if !slices.Contains(kinds, sn.s.status.kind) {
			kinds = append(kinds, sn.s.status.kind)
		}
	}
	for _, st := range statuses {
		tmpl := statusTemplates[st.kind]
		n := 0
		if st.hasN {
			n = st.n
		}
		label := tmpl.label(n)
		cls := strings.TrimSpace("t13 b " + tmpl.color)
		targetSt := st
		out.WriteString(svgText(cx, float64(y), label, cls, "", m.attr(func(s state) string { return vis(s.status == targetSt) }, easeSpec{}, "")))
	}
	for _, kind := range kinds {
		k := kind
		out.WriteString(svgText(cx, float64(y+16), statusTemplates[k].hint, "t12 mu", "", m.attr(func(s state) string { return vis(s.status.kind == k) }, easeSpec{}, "")))
	}
	barY := y + 23
	fmt.Fprintf(&out, `<rect x="%s" y="%s" width="%d" height="7" rx="2" fill="#e6e6e6" stroke="#bcbcbc"/>`,
		pyFloat(float64(cx)+0.5), pyFloat(float64(barY)+0.5), cw-1)
	fillAttr := m.attr(func(s state) string {
		barColor := colorBar
		if s.progress.mode == "paused" {
			barColor = colorBarPaused
		}
		return fmt.Sprintf("transform:scaleX(%s);fill:%s", num(float64(s.progress.count)/totalChars), barColor)
	}, easeSpec{}, "tl")
	fmt.Fprintf(&out, `<rect x="%d" y="%d" width="%d" height="6" rx="1.5" fill="%s"%s/>`, cx+1, barY+1, cw-2, colorBar, fillAttr)

	whole := m.attr(func(s state) string {
		if s.app {
			return "opacity:1;transform:translateY(0)"
		}
		return "opacity:0;transform:translateY(14px)"
	}, easeSpec{dur: 0.35, timing: "ease-out"}, "")
	return fmt.Sprintf(`<g%s>%s</g>`, whole, out.String())
}

func overlays(m *motion, sc Scene) []string {
	var out []string
	toastAttr := m.attr(func(s state) string {
		if s.toast {
			return "opacity:1;transform:translateY(0)"
		}
		return "opacity:0;transform:translateY(8px)"
	}, easeSpec{dur: 0.3, timing: "ease-out"}, "")
	if !m.never(func(s state) string { return vis(s.toast) }) {
		out = append(out, fmt.Sprintf(
			`<g transform="translate(%d,%d)"><g%s><rect width="%d" height="%d" rx="8" fill="#fff" stroke="%s" filter="url(#shadow)"/>%s</g></g>`,
			toastBox.x, toastBox.y, toastAttr, toastBox.w, toastBox.h, colorLine,
			svgText(14, 22.5, "パスワード管理アプリ: コピーしました", "t12", "", ""),
		))
	}
	if !m.never(func(s state) string { return vis(s.keycap) }) {
		keycapAttr := m.attr(func(s state) string {
			if s.keycap {
				return "opacity:1;transform:scale(1)"
			}
			return "opacity:0;transform:scale(.85)"
		}, easeSpec{dur: 0.2, timing: "ease-out"}, "tb")
		out = append(out, fmt.Sprintf(
			`<g transform="translate(%d,%d)"><g%s><rect width="72" height="36" rx="6" fill="#9aa0a6"/><rect x="1" y="1" width="70" height="30" rx="5" fill="#fff"/>%s</g></g>`,
			int(keycapPos.x), int(keycapPos.y), keycapAttr,
			svgText(36, 21, "Enter", "t14 b", "middle", ""),
		))
	}
	// クリックした所の波紋
	for _, t := range sc.clicks {
		c := cursorAt(sc, t)
		ripple := m.custom([]keyframeStop{
			{t: 0.0, v: "opacity:0;transform:scale(.45)", timing: timingStep},
			{t: t, v: "opacity:.95;transform:scale(.45)", timing: "ease-out"},
			{t: t + 0.45, v: "opacity:0;transform:scale(2.6)", timing: timingStep},
		}, "tb")
		out = append(out, fmt.Sprintf(`<circle cx="%s" cy="%s" r="9" fill="none" stroke="%s" stroke-width="2.5"%s/>`,
			num(c.x), num(c.y), colorBlue, ripple))
	}
	// マウスの矢印
	pos := sc.cursor
	stops := make([]keyframeStop, 0, 1+len(sc.moves)*2)
	stops = append(stops, keyframeStop{
		t:      0.0,
		v:      fmt.Sprintf("transform:translate(%spx,%spx)", num(pos.x), num(pos.y)),
		timing: timingStep,
	})
	for _, mv := range sc.moves {
		stops = append(stops, keyframeStop{
			t:      mv.start,
			v:      fmt.Sprintf("transform:translate(%spx,%spx)", num(pos.x), num(pos.y)),
			timing: timingMove,
		})
		stops = append(stops, keyframeStop{
			t:      mv.end,
			v:      fmt.Sprintf("transform:translate(%spx,%spx)", num(mv.to.x), num(mv.to.y)),
			timing: timingStep,
		})
		pos = mv.to
	}
	const arrow = `<path d="M0,0V18L5,13L8.5,21L11.5,19.8L8,12H15Z" fill="#fff" stroke="#000" stroke-width="1.4" stroke-linejoin="round"/>`
	if len(sc.moves) > 0 {
		out = append(out, fmt.Sprintf(`<g%s>%s</g>`, m.custom(stops, ""), arrow))
	} else {
		out = append(out, fmt.Sprintf(`<g transform="translate(%s,%s)">%s</g>`, num(pos.x), num(pos.y), arrow))
	}
	return out
}

// Build renders a single scene into an SVG document string.
func Build(sc Scene) string {
	m := newMotion(sc)
	body := desk(m)
	body = append(body, appWindow(m, sc))
	body = append(body, overlays(m, sc)...)

	var clips strings.Builder
	for _, w := range windows {
		fmt.Fprintf(&clips, `<clipPath id="clip-%s"><rect width="%d" height="%d" rx="8"/></clipPath>`, w.id, w.w, w.h)
	}

	cssLines := make([]string, 0, 8+len(m.rules))
	cssLines = append(cssLines,
		fmt.Sprintf("text{font-family:%s;fill:%s}", fontSans, colorInk),
		fmt.Sprintf(".mono{font-family:%s}", fontMono),
		".t11{font-size:11px}.t12{font-size:12px}.t13{font-size:13px}.t14{font-size:14px}.t22{font-size:22px}",
		fmt.Sprintf(".b{font-weight:700}.mu{fill:%s}.wh{fill:#fff}.ph{fill:#888}.term{fill:#c8d1dc}", colorMuted),
		fmt.Sprintf(".c-blue{fill:%s}.c-green{fill:%s}.c-amber{fill:%s}", colorBlue, colorGreen, colorAmber),
		".tb{transform-box:fill-box;transform-origin:50% 50%}.tl{transform-box:fill-box;transform-origin:0 50%}",
		".blink{animation:blink 1s step-end infinite}@keyframes blink{50%{opacity:0}}",
	)
	cssLines = append(cssLines, m.rules...)
	cssLines = append(cssLines, "@media (prefers-reduced-motion:reduce){*{animation:none!important}}")

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" aria-labelledby="title desc">`, canvasW, canvasH, canvasW, canvasH)
	b.WriteByte('\n')
	b.WriteString(generatorComment)
	b.WriteByte('\n')
	fmt.Fprintf(&b, `<title id="title">%s</title>`, esc(sc.Title))
	b.WriteByte('\n')
	fmt.Fprintf(&b, `<desc id="desc">%s</desc>`, esc(sc.Desc))
	b.WriteByte('\n')
	b.WriteString("<style>\n")
	b.WriteString(strings.Join(cssLines, "\n"))
	b.WriteString("\n</style>\n")
	b.WriteString("<defs>")
	b.WriteString(`<linearGradient id="desk" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#55779f"/><stop offset="1" stop-color="#9db6d2"/></linearGradient>`)
	b.WriteString(`<linearGradient id="vm-screen" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#3b5b7a"/><stop offset="1" stop-color="#7b9cbc"/></linearGradient>`)
	b.WriteString(`<filter id="shadow" x="-20%" y="-20%" width="140%" height="150%"><feDropShadow dx="0" dy="5" stdDeviation="7" flood-color="#000" flood-opacity=".28"/></filter>`)
	fmt.Fprintf(&b, `<clipPath id="canvas"><rect width="%d" height="%d" rx="10"/></clipPath>`, canvasW, canvasH)
	fmt.Fprintf(&b, `<clipPath id="clip-app"><rect x="%d" y="%d" width="%d" height="%d" rx="8"/></clipPath>`, appX, appY, appW, appH)
	fmt.Fprintf(&b, `<clipPath id="clip-title"><rect x="%d" y="%d" width="%d" height="%d"/></clipPath>`, cx, listY, exeX-cx-4, listH)
	fmt.Fprintf(&b, `<clipPath id="clip-exe"><rect x="%d" y="%d" width="%d" height="%d"/></clipPath>`, exeX, listY, cr-exeX-2, listH)
	b.WriteString(clips.String())
	b.WriteString("</defs>\n")
	b.WriteString(`<g clip-path="url(#canvas)">` + "\n")
	b.WriteString(strings.Join(body, "\n"))
	b.WriteString("\n</g>\n</svg>\n")
	return b.String()
}

// GeneratedFile holds one generated SVG filename and its UTF-8 content.
type GeneratedFile struct {
	Filename string
	Content  []byte
}

// BuildAll builds all usage SVG files in deterministic order.
func BuildAll() []GeneratedFile {
	scenes := Scenes()
	files := make([]GeneratedFile, 0, len(scenes))
	for _, sc := range scenes {
		files = append(files, GeneratedFile{
			Filename: sc.Name + ".svg",
			Content:  []byte(Build(sc)),
		})
	}
	return files
}

// FileResult describes the outcome for one generated or checked SVG file.
type FileResult struct {
	Path string
	Size int
}

// ErrOutOfDate is returned by Generate when check mode detects missing or differing files.
var ErrOutOfDate = errors.New("generated SVG files are out of date")

// Generate writes all usage SVGs into outDir, or verifies them byte-for-byte when check is true.
func Generate(outDir string, check bool) ([]FileResult, error) {
	files := BuildAll()
	results := make([]FileResult, 0, len(files))

	if !check {
		if err := os.MkdirAll(outDir, 0o750); err != nil {
			return nil, fmt.Errorf("create output directory %s: %w", outDir, err)
		}
	}

	var mismatches []string
	for _, f := range files {
		p := filepath.Join(outDir, f.Filename)
		if check {
			existing, err := os.ReadFile(p) //nolint:gosec // outDir is explicitly configured by the CLI/caller
			if err != nil {
				mismatches = append(mismatches, fmt.Sprintf("%s: %v", filepath.ToSlash(p), err))
				continue
			}
			if !bytes.Equal(existing, f.Content) {
				mismatches = append(mismatches, fmt.Sprintf("%s: content differs (got %d bytes, want %d bytes)", filepath.ToSlash(p), len(existing), len(f.Content)))
				continue
			}
			results = append(results, FileResult{Path: p, Size: len(f.Content)})
			continue
		}

		if err := os.WriteFile(p, f.Content, 0o644); err != nil { //nolint:gosec // public documentation SVG asset
			return nil, fmt.Errorf("write %s: %w", p, err)
		}
		results = append(results, FileResult{Path: p, Size: len(f.Content)})
	}

	if len(mismatches) > 0 {
		return results, fmt.Errorf("%w:\n  %s", ErrOutOfDate, strings.Join(mismatches, "\n  "))
	}
	return results, nil
}
