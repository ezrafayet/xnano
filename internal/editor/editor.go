package editor

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/gdamore/tcell/v2"
)

type SaveFunc func(content string) error

type Editor struct {
	lines       []string
	cursorX     int
	cursorY     int
	offsetY     int
	dirty       bool
	status      string
	pendingQuit bool
	filePath    string
	saveFn      SaveFunc
	viewportH   int
}

func New(initial, filePath string, saveFn SaveFunc) *Editor {
	lines := strings.Split(initial, "\n")
	if len(lines) == 0 {
		lines = []string{""}
	}

	return &Editor{
		lines:    lines,
		filePath: filePath,
		saveFn:   saveFn,
		status:   "Ready",
	}
}

func (e *Editor) Run() error {
	screen, err := tcell.NewScreen()
	if err != nil {
		return fmt.Errorf("create screen: %w", err)
	}
	if err := screen.Init(); err != nil {
		return fmt.Errorf("init screen: %w", err)
	}
	defer screen.Fini()

	screen.SetStyle(tcell.StyleDefault.Background(tcell.ColorReset).Foreground(tcell.ColorReset))
	screen.EnableMouse()

	for {
		e.draw(screen)
		ev := screen.PollEvent()

		switch tev := ev.(type) {
		case *tcell.EventResize:
			screen.Sync()
		case *tcell.EventKey:
			shouldExit, err := e.handleKey(tev)
			if err != nil {
				return err
			}
			if shouldExit {
				return nil
			}
		}
	}
}

func (e *Editor) handleKey(ev *tcell.EventKey) (bool, error) {
	key := ev.Key()

	if key != tcell.KeyCtrlQ {
		e.pendingQuit = false
	}

	switch key {
	case tcell.KeyCtrlO:
		return false, e.saveCurrent()
	case tcell.KeyCtrlX:
		if err := e.saveCurrent(); err != nil {
			return false, err
		}
		return true, nil
	case tcell.KeyCtrlQ:
		if e.dirty && !e.pendingQuit {
			e.pendingQuit = true
			e.status = "Unsaved changes. Press Ctrl+Q again to quit without saving."
			return false, nil
		}
		return true, nil
	case tcell.KeyUp:
		e.moveUp()
	case tcell.KeyDown:
		e.moveDown()
	case tcell.KeyLeft:
		e.moveLeft()
	case tcell.KeyRight:
		e.moveRight()
	case tcell.KeyPgUp:
		e.pageUp()
	case tcell.KeyPgDn:
		e.pageDown()
	case tcell.KeyEnter:
		e.insertNewline()
	case tcell.KeyBackspace, tcell.KeyBackspace2:
		e.backspace()
	case tcell.KeyDelete:
		e.deleteForward()
	case tcell.KeyTab:
		e.insertRune('\t')
	case tcell.KeyRune:
		r := ev.Rune()
		if r != utf8.RuneError {
			e.insertRune(r)
		}
	}

	return false, nil
}

func (e *Editor) saveCurrent() error {
	if e.saveFn == nil {
		return nil
	}

	content := strings.Join(e.lines, "\n")
	if err := e.saveFn(content); err != nil {
		e.status = fmt.Sprintf("Save failed: %v", err)
		return nil
	}
	e.dirty = false
	e.status = "Saved (encrypted)"
	return nil
}

func (e *Editor) moveUp() {
	if e.cursorY > 0 {
		e.cursorY--
	}
	e.clampCursorX()
	e.ensureVisible(e.visibleHeight())
}

func (e *Editor) moveDown() {
	if e.cursorY < len(e.lines)-1 {
		e.cursorY++
	}
	e.clampCursorX()
	e.ensureVisible(e.visibleHeight())
}

func (e *Editor) moveLeft() {
	if e.cursorX > 0 {
		e.cursorX--
		return
	}
	if e.cursorY > 0 {
		e.cursorY--
		e.cursorX = len([]rune(e.lines[e.cursorY]))
		e.ensureVisible(e.visibleHeight())
	}
}

func (e *Editor) moveRight() {
	lineLen := len([]rune(e.lines[e.cursorY]))
	if e.cursorX < lineLen {
		e.cursorX++
		return
	}
	if e.cursorY < len(e.lines)-1 {
		e.cursorY++
		e.cursorX = 0
		e.ensureVisible(e.visibleHeight())
	}
}

func (e *Editor) pageUp() {
	step := e.viewportH
	if step < 1 {
		step = 20
	}
	if e.cursorY-step < 0 {
		e.cursorY = 0
	} else {
		e.cursorY -= step
	}
	e.clampCursorX()
	e.ensureVisible(e.visibleHeight())
}

func (e *Editor) pageDown() {
	step := e.viewportH
	if step < 1 {
		step = 20
	}
	maxY := len(e.lines) - 1
	if e.cursorY+step > maxY {
		e.cursorY = maxY
	} else {
		e.cursorY += step
	}
	e.clampCursorX()
	e.ensureVisible(e.visibleHeight())
}

func (e *Editor) insertRune(r rune) {
	lineRunes := []rune(e.lines[e.cursorY])
	updated := make([]rune, 0, len(lineRunes)+1)
	updated = append(updated, lineRunes[:e.cursorX]...)
	updated = append(updated, r)
	updated = append(updated, lineRunes[e.cursorX:]...)
	e.lines[e.cursorY] = string(updated)
	e.cursorX++
	e.dirty = true
	e.status = "Modified"
}

func (e *Editor) insertNewline() {
	lineRunes := []rune(e.lines[e.cursorY])
	left := string(lineRunes[:e.cursorX])
	right := string(lineRunes[e.cursorX:])

	e.lines[e.cursorY] = left
	e.lines = append(e.lines[:e.cursorY+1], append([]string{right}, e.lines[e.cursorY+1:]...)...)
	e.cursorY++
	e.cursorX = 0
	e.dirty = true
	e.status = "Modified"
}

func (e *Editor) backspace() {
	if e.cursorX > 0 {
		lineRunes := []rune(e.lines[e.cursorY])
		lineRunes = append(lineRunes[:e.cursorX-1], lineRunes[e.cursorX:]...)
		e.lines[e.cursorY] = string(lineRunes)
		e.cursorX--
		e.dirty = true
		e.status = "Modified"
		return
	}

	if e.cursorY == 0 {
		return
	}

	prev := e.lines[e.cursorY-1]
	curr := e.lines[e.cursorY]
	prevLen := len([]rune(prev))
	e.lines[e.cursorY-1] = prev + curr
	e.lines = append(e.lines[:e.cursorY], e.lines[e.cursorY+1:]...)
	e.cursorY--
	e.cursorX = prevLen
	e.dirty = true
	e.status = "Modified"
}

func (e *Editor) deleteForward() {
	lineRunes := []rune(e.lines[e.cursorY])
	if e.cursorX < len(lineRunes) {
		lineRunes = append(lineRunes[:e.cursorX], lineRunes[e.cursorX+1:]...)
		e.lines[e.cursorY] = string(lineRunes)
		e.dirty = true
		e.status = "Modified"
		return
	}

	if e.cursorY >= len(e.lines)-1 {
		return
	}

	e.lines[e.cursorY] = e.lines[e.cursorY] + e.lines[e.cursorY+1]
	e.lines = append(e.lines[:e.cursorY+1], e.lines[e.cursorY+2:]...)
	e.dirty = true
	e.status = "Modified"
}

func (e *Editor) clampCursorX() {
	lineLen := len([]rune(e.lines[e.cursorY]))
	if e.cursorX > lineLen {
		e.cursorX = lineLen
	}
}

func (e *Editor) ensureVisible(contentHeight int) {
	if e.cursorY < e.offsetY {
		e.offsetY = e.cursorY
	}
	if e.cursorY >= e.offsetY+contentHeight {
		e.offsetY = e.cursorY - contentHeight + 1
	}
	if e.offsetY < 0 {
		e.offsetY = 0
	}
}

func (e *Editor) visibleHeight() int {
	if e.viewportH > 0 {
		return e.viewportH
	}
	return 1
}

func (e *Editor) draw(screen tcell.Screen) {
	w, h := screen.Size()
	if h <= 0 || w <= 0 {
		return
	}

	contentHeight := h - 2
	if contentHeight < 1 {
		contentHeight = 1
	}
	e.viewportH = contentHeight
	e.ensureVisible(contentHeight)

	screen.Clear()
	baseStyle := tcell.StyleDefault

	for y := 0; y < contentHeight; y++ {
		lineIdx := e.offsetY + y
		if lineIdx >= len(e.lines) {
			e.drawText(screen, 0, y, w, "~", baseStyle)
			continue
		}
		lineRunes := []rune(e.lines[lineIdx])
		if len(lineRunes) > w {
			lineRunes = lineRunes[:w]
		}
		e.drawText(screen, 0, y, w, string(lineRunes), baseStyle)
	}

	dirtyFlag := " "
	if e.dirty {
		dirtyFlag = "*"
	}
	status := fmt.Sprintf("%s %s  Ln %d, Col %d  %s", dirtyFlag, e.filePath, e.cursorY+1, e.cursorX+1, e.status)
	statusStyle := tcell.StyleDefault.Reverse(true)
	e.drawText(screen, 0, h-2, w, status, statusStyle)

	help := "^O Save  ^X Save+Exit  ^Q QuitNoSave  Arrows Move  PgUp/PgDn Scroll"
	e.drawText(screen, 0, h-1, w, help, statusStyle)

	cursorScreenY := e.cursorY - e.offsetY
	if cursorScreenY >= 0 && cursorScreenY < contentHeight {
		cursorScreenX := e.cursorX
		if cursorScreenX >= w {
			cursorScreenX = w - 1
		}
		if cursorScreenX < 0 {
			cursorScreenX = 0
		}
		screen.ShowCursor(cursorScreenX, cursorScreenY)
	} else {
		screen.HideCursor()
	}

	screen.Show()
}

func (e *Editor) drawText(screen tcell.Screen, x, y, width int, text string, style tcell.Style) {
	runes := []rune(text)
	for i := 0; i < width; i++ {
		ch := ' '
		if i < len(runes) {
			ch = runes[i]
		}
		screen.SetContent(x+i, y, ch, nil, style)
	}
}
