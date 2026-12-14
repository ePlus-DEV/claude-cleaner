package main

import (
	"strings"
	"testing"
	"time"
)

// mkSession builds a session with unique Index/Name for windowing tests.
func mkSession(i int) Session {
	return Session{
		Index:   i,
		Name:    "proj-" + strings.Repeat("x", 0) + itoa(i),
		ProjectPath: "/tmp/proj-" + itoa(i),
		Modified: time.Now(),
		Size:    1024,
		HasData: true,
	}
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	digits := ""
	for i > 0 {
		digits = string(rune('0'+i%10)) + digits
		i /= 10
	}
	return digits
}

func windowedRows(view string) []int {
	// Extract rendered row indices: project rows render "proj-N" names.
	var idx []int
	for _, line := range strings.Split(view, "\n") {
		for pos := 0; pos < len(line); pos++ {
			if strings.HasPrefix(line[pos:], "proj-") {
				n := 0
				for pos+5 < len(line) && line[pos+5] >= '0' && line[pos+5] <= '9' {
					n = n*10 + int(line[pos+5]-'0')
					pos++
				}
				idx = append(idx, n)
			}
		}
	}
	return idx
}

func windowedCats(view string) []int {
	// Category rows render "Category N" labels.
	var idx []int
	for _, line := range strings.Split(view, "\n") {
		for pos := 0; pos < len(line); pos++ {
			if strings.HasPrefix(line[pos:], "Category ") {
				n := 0
				pos += 9
				for pos < len(line) && line[pos] >= '0' && line[pos] <= '9' {
					n = n*10 + int(line[pos]-'0')
					pos++
				}
				idx = append(idx, n)
			}
		}
	}
	return idx
}

func TestViewListWindowing(t *testing.T) {
	m := newModel("/tmp/cc", "/tmp/cc/.claude.json", "/tmp/cc/projects")
	m.width = 140
	m.height = 40

	for i := 0; i < 60; i++ {
		m.sessions = append(m.sessions, mkSession(i))
	}

	// Case 1: cursor at top, list longer than screen.
	// Expected: first rows rendered, cursor row visible.
	view := m.viewList()
	rows := windowedRows(view)
	if len(rows) == 0 {
		t.Fatal("no rows rendered")
	}
	if len(rows) > 30 {
		t.Fatalf("expected windowed rows (<=30), got %d", len(rows))
	}
	if rows[0] != 0 {
		t.Fatalf("expected first visible row 0, got %d", rows[0])
	}

	// Case 2: cursor in the middle - window must contain the cursor row.
	m.cursor = 30
	view = m.viewList()
	rows = windowedRows(view)
	found := false
	for _, r := range rows {
		if r == 30 {
			found = true
		}
	}
	if !found {
		t.Fatalf("cursor row 30 not visible in window; visible rows: %v", rows)
	}
	// Window must not include row 0 (scrolled away)
	for _, r := range rows {
		if r == 0 {
			t.Fatalf("row 0 should be scrolled out of window; visible: %v", rows)
		}
	}

	// Case 3: cursor at bottom - last row visible, no overflow.
	m.cursor = 59
	view = m.viewList()
	rows = windowedRows(view)
	found = false
	for _, r := range rows {
		if r == 59 {
			found = true
		}
	}
	if !found {
		t.Fatalf("cursor row 59 not visible at bottom; visible: %v", rows)
	}
	for _, r := range rows {
		if r > 59 {
			t.Fatalf("row %d beyond list end rendered", r)
		}
	}
}

func TestViewCategoriesWindowing(t *testing.T) {
	m := newModel("/tmp/cc", "/tmp/cc/.claude.json", "/tmp/cc/projects")
	m.width = 140
	m.height = 40

	for i := 0; i < 50; i++ {
		m.categories = append(m.categories, Category{
			Key:  "cat-" + itoa(i),
			Label: "Category " + itoa(i),
		})
	}

	// Cursor in the middle - window must contain cursor row.
	// (cursor 25 < maxVisible-1, so window stays at top; top row remains visible)
	m.categoryCursor = 25
	view := m.viewCategories()
	rows := windowedCats(view)
	found := false
	for _, r := range rows {
		if r == 25 {
			found = true
		}
	}
	if !found {
		t.Fatalf("cursor row 25 not visible; visible: %v", rows)
	}

	// Cursor near the bottom - window must scroll so cursor row is visible
	// and the top rows are scrolled out. Use cursor 49 (last of 50).
	m.categoryCursor = 49
	view = m.viewCategories()
	rows = windowedCats(view)
	found = false
	for _, r := range rows {
		if r == 49 {
			found = true
		}
	}
	if !found {
		t.Fatalf("cursor row 49 not visible at bottom; visible: %v", rows)
	}
	// "Category 0" in the footer ("0 selected") is not a row; check that
	// the row marker "○ Category 0" (row rendering prefix) is absent instead.
	if strings.Contains(view, "○ Category 0 ") {
		t.Fatalf("row 0 should be scrolled out; view contains its row marker")
	}
	_ = rows
}