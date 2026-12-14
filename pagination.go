package main

import (
	"strings"
	"github.com/charmbracelet/x/ansi"
)

func (m model) fitLine(line string) string {
	if m.width > 0 { return ansi.Truncate(line,m.width,"") }
	return line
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
	if s.Title=="" { return ansi.Truncate(s.ID,width,"") }
	return ansi.Truncate(ansi.Truncate(s.ID,8,"")+"  "+s.Title,width,"…")
}
