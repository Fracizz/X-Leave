package main

import (
	"database/sql"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type book struct {
	t  *testing.T
	db *sql.DB
	Ledger
}

func setup(t *testing.T) *book {
	t.Helper()
	db, err := openDB(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	l, err := transact(db, nil)
	if err != nil {
		t.Fatal(err)
	}
	return &book{t, db, l}
}
func (b *book) run(c Command, wantErr string) {
	b.t.Helper()
	c.Revision = b.Revision
	if c.Employee == 0 {
		c.Employee = 1
	}
	if c.Date == "" {
		c.Date = "2020-05-02"
	}
	l, err := transact(b.db, &c)
	if wantErr != "" {
		if err == nil || !strings.Contains(err.Error(), wantErr) {
			b.t.Fatalf("expected %q got %v", wantErr, err)
		}
		return
	}
	if err != nil {
		b.t.Fatal(err)
	}
	b.Ledger = l
}
func TestCapAndSnapshot(t *testing.T) {
	b := setup(t)
	b.run(Command{Action: "work", Category: 2, Minutes: 240}, "")
	b.run(Command{Action: "settings", Name: "A", Standard: 480}, "")
	b.run(Command{Action: "work", Category: 2, Minutes: 360}, "")
	b.run(Command{Action: "work", Category: 2, Minutes: 5}, "")
	b.run(Command{Action: "work", Category: 2, Date: "2020-05-03", Minutes: 610}, "")
	for i, n := range []int{240, 195, 0, 480} {
		if b.Entries[i].Minutes != n {
			t.Fatal(b.Entries)
		}
	}
	if b.Entries[1].Standard != 435 || b.Entries[1].Actual != 360 {
		t.Fatal(b.Entries)
	}
	b.run(Command{Action: "work", Category: 2, Minutes: 900}, "24 小时")
	b.run(Command{Action: "void", Target: 1}, "封顶")
	b.run(Command{Action: "grant", Category: 2, Minutes: 5}, "加班")
}
func TestSplitRestoreAndRollback(t *testing.T) {
	b := setup(t)
	b.run(Command{Action: "work", Category: 2, Minutes: 435}, "")
	b.run(Command{Action: "work", Date: "2020-05-01", Category: 2, Minutes: 645}, "")
	b.run(Command{Action: "leave", Category: 2, Minutes: 555}, "")
	if len(b.Links) != 2 || b.Links[0] != (Allocation{3, 2, 435}) || b.Links[1] != (Allocation{3, 1, 120}) {
		t.Fatal(b.Links)
	}
	b.run(Command{Action: "void", Target: 2}, "已被使用")
	b.run(Command{Action: "leave", Category: 2, Minutes: 316}, "不足")
	b.run(Command{Action: "void", Target: 3}, "")
	b.run(Command{Action: "void", Target: 3}, "已撤销")
	b.run(Command{Action: "leave", Category: 2, Minutes: 870}, "")
	if len(b.Entries) != 4 || len(b.Links) != 4 || !b.Entries[2].Void {
		t.Fatal(b.Ledger)
	}
}
func TestIsolationAndManualSources(t *testing.T) {
	b := setup(t)
	b.run(Command{Action: "employee", Name: "乙", Standard: 435}, "")
	b.run(Command{Action: "category", Name: "福利假"}, "")
	b.run(Command{Action: "grant", Category: 4, Minutes: 870}, "")
	b.run(Command{Action: "grant", Category: 4, Minutes: 120}, "")
	b.run(Command{Action: "leave", Category: 1, Minutes: 5}, "不足")
	b.run(Command{Action: "leave", Category: 4, Minutes: 1, Date: "2020-04-30"}, "不足")
	b.run(Command{Action: "leave", Category: 4, Employee: 2, Minutes: 20, Sources: []int{1}}, "无效")
	b.run(Command{Action: "leave", Category: 4, Minutes: 121, Sources: []int{2, 2}}, "无效")
	b.run(Command{Action: "leave", Category: 4, Minutes: 121, Sources: []int{2}}, "不足")
	b.run(Command{Action: "leave", Category: 4, Minutes: 60, Sources: []int{2}}, "")
	if len(b.Links) != 1 || b.Links[0].Source != 2 {
		t.Fatal(b.Links)
	}
	b.run(Command{Action: "void", Target: 1}, "")
	b.run(Command{Action: "leave", Category: 4, Minutes: 61}, "不足")
}
func TestStaleAndBackup(t *testing.T) {
	b := setup(t)
	b.run(Command{Action: "grant", Category: 1, Minutes: 435}, "")
	if _, err := transact(b.db, &Command{Action: "grant", Employee: 1, Category: 1, Minutes: 435, Date: "2020-01-01"}); err == nil {
		t.Fatal("accepted stale revision")
	}
	r := httptest.NewRecorder()
	routes(b.db, ".").ServeHTTP(r, httptest.NewRequest("GET", "/api/backup", nil))
	if r.Code != 200 {
		t.Fatal(r.Body.String())
	}
	path := filepath.Join(t.TempDir(), "restored.db")
	if err := os.WriteFile(path, r.Body.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	db, err := openDB(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	restored, err := transact(db, nil)
	if err != nil || len(restored.Entries) != 1 || restored.Entries[0].Minutes != 435 {
		t.Fatal(restored, err)
	}
}
