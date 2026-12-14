package main

import (
	"strings"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/lipgloss"
)

// A physical viewport row must never contain a newline, even after styling.
var rowLineBreaks = strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ", "\t", " ")

func (m model) fitLine(line string) string {
	line = rowLineBreaks.Replace(line)
	if m.width > 0 {
		return ansi.Truncate(line, m.width, "")
	}
	return line
}

// Truncate before applying the width style, otherwise Lip Gloss may wrap it.
func (m model) viewportRow(style lipgloss.Style, width int, content string) string {
	if m.width > 0 {
		width = min(width, m.width)
	}
	width = max(1, width)
	content = ansi.Truncate(rowLineBreaks.Replace(content), width, "")
	return m.fitLine(style.Width(width).Render(content))
}

// Selection information takes priority over optional controls and the range
// on very narrow terminals; never hide an off-screen destructive selection.
func (m model) viewportFooter(selection, rowRange, controls string) string {
	return m.fitLine(selection + "  " + dimStyle.Render(rowRange+"  "+controls))
}
func (m model) fitLines(s string) string {
	lines:=strings.Split(s,"\n")
	for i:=range lines { lines[i]=m.fitLine(lines[i]) }
	return strings.Join(lines,"\n")
}
func windowBounds(n,cursor,size int)(int,int) {
	if n<=0 { return 0,0 }
	size=max(1,size)
	cursor=max(0,min(cursor,n-1))
	start:=max(0,cursor-size+1)
	return start,min(n,start+size)
}
func (m model) bodyHeight() int {
	if m.height<=0 { return 24 }
	return max(1,m.height-strings.Count(m.renderHeader(),"\n"))
}
func (m model) windowLayout(prefix string,n,cursor int)(string,int,int) {
	height:=m.bodyHeight()
	lines:=strings.Split(strings.TrimSuffix(prefix,"\n"),"\n")
	lines=lines[:min(len(lines),max(0,height-2))]
	prefix=""
	if len(lines)>0 { prefix=m.fitLines(strings.Join(lines,"\n"))+"\n" }
	start,end:=windowBounds(n,cursor,height-len(lines)-1)
	return prefix,start,end
}
func (m model) listPageSize() int {
	reserved:=5
	if m.sortMode!=sortRecent || m.filterMode!=filterAll || m.searching || m.searchQuery!="" || m.expiryDays>0 { reserved+=2 }
	if m.rescanning { reserved+=2 }
	return max(1,m.bodyHeight()-reserved)
}
func (m model) detailPageSize() int {
	reserved:=8
	if m.detailProject.ProjectPath!="" { reserved++ }
	if m.detailSearching || m.detailQuery!="" { reserved++ }
	if m.detailNotice!="" { reserved+=2 }
	return max(1,m.bodyHeight()-reserved)
}
func sessionLabel(s ProjectSession,width int)string {
	id := rowLineBreaks.Replace(s.ID)
	if s.Title == "" {
		return ansi.Truncate(id, width, "")
	}
	return ansi.Truncate(ansi.Truncate(id, 8, "")+"  "+rowLineBreaks.Replace(s.Title), width, "…")
}
