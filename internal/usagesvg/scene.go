// Package usagesvg generates the animated usage SVGs under docs/images/usage-*.svg.
package usagesvg

import "fmt"

// ---- 台の大きさ・字・色 ----

const (
	// type-clipboard の窓のメニューの帯の高さ (「ヘルプ」だけ。src/win/ui.rs の menu_bar)。台と窓は、この分だけ高くする
	menuH = 20

	canvasW  = 920
	canvasH  = 640 + menuH
	taskbarY = 612 + menuH

	fontSans = `"Yu Gothic UI", "Meiryo UI", Meiryo, "Hiragino Sans", "Hiragino Kaku Gothic ProN", ` +
		`"Noto Sans CJK JP", "Noto Sans JP", "Segoe UI", system-ui, sans-serif`
	fontMono = `"Cascadia Mono", Consolas, "DejaVu Sans Mono", "Noto Sans Mono", ui-monospace, monospace`

	// アプリの色は src/win/ui.rs に合わせる
	colorInk              = "#1a1a1a"
	colorMuted            = "#6b6b6b"
	colorLine             = "#c9ced6"
	colorOrange           = "#f59e0b" // 候補
	colorBlue             = "#2563eb" // 打つ先・打っている
	colorGreen            = "#15803d" // 打ち終わり
	colorAmber            = "#b45309" // 止めた
	colorRed              = "#ef4444" // 札の点
	colorPanel            = "#fafafa" // プレビューの欄の地
	colorTitlebar         = "#eef1f5"
	colorSelected         = "#0078d7" // 一覧の選んだ行 (一覧に focus があるとき)
	colorSelectedInactive = "#e1e5ea" // 一覧の選んだ行 (focus が無いとき)
	colorBar              = "#06b025" // 進み具合のバー
	colorBarPaused        = "#d9a400" // 止めたときの進み具合のバー

	totalChars = 60   // 打つ文字数 (パスワード管理アプリでコピーした値)
	typeDT     = 0.05 // 1 文字ごとの間 (秒)。実際 (30 ms) より遅くして見やすくする
	pwDots     = 24   // パスワードの欄に見える伏せ字の数 (それより後は欄の中で送られる)

	timingStep = "step-end"
	timingMove = "cubic-bezier(.4,.1,.2,1)" // マウスの動き
	cssHidden  = "opacity:0"
	cssShown   = "opacity:1"

	// type-clipboard の窓 (src/win/ui.rs の並びを縮めたもの)
	appX   = 612
	appY   = 8
	appW   = 298
	appH   = 596 + menuH
	titleH = 28
	cx     = appX + 10 // 中身の左
	cr     = appX + appW - 10
	cw     = cr - cx

	listY   = 75 + menuH
	listH   = 106
	headerH = 22
	rowH    = 20
	exeX    = 802 // 一覧の exe の列の左

	panelY = 187 + menuH
	panelH = 146

	// サムネイルを置く所: 欄から 8 px 内側で、下は札の帯を空ける (src/win/app.rs の thumbnail_area)
	thumbX = cx + 8
	thumbY = panelY + 8
	thumbW = cw - 16
	thumbH = panelH - 40

	// vm01 の中: 画面 (メニューの帯の下)
	vmScreenY = titleH + 22

	typeStart = 1.5 // 「クリップボードを打つ」を押してから 0.5 秒置く
)

type point struct {
	x float64
	y float64
}

type box struct {
	x int
	y int
	w int
	h int
}

func (b box) center() point {
	return point{
		x: float64(b.x) + float64(b.w)/2,
		y: float64(b.y) + float64(b.h)/2,
	}
}

type winSpec struct {
	id    string
	x     int
	y     int
	w     int
	h     int
	title string
	exe   string
}

type listRow struct {
	winID string
	title string
	exe   string
}

var (
	winNote = winSpec{id: "note", x: 18, y: 18, w: 280, h: 176, title: "メモ.txt - メモ帳", exe: "notepad.exe"}
	winVNC  = winSpec{id: "vnc", x: 178, y: 96, w: 414, h: 262, title: "vm02 - Console - Browser", exe: "browser.exe"}
	winVM   = winSpec{id: "vm", x: 30, y: 236, w: 430, h: 290, title: "vm01 - 仮想マシン接続", exe: "vmconnect.exe"}

	// windows preserves insertion order (note, vnc, vm).
	windows = []winSpec{winNote, winVNC, winVM}
	zOrder  = []string{"vm", "vnc", "note"} // 上から

	refreshBox  = box{x: 752, y: 45 + menuH, w: 30, h: 24}
	pickBox     = box{x: 788, y: 45 + menuH, w: 112, h: 24}
	typeBtnBox  = box{x: cx, y: 520 + menuH, w: 174, h: 28}
	trialBtnBox = box{x: 802, y: 520 + menuH, w: 98, h: 28}
	toastBox    = box{x: 18, y: 548 + menuH, w: 236, h: 36}
	keycapPos   = point{x: 478, y: 470}

	listRows = []listRow{
		{winID: "vm", title: winVM.title, exe: winVM.exe},
		{winID: "vnc", title: winVNC.title, exe: winVNC.exe},
		{winID: "note", title: winNote.title, exe: winNote.exe},
		{winID: "", title: "ダウンロード - エクスプローラー", exe: "explorer.exe"},
	}

	pwX = float64(winVM.w)/2 - 100
	pwY = vmScreenY + 118

	spotPick = pickBox.center()
	spotType = typeBtnBox.center()
	spotNote = point{x: 110, y: 92}
	spotVNC  = point{x: 520, y: 160}
	spotVM   = point{x: 300, y: 330}
	spotPW   = point{x: float64(winVM.x) + pwX + 100, y: float64(winVM.y+pwY) + 14}
)

func windowByID(id string) (winSpec, bool) {
	for _, w := range windows {
		if w.id == id {
			return w, true
		}
	}
	return winSpec{}, false
}

func buttonBox(name string) (box, bool) {
	switch name {
	case "pick":
		return pickBox, true
	case "type":
		return typeBtnBox, true
	default:
		return box{}, false
	}
}

// ---- 状態 ----

type statusState struct {
	kind string
	n    int
	hasN bool
}

type progressState struct {
	count int
	mode  string
}

type state struct {
	app       bool          // type-clipboard の窓が出ている
	cand      string        // 候補 (一覧でなぞっている・クリックで選ぶの最中に指している窓)
	target    string        // 打つ先
	flash     bool          // 決めた直後に打つ先へ出す青の枠 (0.7 秒)
	listFocus bool          // 一覧が focus を持つ (選んだ行が青)
	picking   bool          // 「クリックで選ぶ」の最中
	status    statusState   // 状態の行
	clip      int           // クリップボードの文字数
	pwFocus   bool          // vm01 のパスワードの欄が focus を持つ
	typed     int           // 打った文字数
	welcome   bool          // vm01 がサインインした
	toast     bool          // コピー通知トースト
	keycap    bool          // Enter キー表示
	noteFront bool          // メモ帳が前に来た
	busy      bool          // 打っている間 (入力の部品を使えない)
	progress  progressState // 進み具合バー
}

func defaultState() state {
	return state{
		app:      true,
		status:   statusState{kind: "choose"},
		progress: progressState{count: 0, mode: "normal"},
	}
}

func shown(s state) string {
	if s.cand != "" {
		return s.cand
	}
	return s.target
}

func role(s state) string {
	if s.cand != "" && s.cand != s.target {
		return "cand"
	}
	if s.target != "" {
		return "target"
	}
	return "empty"
}

type frameSpec struct {
	winID string
	color string
}

func frame(s state) frameSpec {
	if s.cand != "" {
		if s.cand == s.target {
			return frameSpec{winID: s.cand, color: "blue"}
		}
		return frameSpec{winID: s.cand, color: "orange"}
	}
	if s.flash && s.target != "" {
		return frameSpec{winID: s.target, color: "blue"}
	}
	return frameSpec{}
}

type statusTemplate struct {
	color string
	hint  string
	label func(n int) string
}

var statusTemplates = map[string]statusTemplate{
	"choose": {
		color: "",
		hint:  "一覧から選ぶか「クリックで選ぶ」",
		label: func(int) string { return "打つ先を選んでください" },
	},
	"picking": {
		color: "",
		hint:  "Esc でやめる",
		label: func(int) string { return "選びたい窓をクリック" },
	},
	"decided": {
		color: "",
		hint:  "欄を出し、コピーしてから「打つ」",
		label: func(int) string { return "打つ先を決めた" },
	},
	"typing": {
		color: "c-blue",
		hint:  "キーを押すか、クリックすると止まる",
		label: func(n int) string { return fmt.Sprintf("打っています %d / %d", n, totalChars) },
	},
	"done": {
		color: "c-green",
		hint:  "Enter は打つ先で自分で押す",
		label: func(int) string { return fmt.Sprintf("%d 文字を打ちました", totalChars) },
	},
	"stopped": {
		color: "c-amber",
		hint:  "クリックがあったため",
		label: func(n int) string { return fmt.Sprintf("止めました (%d / %d)", n, totalChars) },
	},
}

// ---- 場面 ----

type moveSpec struct {
	start float64
	end   float64
	to    point
}

type pressSpec struct {
	at    float64
	which string
}

type eventSpec struct {
	at    float64
	apply func(state) state
}

// Scene describes one animated usage SVG scene.
type Scene struct {
	Name     string
	Title    string
	Desc     string
	duration float64
	base     state
	cursor   point
	moves    []moveSpec
	clicks   []float64
	presses  []pressSpec
	events   []eventSpec
	hover    string // "list" or "pick"
}

func typingEvents(start float64, upto int) []eventSpec {
	evs := make([]eventSpec, 0, upto)
	for i := 1; i <= upto; i++ {
		n := i
		evs = append(evs, eventSpec{
			at: start + float64(n-1)*typeDT,
			apply: func(s state) state {
				s.typed = n
				s.status = statusState{kind: "typing", n: n, hasN: true}
				s.progress = progressState{count: n, mode: "normal"}
				return s
			},
		})
	}
	return evs
}

// Scenes returns all usage SVG scenes in output order.
func Scenes() []Scene {
	launchBase := defaultState()
	launchBase.app = false

	decided := defaultState()
	decided.target = "vm"
	decided.status = statusState{kind: "decided"}

	ready := decided
	ready.clip = totalChars
	ready.pwFocus = true

	enterBase := ready
	enterBase.typed = totalChars
	enterBase.status = statusState{kind: "done"}
	enterBase.progress = progressState{count: totalChars, mode: "normal"}

	typeSceneEvents := make([]eventSpec, 0, totalChars+2)
	typeSceneEvents = append(typeSceneEvents, eventSpec{
		at: 1.0,
		apply: func(s state) state {
			s.status = statusState{kind: "typing", n: 0, hasN: true}
			s.busy = true
			s.progress = progressState{count: 0, mode: "normal"}
			return s
		},
	})
	typeSceneEvents = append(typeSceneEvents, typingEvents(typeStart, totalChars)...)
	typeSceneEvents = append(typeSceneEvents, eventSpec{
		at: typeStart + float64(totalChars)*typeDT,
		apply: func(s state) state {
			s.status = statusState{kind: "done"}
			s.busy = false
			return s
		},
	})

	stopSceneEvents := make([]eventSpec, 0, 25)
	stopSceneEvents = append(stopSceneEvents, eventSpec{
		at: 1.0,
		apply: func(s state) state {
			s.status = statusState{kind: "typing", n: 0, hasN: true}
			s.busy = true
			s.progress = progressState{count: 0, mode: "normal"}
			return s
		},
	})
	stopSceneEvents = append(stopSceneEvents, typingEvents(typeStart, 23)...)
	stopSceneEvents = append(stopSceneEvents, eventSpec{
		at: 2.62,
		apply: func(s state) state {
			s.status = statusState{kind: "stopped", n: 23, hasN: true}
			s.busy = false
			s.progress = progressState{count: 23, mode: "paused"}
			s.noteFront = true
			return s
		},
	})

	return []Scene{
		{
			Name:  "usage-1-launch",
			Title: "type-clipboard を起こした直後",
			Desc: "type-clipboard を起こした直後の画面。メモ帳・ブラウザの VNC のコンソール (vm02)・" +
				"仮想マシン接続 (vm01) の窓の右に、type-clipboard の窓が出る。打つ先はまだ無く、プレビューの欄は空のまま。",
			duration: 4.0,
			base:     launchBase,
			cursor:   point{x: 540, y: 560},
			events: []eventSpec{
				{at: 0.5, apply: func(s state) state { s.app = true; return s }},
			},
		},
		{
			Name:  "usage-2-list",
			Title: "一覧で打つ先を選ぶ",
			Desc: "一覧の行をなぞると、その窓が「候補」として橙の枠でプレビューに映り、画面の上でもその窓に橙の枠が付く。" +
				"vm01 の行をクリックすると打つ先に決まり、プレビューの札が青の「打つ先」になる。",
			duration: 7.0,
			base:     defaultState(),
			cursor:   point{x: 602, y: 150 + menuH},
			moves: []moveSpec{
				{start: 0.6, end: 1.2, to: point{x: 690, y: 150 + menuH}},
				{start: 2.0, end: 2.3, to: point{x: 690, y: 128 + menuH}},
				{start: 3.1, end: 3.4, to: point{x: 690, y: 108 + menuH}},
			},
			clicks: []float64{4.1},
			events: []eventSpec{
				{
					at: 4.1,
					apply: func(s state) state {
						s.target = "vm"
						s.cand = ""
						s.flash = true
						s.listFocus = true
						s.status = statusState{kind: "decided"}
						return s
					},
				},
				{at: 4.8, apply: func(s state) state { s.flash = false; return s }},
			},
			hover: "list",
		},
		{
			Name:  "usage-3-pick",
			Title: "クリックで打つ先を選ぶ",
			Desc: "「クリックで選ぶ」を押すと、ボタンが「やめる (Esc)」に変わり、マウスで指した窓が候補として映る。" +
				"vm01 をクリックすると打つ先に決まる。そのクリックは vm01 には届かない。",
			duration: 8.0,
			base:     defaultState(),
			cursor:   point{x: 602, y: 57 + menuH}, // 一覧の上を通ると候補が映るので、ボタンの行を横に進む
			moves: []moveSpec{
				{start: 0.4, end: 1.1, to: spotPick},
				{start: 1.5, end: 2.4, to: spotNote},
				{start: 3.0, end: 3.8, to: spotVNC},
				{start: 4.4, end: 5.2, to: spotVM},
			},
			clicks:  []float64{1.1, 5.8},
			presses: []pressSpec{{at: 1.1, which: "pick"}},
			events: []eventSpec{
				{
					at: 1.1,
					apply: func(s state) state {
						s.picking = true
						s.status = statusState{kind: "picking"}
						return s
					},
				},
				{
					at: 5.8,
					apply: func(s state) state {
						s.picking = false
						s.cand = ""
						s.target = "vm"
						s.flash = true
						s.status = statusState{kind: "decided"}
						return s
					},
				},
				{at: 6.5, apply: func(s state) state { s.flash = false; return s }},
			},
			hover: "pick",
		},
		{
			Name:  "usage-4-copy",
			Title: "パスワードの欄を出してコピーする",
			Desc: "vm01 のパスワードの欄をクリックすると、プレビューにも欄の様子が映る。" +
				"パスワード管理アプリでコピーすると、type-clipboard には「クリップボード: 60 文字」と文字数だけが出る。",
			duration: 6.5,
			base:     decided,
			cursor:   spotVM,
			moves:    []moveSpec{{start: 0.4, end: 1.1, to: spotPW}},
			clicks:   []float64{1.1},
			events: []eventSpec{
				{at: 1.1, apply: func(s state) state { s.pwFocus = true; return s }},
				{at: 1.8, apply: func(s state) state { s.toast = true; return s }},
				{at: 2.4, apply: func(s state) state { s.clip = totalChars; return s }},
				{at: 4.8, apply: func(s state) state { s.toast = false; return s }},
			},
		},
		{
			Name:  "usage-5-type",
			Title: "クリップボードを打つ",
			Desc: "「クリップボードを打つ」を押すと、0.5 秒ほど置いてから vm01 のパスワードの欄に 1 文字ずつ打ち込まれ、" +
				"type-clipboard には「打っています n / 60」と進み具合だけが出る。打ち終わると「60 文字を打ちました」と出る。",
			duration: 7.0,
			base:     ready,
			cursor:   spotPW,
			moves:    []moveSpec{{start: 0.3, end: 1.0, to: spotType}},
			clicks:   []float64{1.0},
			presses:  []pressSpec{{at: 1.0, which: "type"}},
			events:   typeSceneEvents,
		},
		{
			Name:     "usage-6-enter",
			Title:    "打ち終わったら Enter を押す",
			Desc:     "打ち終わった後、利用者が Enter を押すと vm01 にサインインする。type-clipboard は Enter を押さない。",
			duration: 5.5,
			base:     enterBase,
			cursor:   spotType,
			moves:    []moveSpec{{start: 0.4, end: 1.2, to: point{x: 300, y: 470}}},
			events: []eventSpec{
				{at: 1.5, apply: func(s state) state { s.keycap = true; return s }},
				{
					at: 1.9,
					apply: func(s state) state {
						s.pwFocus = false
						s.welcome = true
						return s
					},
				},
				{at: 3.9, apply: func(s state) state { s.keycap = false; return s }},
			},
		},
		{
			Name:     "usage-7-stop",
			Title:    "打っている最中に止まる",
			Desc:     "打っている最中にメモ帳をクリックすると、そこで止まり、「止めました (23 / 60)」と何文字打ったところで止めたかが出る。",
			duration: 7.0,
			base:     ready,
			cursor:   spotPW,
			moves: []moveSpec{
				{start: 0.3, end: 1.0, to: spotType},
				{start: 1.65, end: 2.45, to: spotNote},
			},
			clicks:  []float64{1.0, 2.62},
			presses: []pressSpec{{at: 1.0, which: "type"}},
			events:  stopSceneEvents,
		},
	}
}
