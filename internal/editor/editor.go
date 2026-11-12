package editor

import (
	"fmt"
	"os"
	"strings"
	"unicode"

	"github.com/avieira-dev/dosh/internal/input"
	"github.com/avieira-dev/dosh/internal/terminal"
	"github.com/rivo/uniseg"
)

type Editor struct {
	Lines                 []Line
	Row                   int
	Column                int
	DesiredColumn         int
	ScrollRow             int
	WrapWidth             int
	StatusMessage         string
	Dirty                 bool
	SearchQuery           string
	ReplaceQuery          string
	History               *History
	selectionAnchorRow    int
	selectionAnchorColumn int
	selectionActive       bool
	selecting             bool
	lastAction            string
	vertDesired           int
	vertAnchorRow         int
	vertAnchorColumn      int
	vertActive            bool
}

func NewEditor(lines []Line) Editor {
	return Editor{
		Lines:   lines,
		History: NewHistory(),
	}
}

var wordDelimiters = []rune{
	'!', '"', '#', '$', '%', '&', '\'', '(', ')', '*', '+', ',', '-', '.', '/',
	':', ';', '<', '=', '>', '?', '@',
	'[', '\\', ']', '^', '_', '`',
	'{', '|', '}', '~',
}

func isWordDelimiter(value rune) bool {
	for _, delimiter := range wordDelimiters {
		if delimiter == value {
			return true
		}
	}

	return false
}

func isSpace(value rune) bool {
	return unicode.IsSpace(value)
}

func moveToWordStart(line []rune, column int) int {
	for column > 0 && isSpace(line[column-1]) {
		column--
	}

	if column > 0 && isWordDelimiter(line[column-1]) {
		return column - 1
	}

	for column > 0 && !isSpace(line[column-1]) && !isWordDelimiter(line[column-1]) {
		column--
	}

	return column
}

func moveToWordEnd(line []rune, column int) int {
	for column < len(line) && isSpace(line[column]) {
		column++
	}

	if column < len(line) && isWordDelimiter(line[column]) {
		return column + 1
	}

	for column < len(line) && !isSpace(line[column]) && !isWordDelimiter(line[column]) {
		column++
	}

	return column
}

func findAllMatchStarts(line []rune, query []rune) []int {
	var starts []int

	if len(query) == 0 || len(query) > len(line) {
		return starts
	}

	for i := 0; i <= len(line)-len(query); i++ {
		match := true

		for j := range query {
			if line[i+j] != query[j] {
				match = false
				break
			}
		}

		if match {
			starts = append(starts, i)
		}
	}

	return starts
}

func truncateRunes(runes []rune, maxWidth int) []rune {
	if maxWidth <= 0 {
		return nil
	}

	currentWidth := 0
	for i, r := range runes {
		w := uniseg.StringWidth(string(r))
		if currentWidth+w > maxWidth {
			return runes[:i]
		}
		currentWidth += w
	}

	return runes
}

func (ed *Editor) FindNextMatch() (int, int) {
	query := []rune(ed.SearchQuery)

	if len(query) == 0 {
		return -1, -1
	}

	startRow := ed.Row
	startColumn := ed.Column

	for row := startRow; row < len(ed.Lines); row++ {
		line := ed.Lines[row].Content
		minStart := 0

		if row == startRow {
			minStart = startColumn + 1
		}

		for _, start := range findAllMatchStarts(line, query) {
			if start >= minStart {
				return row, start
			}
		}
	}

	for row := 0; row <= startRow; row++ {
		line := ed.Lines[row].Content
		maxStart := len(line)

		if row == startRow {
			maxStart = startColumn - 1
		}

		if maxStart < 0 {
			continue
		}

		for _, start := range findAllMatchStarts(line, query) {
			if start <= maxStart {
				return row, start
			}
		}
	}

	return -1, -1
}

func (ed *Editor) matchAtCursor() bool {
	query := []rune(ed.SearchQuery)
	line := ed.Lines[ed.Row].Content

	if len(query) == 0 || ed.Column+len(query) > len(line) {
		return false
	}

	for i, r := range query {
		if line[ed.Column+i] != r {
			return false
		}
	}

	return true
}

func (ed *Editor) replaceAt(row int, column int) {
	query := []rune(ed.SearchQuery)
	replacement := []rune(ed.ReplaceQuery)
	line := ed.Lines[row].Content

	newLine := make([]rune, 0, len(line)-len(query)+len(replacement))
	newLine = append(newLine, line[:column]...)
	newLine = append(newLine, replacement...)
	newLine = append(newLine, line[column+len(query):]...)

	ed.Lines[row].Content = newLine
}

func (ed *Editor) ReplaceCurrentMatch() bool {
	ed.ClearSelection()

	if !ed.matchAtCursor() {
		row, column := ed.FindNextMatch()

		if row == -1 {
			return false
		}

		ed.Row = row
		ed.Column = column
		ed.DesiredColumn = column
	}

	ed.beginChange("replace")

	ed.replaceAt(ed.Row, ed.Column)
	ed.Column += len([]rune(ed.ReplaceQuery))
	ed.DesiredColumn = ed.Column
	ed.Dirty = true

	if nextRow, nextColumn := ed.FindNextMatch(); nextRow != -1 {
		ed.Row = nextRow
		ed.Column = nextColumn
		ed.DesiredColumn = nextColumn
	}

	return true
}

func (ed *Editor) ReplaceAll() int {
	ed.ClearSelection()

	query := []rune(ed.SearchQuery)

	if len(query) == 0 {
		return 0
	}

	ed.beginChange("replaceall")

	count := 0

	for row := range ed.Lines {
		starts := findAllMatchStarts(ed.Lines[row].Content, query)

		for i := len(starts) - 1; i >= 0; i-- {
			ed.replaceAt(row, starts[i])
			count++
		}
	}

	if count > 0 {
		ed.Dirty = true
		ed.Column = normalizeGraphemeColumn(ed.Lines[ed.Row].Content, ed.Column)
		ed.DesiredColumn = ed.Column
	}

	return count
}

func (ed *Editor) snapshot() Snapshot {
	return Snapshot{
		Lines:  cloneLines(ed.Lines),
		Row:    ed.Row,
		Column: ed.Column,
	}
}

func (ed *Editor) restore(snapshot Snapshot) {
	ed.Lines = cloneLines(snapshot.Lines)
	ed.Row = snapshot.Row
	ed.Column = snapshot.Column
	ed.DesiredColumn = snapshot.Column
	ed.Dirty = true
	ed.lastAction = ""
	ed.ClearSelection()
}

func (ed *Editor) beginChange(kind string) {
	if ed.History == nil {
		return
	}

	if kind == ed.lastAction {
		return
	}

	ed.History.Push(ed.snapshot())
	ed.lastAction = kind
}

func (ed *Editor) Undo() {
	if ed.History == nil {
		return
	}

	previous, ok := ed.History.Undo(ed.snapshot())

	if !ok {
		ed.StatusMessage = "Nothing to undo!"
		return
	}

	ed.restore(previous)
	ed.StatusMessage = "Undo"
}

func (ed *Editor) Redo() {
	if ed.History == nil {
		return
	}

	next, ok := ed.History.Redo(ed.snapshot())

	if !ok {
		ed.StatusMessage = "Nothing to redo!"
		return
	}

	ed.restore(next)
	ed.StatusMessage = "Redo"
}

func (ed *Editor) Insert(value input.SimpleKey) {
	ed.beginChange("insert")

	if ed.HasSelection() {
		ed.deleteSelection()
	}

	ed.Lines[ed.Row].Content = append(ed.Lines[ed.Row].Content, 0)
	copy(ed.Lines[ed.Row].Content[ed.Column+1:], ed.Lines[ed.Row].Content[ed.Column:])
	ed.Lines[ed.Row].Content[ed.Column] = rune(value)
	ed.Column++
	ed.DesiredColumn = ed.Column
	ed.Dirty = true
}

func isIndentRune(r rune) bool {
	return r == ' ' || r == '\t'
}

func (ed *Editor) isLinePrefixIndentOnly() bool {
	line := ed.Lines[ed.Row].Content

	for i := 0; i < ed.Column; i++ {
		if !isIndentRune(line[i]) {
			return false
		}
	}

	return true
}

func (ed *Editor) Backspace() {
	ed.beginChange("backspace")

	if ed.HasSelection() {
		ed.deleteSelection()
		ed.Dirty = true
		return
	}

	if ed.Column > 0 {
		current := ed.Lines[ed.Row].Content

		if ed.isLinePrefixIndentOnly() && ed.Column >= 4 && string(current[ed.Column-4:ed.Column]) == "    " {
			ed.Lines[ed.Row].Content = append(current[:ed.Column-4], current[ed.Column:]...)
			ed.Column -= 4
			ed.DesiredColumn = ed.Column
			ed.Dirty = true
			return
		}

		start := previousGraphemeStart(current, ed.Column)

		ed.Lines[ed.Row].Content = append(current[:start], current[ed.Column:]...)
		ed.Column = start
		ed.DesiredColumn = ed.Column
		ed.Dirty = true
		return
	}

	if ed.Row > 0 {
		previous := ed.Lines[ed.Row-1].Content
		current := ed.Lines[ed.Row].Content

		ed.Column = len(previous)
		ed.DesiredColumn = ed.Column
		ed.Lines[ed.Row-1].Content = append(previous, current...)
		ed.Lines = append(ed.Lines[:ed.Row], ed.Lines[ed.Row+1:]...)
		ed.Row--
		ed.Dirty = true
	}
}

func (ed *Editor) Delete() {
	ed.beginChange("delete")

	if ed.HasSelection() {
		ed.deleteSelection()
		ed.Dirty = true
		return
	}

	currentLine := ed.Lines[ed.Row].Content

	if ed.Column < len(currentLine) {
		end := nextGraphemeEnd(currentLine, ed.Column)

		ed.Lines[ed.Row].Content = append(
			currentLine[:ed.Column],
			currentLine[end:]...,
		)

		ed.Dirty = true

		return
	}

	if ed.Column == len(currentLine) && ed.Row < len(ed.Lines)-1 {
		nextLine := ed.Lines[ed.Row+1].Content
		ed.Lines[ed.Row].Content = append(currentLine, nextLine...)
		ed.Lines = append(ed.Lines[:ed.Row+1], ed.Lines[ed.Row+2:]...)
		ed.Dirty = true
	}
}

func (ed *Editor) DeleteLineContent() {
	ed.beginChange("deleteline")
	ed.ClearSelection()

	if len(ed.Lines[ed.Row].Content) > 0 {
		ed.Lines[ed.Row].Content = nil
		ed.Dirty = true
	}

	ed.Column = 0
	ed.DesiredColumn = ed.Column
}

func (ed *Editor) Tab() {
	for i := 0; i < 4; i++ {
		ed.Insert(input.SimpleKey(' '))
	}
}

func lineIndentPrefix(line []rune) []rune {
	var indent []rune

	for _, r := range line {
		if isIndentRune(r) {
			indent = append(indent, r)
		} else {
			break
		}
	}

	return indent
}

func (ed *Editor) Enter() {
	ed.beginChange("enter")

	if ed.HasSelection() {
		ed.deleteSelection()
	}

	line := ed.Lines[ed.Row].Content
	before := line[:ed.Column]
	after := line[ed.Column:]

	indent := lineIndentPrefix(before)

	ed.Lines[ed.Row].Content = before

	newLineContent := make([]rune, 0, len(indent)+len(after))
	newLineContent = append(newLineContent, indent...)
	newLineContent = append(newLineContent, after...)

	newLine := Line{
		Content: newLineContent,
	}

	ed.Lines = append(ed.Lines, Line{})
	copy(ed.Lines[ed.Row+2:], ed.Lines[ed.Row+1:])
	ed.Lines[ed.Row+1] = newLine

	ed.Row++
	ed.Column = len(indent)
	ed.DesiredColumn = ed.Column
	ed.Dirty = true
}

func (ed *Editor) moveVertical(delta int) {
	ed.lastAction = ""

	if !ed.selecting {
		ed.ClearSelection()
	}

	rows := ed.visualRows(ed.wrapWidth())
	current, visualColumn := cursorVisual(rows, ed.Lines, ed.Row, ed.Column)

	target := current + delta
	if target < 0 || target >= len(rows) {
		return
	}

	if !ed.vertActive || ed.vertAnchorRow != ed.Row || ed.vertAnchorColumn != ed.Column {
		ed.vertDesired = visualColumn
	}

	vr := rows[target]
	line := ed.Lines[vr.Line].Content

	column := columnAtVisualWidth(line, vr, ed.vertDesired, isLastOfLine(rows, target))

	ed.Row = vr.Line
	ed.Column = column
	ed.DesiredColumn = column

	ed.vertAnchorRow = ed.Row
	ed.vertAnchorColumn = ed.Column
	ed.vertActive = true
}

func (ed *Editor) MoveUp() {
	ed.moveVertical(-1)
}

func (ed *Editor) MoveDown() {
	ed.moveVertical(1)
}

func (ed *Editor) Scroll(size terminal.Size) {
	editorHeight := size.Height - 3

	ed.WrapWidth = ed.textWidth(size)

	rows := ed.visualRows(ed.WrapWidth)
	cursorRow, _ := cursorVisual(rows, ed.Lines, ed.Row, ed.Column)

	if cursorRow < ed.ScrollRow {
		ed.ScrollRow = cursorRow
	}

	if cursorRow >= ed.ScrollRow+editorHeight {
		ed.ScrollRow = cursorRow - editorHeight + 1
	}

	maxScrollRow := max(len(rows)-editorHeight, 0)
	ed.ScrollRow = min(ed.ScrollRow, maxScrollRow)
}

func (ed *Editor) MoveLeft() {
	ed.lastAction = ""

	if !ed.selecting {
		ed.ClearSelection()
	}

	if ed.Column == 0 {
		if ed.Row > 0 {
			ed.Row--
			ed.Column = len(ed.Lines[ed.Row].Content)
			ed.DesiredColumn = ed.Column
		}
	} else {
		ed.Column = previousGraphemeStart(ed.Lines[ed.Row].Content, ed.Column)
		ed.DesiredColumn = ed.Column
	}
}

func (ed *Editor) MoveRight() {
	ed.lastAction = ""

	if !ed.selecting {
		ed.ClearSelection()
	}

	if ed.Column < len(ed.Lines[ed.Row].Content) {
		ed.Column = nextGraphemeEnd(ed.Lines[ed.Row].Content, ed.Column)
		ed.DesiredColumn = ed.Column
	} else if ed.Row < len(ed.Lines)-1 {
		ed.Row++
		ed.Column = 0
		ed.DesiredColumn = ed.Column
	}
}

func (ed *Editor) MoveWordLeft() {
	ed.lastAction = ""

	if !ed.selecting {
		ed.ClearSelection()
	}

	if ed.Column == 0 {
		if ed.Row == 0 {
			return
		}

		ed.Row--
		ed.Column = len(ed.Lines[ed.Row].Content)
	}

	ed.Column = moveToWordStart(ed.Lines[ed.Row].Content, ed.Column)

	ed.Column = normalizeGraphemeColumn(
		ed.Lines[ed.Row].Content,
		ed.Column,
	)

	ed.DesiredColumn = ed.Column
}

func (ed *Editor) MoveWordRight() {
	ed.lastAction = ""

	if !ed.selecting {
		ed.ClearSelection()
	}

	if ed.Column >= len(ed.Lines[ed.Row].Content) {
		if ed.Row >= len(ed.Lines)-1 {
			return
		}

		ed.Row++
		ed.Column = 0
	}

	ed.Column = moveToWordEnd(ed.Lines[ed.Row].Content, ed.Column)

	ed.Column = normalizeGraphemeColumn(
		ed.Lines[ed.Row].Content,
		ed.Column,
	)

	ed.DesiredColumn = ed.Column
}

func (ed *Editor) Home() {
	ed.lastAction = ""

	if !ed.selecting {
		ed.ClearSelection()
	}

	rows := ed.visualRows(ed.wrapWidth())
	index, _ := cursorVisual(rows, ed.Lines, ed.Row, ed.Column)

	ed.Column = rows[index].Start
	ed.DesiredColumn = ed.Column
}

func (ed *Editor) End() {
	ed.lastAction = ""

	if !ed.selecting {
		ed.ClearSelection()
	}

	rows := ed.visualRows(ed.wrapWidth())
	index, _ := cursorVisual(rows, ed.Lines, ed.Row, ed.Column)

	ed.Column = visualRowEnd(rows, index, ed.Lines)
	ed.DesiredColumn = ed.Column
}

func gutterWidth(lineCount int) int {
	digits := len(fmt.Sprintf("%d", lineCount))

	if digits < 3 {
		digits = 3
	}

	return digits + 1
}

func writeHighlightedLine(buf *strings.Builder, content []rune, query []rune, isCurrentLine bool, selectionStart int, selectionEnd int, selected bool) {
	if len(query) == 0 && !selected {
		buf.WriteString(string(content))
		return
	}

	baseBg := ""
	if isCurrentLine {
		baseBg = terminal.CurrentLineBg
	}

	matches := findAllMatchStarts(content, query)
	matchLen := len(query)
	matchIndex := 0

	for i := 0; i < len(content); {
		if selected && i >= selectionStart && i < selectionEnd {
			buf.WriteString(terminal.SelectionBg)
			buf.WriteString(terminal.SelectionFg)
			buf.WriteRune(content[i])
			buf.WriteString(terminal.Reset)
			buf.WriteString(baseBg)
			i++
			continue
		}

		for matchIndex < len(matches) && matches[matchIndex] < i {
			matchIndex++
		}

		if matchIndex < len(matches) && matches[matchIndex] == i {
			matchEnd := i + matchLen

			if !(selected && i < selectionEnd && matchEnd > selectionStart) {
				buf.WriteString(terminal.MatchBg)
				buf.WriteString(terminal.MatchFg)
				buf.WriteString(string(content[i:matchEnd]))
				buf.WriteString(terminal.Reset)
				buf.WriteString(baseBg)
				i = matchEnd
				matchIndex++
				continue
			}

			matchIndex++
		}

		buf.WriteRune(content[i])
		i++
	}
}

func Render(ed *Editor, size terminal.Size, fileName string) {
	var buf strings.Builder

	buf.WriteString(terminal.HideCursor)
	buf.WriteString(terminal.MoveCursorSeq(1, 1))

	title := " DOSH v0.1.0 "
	leftRule := 2

	if size.Width < len(title)+leftRule {
		headerText := string(truncateRunes([]rune(title), size.Width))
		buf.WriteString(terminal.TitleFg)
		buf.WriteString(headerText)
		buf.WriteString(terminal.Reset)
	} else {
		buf.WriteString(terminal.RuleFg)
		buf.WriteString(strings.Repeat("─", leftRule))
		buf.WriteString(terminal.Reset)
		buf.WriteString(terminal.TitleFg)
		buf.WriteString(title)
		buf.WriteString(terminal.Reset)
		buf.WriteString(terminal.RuleFg)

		rightRule := size.Width - leftRule - len(title)
		if rightRule > 0 {
			buf.WriteString(strings.Repeat("─", rightRule))
		}
		buf.WriteString(terminal.Reset)
	}

	editorHeight := size.Height - 3
	gw := gutterWidth(len(ed.Lines))
	query := []rune(ed.SearchQuery)

	rows := ed.visualRows(ed.textWidth(size))

	for i := 0; i < editorHeight; i++ {
		buf.WriteString(terminal.MoveCursorSeq(i+2, 1))
		buf.WriteString(terminal.ClearLineSeq())

		visIndex := ed.ScrollRow + i

		if visIndex >= len(rows) {
			continue
		}

		vr := rows[visIndex]
		isCurrent := vr.Line == ed.Row

		lineNumberField := strings.Repeat(" ", gw)
		if vr.Start == 0 {
			lineNumberField = fmt.Sprintf("%*d ", gw-1, vr.Line+1)
		}

		if isCurrent {
			buf.WriteString(terminal.CurrentLineBg)
			buf.WriteString(terminal.GutterActiveFg)
		} else {
			buf.WriteString(terminal.GutterFg)
		}

		buf.WriteString(lineNumberField)
		buf.WriteString(terminal.Reset)

		if isCurrent {
			buf.WriteString(terminal.CurrentLineBg)
		}

		content := ed.Lines[vr.Line].Content[vr.Start:vr.End]

		selectionStart, selectionEnd, selected := ed.selectionBounds(vr.Line)

		if selected {
			selectionStart = max(selectionStart-vr.Start, 0)
			selectionEnd = min(selectionEnd-vr.Start, len(content))
			selected = selectionStart < selectionEnd
		}

		writeHighlightedLine(&buf, content, query, isCurrent, selectionStart, selectionEnd, selected)

		if isCurrent {
			padding := size.Width - gw - displayWidth(content)
			if padding > 0 {
				buf.WriteString(strings.Repeat(" ", padding))
			}
		}

		buf.WriteString(terminal.Reset)
	}

	buf.WriteString(terminal.MoveCursorSeq(size.Height-1, 1))
	buf.WriteString(terminal.RuleFg)
	if size.Width > 0 {
		buf.WriteString(strings.Repeat("─", size.Width))
	}
	buf.WriteString(terminal.Reset)

	buf.WriteString(terminal.MoveCursorSeq(size.Height, 1))
	buf.WriteString(terminal.ClearLineSeq())

	var statusLeft strings.Builder
	if fileName != "" {
		statusLeft.WriteString(fileName)
		statusLeft.WriteString("  ·  ")
	}
	statusLeft.WriteString(fmt.Sprintf("Ln %d, Col %d", ed.Row+1, ed.Column+1))

	leftStr := statusLeft.String()
	leftWidth := uniseg.StringWidth(leftStr)
	if leftWidth > size.Width {
		leftStr = string(truncateRunes([]rune(leftStr), size.Width))
		buf.WriteString(terminal.StatusFg)
		buf.WriteString(leftStr)
		buf.WriteString(terminal.Reset)
	} else {
		buf.WriteString(terminal.StatusFg)
		buf.WriteString(leftStr)
		buf.WriteString(terminal.Reset)

		remainingWidth := size.Width - leftWidth

		if ed.StatusMessage != "" {
			msg := "   " + ed.StatusMessage
			if uniseg.StringWidth(msg) <= remainingWidth {
				buf.WriteString(terminal.StatusFg)
				buf.WriteString(msg)
				buf.WriteString(terminal.Reset)
			}
		} else {
			shortcuts := []struct {
				key, label string
			}{
				{"^S", "Save"},
				{"^F", "Find"},
				{"^R", "Replace"},
				{"^Z/^Y", "Undo/Redo"},
				{"^C", "Copy"},
				{"^X", "Cut"},
				{"^V", "Paste"},
				{"^Q", "Quit"},
			}

			var shortcutsBuf strings.Builder
			shortcutsBuf.WriteString("  ")

			for _, s := range shortcuts {
				item := s.key + " " + s.label + "  "
				if uniseg.StringWidth(shortcutsBuf.String()+item) > remainingWidth {
					break
				}
				shortcutsBuf.WriteString(item)
			}

			buf.WriteString(terminal.StatusFg)
			buf.WriteString(shortcutsBuf.String())
			buf.WriteString(terminal.Reset)
		}
	}

	cursorRow, cursorColumn := cursorVisual(rows, ed.Lines, ed.Row, ed.Column)

	buf.WriteString(
		terminal.MoveCursorSeq(
			cursorRow-ed.ScrollRow+2,
			cursorColumn+gw+1,
		),
	)

	buf.WriteString(terminal.ShowCursor)

	os.Stdout.WriteString(buf.String())
}
