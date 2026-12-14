package main

import (
	"fmt"
	"strings"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)
type previewLoadedMsg struct { path string; messages []previewMessage }
func (m model) openSessionPreview(s ProjectSession)(tea.Model,tea.Cmd) {
	m.previewSession=s
	m.previewMessages=nil
	m.previewOffset=0
	m.previewLoading=true
	m.state=stateSessionPreview
	return m,func()tea.Msg{return previewLoadedMsg{s.Path,readSessionPreview(s.Path,80)}}
}
func (m model) closePreview()(tea.Model,tea.Cmd) {
	m.state=stateProjectDetail
	m.previewMessages=nil
	m.previewOffset=0
	m.previewLoading=false
	return m,nil
}
func (m model) previewLines() []string {
	var lines []string
	width:=m.width
	if width<=0 { width=80 }
	for _,msg:=range m.previewMessages {
		role,color:="YOU",clrGreen
		if msg.Role=="assistant" { role,color="CLAUDE",clrPurple }
		lines=append(lines,m.fitLine(lipgloss.NewStyle().Foreground(color).Bold(true).Render(role+"  "+msg.Time)))
		body:=lipgloss.NewStyle().Width(max(1,width)).Render(msg.Text)
		for _,line:=range strings.Split(body,"\n") { lines=append(lines,m.fitLine(line)) }
		lines=append(lines,"")
	}
	return lines
}
func (m model) previewPageSize()int { return max(1,m.bodyHeight()-3) }
func (m model) handlePreviewKey(msg tea.KeyMsg)(tea.Model,tea.Cmd) {
	last:=max(0,len(m.previewLines())-m.previewPageSize())
	switch msg.String() {
	case "esc","v","backspace":return m.closePreview()
	case "up","k":m.previewOffset--
	case "down","j":m.previewOffset++
	case "pgup":m.previewOffset-=m.previewPageSize()
	case "pgdn":m.previewOffset+=m.previewPageSize()
	case "g":m.previewOffset=0
	case "G":m.previewOffset=last
	}
	m.previewOffset=max(0,min(last,m.previewOffset))
	return m,nil
}
func (m model) viewSessionPreview()string {
	header:=m.fitLine("Conversation preview: "+sessionLabel(m.previewSession,max(20,m.width)))+"\n"
	if m.previewLoading { return header+m.fitLine("Loading… (esc back)") }
	lines:=m.previewLines()
	if len(lines)==0 { return header+m.fitLine("No readable text found (esc back)") }
	size:=m.previewPageSize()
	start:=max(0,min(m.previewOffset,max(0,len(lines)-size)))
	end:=min(len(lines),start+size)
	footer:=m.fitLine(fmt.Sprintf("[%d-%d/%d lines] ↑/↓ PgUp/PgDn esc/v/q back",start+1,end,len(lines)))
	return header+m.fitLine("First 80 messages; 1200 chars/message; 32 MiB scan limit")+"\n"+strings.Join(lines[start:end],"\n")+"\n"+footer
}
