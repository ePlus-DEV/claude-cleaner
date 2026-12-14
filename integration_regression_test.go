package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)
func TestIntegratedViewport(t *testing.T) {
	for _,dim:=range [][2]int{{140,40},{100,30},{80,24},{60,15},{120,18}} {
		m:=newModel(t.TempDir(),"","")
		m.width,m.height=dim[0],dim[1]
		m.dryRun=true
		for i:=0;i<60;i++ {
			m.sessions=append(m.sessions,mkSession(i))
			m.categories=append(m.categories,Category{Key:itoa(i),Label:"Category "+itoa(i)})
			m.projectSessions=append(m.projectSessions,ProjectSession{Index:i,ID:itoa(i),Title:strings.Repeat("界",40)+" Session "+itoa(i),Size:1024,MessageCount:100})
		}
		for _,state:=range []appState{stateList,stateCategories,stateProjectDetail} {
			m.state=state
			m.cursor,m.categoryCursor,m.detailCursor=59,59,59
			view:=m.View()
			if lipgloss.Height(view)>m.height { t.Fatalf("%v state %v height %d",dim,state,lipgloss.Height(view)) }
			if !strings.Contains(view,"▶") || !strings.Contains(view,"/60]") { t.Fatalf("%v state %v: cursor or range missing: %s",dim,state,view) }
			for _,line:=range strings.Split(view,"\n") { if lipgloss.Width(line)>m.width { t.Fatalf("line exceeds width: %s",line) } }
		}
	}
}
func TestIntegratedTitlePreview(t *testing.T) {
	path:=filepath.Join(t.TempDir(),"session.jsonl")
	data:=`{"type":"user","message":{"content":"<system-reminder>ignore</system-reminder>"}}
{"type":"user","message":{"content":"First prompt"}}
{"type":"custom-title","customTitle":"Renamed"}
{"type":"custom-title","customTitle":"Latest"}
`
	if err:=os.WriteFile(path,[]byte(data),0600);err!=nil { t.Fatal(err) }
	if title:=readSessionTitle(path);title!="Latest" { t.Fatalf("title=%q",title) }
	if err:=os.WriteFile(path,[]byte(strings.Join(strings.Split(data,"\n")[:2],"\n")),0600);err!=nil { t.Fatal(err) }
	if title:=readSessionTitle(path);title!="First prompt" { t.Fatalf("fallback=%q",title) }
	data=`{"type":"user","message":{"content":"`+strings.Repeat("界",1201)+`"}}`
	if err:=os.WriteFile(path,[]byte(data),0600);err!=nil { t.Fatal(err) }
	msgs:=readSessionPreview(path,80)
	if len(msgs)!=1 || !utf8.ValidString(msgs[0].Text) { t.Fatal("invalid preview text") }
	m:=newModel(t.TempDir(),"","")
	m.width,m.height=60,15
	m.state=stateSessionPreview
	m.previewMessages=[]previewMessage{{Role:"user",Text:strings.Repeat("line\n",100)+"TAIL"}}
	next,_:=m.handlePreviewKey(tea.KeyMsg{Type:tea.KeyRunes,Runes:[]rune("G")})
	if !strings.Contains(next.(model).View(),"TAIL") { t.Fatal("preview tail hidden") }
	m.state=stateProjectDetail
	m.detailSearching=true
	next,cmd:=m.Update(tea.KeyMsg{Type:tea.KeyRunes,Runes:[]rune("q")})
	if cmd!=nil || next.(model).detailQuery!="q" { t.Fatal("q did not reach detail search") }
}

func TestReviewSelectionFooter(t *testing.T) {
	m := newModel(t.TempDir(), "", "")
	m.width, m.height = 80, 24
	m.sessions = []Session{
		{Index: 0, Name: "hidden", HasData: true, Size: 1024, TotalTokens: 1000, HasTokenData: true},
		{Index: 1, Name: "visible", HasData: true},
	}
	m.selected[0] = true
	m.state = stateList
	for _, query := range []string{"visible", "no matches"} {
		m.searchQuery = query
		view := m.View()
		for _, want := range []string{"1 selected", "1.0 KB", formatTokens(1000)+" tok"} {
			if !strings.Contains(view, want) {
				t.Fatalf("query %q: missing %q in footer: %s", query, want, view)
			}
		}
	}
	m.state = stateCategories
	for i := 0; i < 60; i++ {
		m.categories = append(m.categories, Category{Key: itoa(i), Label: "Category "+itoa(i), Exists:true, Size:1024})
	}
	m.categorySelected["0"] = true
	m.categoryCursor = 59
	view := m.View()
	if !strings.Contains(view, "1 selected") || !strings.Contains(view, "1.0 KB") || !strings.Contains(view, "/60]") {
		t.Fatalf("category selection summary lost: %s", view)
	}
}

func TestReviewPhysicalRow(t *testing.T) {
	m := newModel(t.TempDir(), "", "")
	m.width = 100
	row := m.viewportRow(rowNormalStyle, 100, strings.Repeat("a", 95)+"  1.0 KB")
	if strings.ContainsAny(row, "\r\n") || lipgloss.Width(row) > 100 {
		t.Fatalf("wrapped viewport row: %q", row)
	}
	if got := m.fitLine("first\r\nsecond"); got != "first second" {
		t.Fatalf("fitLine failed: %q", got)
	}
}

func TestReviewReminderCleanup(t *testing.T) {
	block := "<system-reminder>hidden</system-reminder>"
	input := "topic "+strings.Repeat(block, 30000)+"\nend"
	if got := cleanTitle(input); got != "topic end" {
		t.Fatalf("unexpected title: %q", got)
	}
	if got := cleanPreviewText(input); got != "topic \nend" {
		t.Fatalf("unexpected preview: %q", got)
	}
	if got := stripReminderBlocks("keep"+block+"text<system-reminder>unfinished"); got != "keeptext" {
		t.Fatalf("unterminated block: %q", got)
	}
	if got := stripReminderBlocks("plain"); got != "plain" {
		t.Fatalf("plain text changed: %q", got)
	}
}

func BenchmarkReminderCleanup(b *testing.B) {
	input := "topic "+strings.Repeat("<system-reminder>hidden</system-reminder>", 30000)+" tail"
	b.ReportAllocs()
	b.SetBytes(int64(len(input)))
	for i := 0; i < b.N; i++ {
		_ = stripReminderBlocks(input)
	}
}
