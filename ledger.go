package main

import (
	"database/sql"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	_ "modernc.org/sqlite"
)

const schema = `
PRAGMA foreign_keys=ON;
CREATE TABLE IF NOT EXISTS employees (
 id INTEGER PRIMARY KEY, name TEXT UNIQUE NOT NULL, standard INTEGER NOT NULL CHECK (standard BETWEEN 1 AND 1440)
);
INSERT OR IGNORE INTO employees VALUES(1,'我的账户',435);
CREATE TABLE IF NOT EXISTS categories(id INTEGER PRIMARY KEY, name TEXT UNIQUE NOT NULL);
INSERT OR IGNORE INTO categories VALUES(1,'年假'),(2,'调休'),(3,'育儿假');
CREATE TABLE IF NOT EXISTS entries (
 id INTEGER PRIMARY KEY, employee INTEGER NOT NULL REFERENCES employees,
 category INTEGER NOT NULL REFERENCES categories, date TEXT NOT NULL,
 kind TEXT NOT NULL CHECK(kind IN ('grant','work','leave')),
 actual INTEGER NOT NULL CHECK(actual>0), minutes INTEGER NOT NULL CHECK(minutes>=0),
 standard INTEGER NOT NULL, note TEXT NOT NULL, void INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS allocations (
 request INTEGER REFERENCES entries, source INTEGER REFERENCES entries,
 minutes INTEGER NOT NULL CHECK(minutes>0), PRIMARY KEY(request,source)
);
CREATE TABLE IF NOT EXISTS version (id INTEGER PRIMARY KEY, revision INTEGER NOT NULL);
INSERT OR IGNORE INTO version VALUES(1,0);
`

type Item struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Standard int    `json:"standard,omitempty"`
}
type Entry struct {
	ID       int    `json:"id"`
	Employee int    `json:"employee"`
	Category int    `json:"category"`
	Date     string `json:"date"`
	Kind     string `json:"kind"`
	Actual   int    `json:"actual"`
	Minutes  int    `json:"minutes"`
	Standard int    `json:"standard"`
	Note     string `json:"note"`
	Void     bool   `json:"void"`
}
type Allocation struct {
	Request int `json:"request"`
	Source  int `json:"source"`
	Minutes int `json:"minutes"`
}
type Ledger struct {
	Revision   int          `json:"revision"`
	Employees  []Item       `json:"employees"`
	Categories []Item       `json:"categories"`
	Entries    []Entry      `json:"entries"`
	Links      []Allocation `json:"links"`
}
type Command struct {
	Revision int    `json:"revision"`
	Action   string `json:"action"`
	Employee int    `json:"employee"`
	Name     string `json:"name"`
	Standard int    `json:"standard"`
	Category int    `json:"category"`
	Date     string `json:"date"`
	Minutes  int    `json:"minutes"`
	Note     string `json:"note"`
	Target   int    `json:"target"`
	Sources  []int  `json:"sources"`
}

type invalid string

func (e invalid) Error() string { return string(e) }

func openDB(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err = db.Exec(schema); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func queryRows[T any](tx *sql.Tx, q string, scan func(*sql.Rows, *T) error) ([]T, error) {
	rows, err := tx.Query(q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []T{}
	for rows.Next() {
		var v T
		if err := scan(rows, &v); err != nil {
			return nil, err
		}
		result = append(result, v)
	}
	return result, rows.Err()
}

func readLedger(tx *sql.Tx) (l Ledger, err error) {
	if err = tx.QueryRow("SELECT revision FROM version WHERE id=1").Scan(&l.Revision); err != nil {
		return
	}
	scanItem := func(r *sql.Rows, i *Item) error { return r.Scan(&i.ID, &i.Name, &i.Standard) }
	if l.Employees, err = queryRows(tx, "SELECT id,name,standard FROM employees ORDER BY id", scanItem); err != nil {
		return
	}
	if l.Categories, err = queryRows(tx, "SELECT id,name,0 FROM categories ORDER BY id", scanItem); err != nil {
		return
	}
	l.Entries, err = queryRows(tx, "SELECT id,employee,category,date,kind,actual,minutes,standard,note,void FROM entries ORDER BY date,id", func(r *sql.Rows, e *Entry) error {
		return r.Scan(&e.ID, &e.Employee, &e.Category, &e.Date, &e.Kind, &e.Actual, &e.Minutes, &e.Standard, &e.Note, &e.Void)
	})
	if err != nil {
		return
	}
	l.Links, err = queryRows(tx, "SELECT request,source,minutes FROM allocations ORDER BY request,rowid", func(r *sql.Rows, a *Allocation) error { return r.Scan(&a.Request, &a.Source, &a.Minutes) })
	return
}

// A revision is consumed only on commit. Double submits and stale tabs cannot
// charge the same balance twice.
func transact(db *sql.DB, c *Command) (Ledger, error) {
	tx, err := db.Begin()
	if err != nil {
		return Ledger{}, err
	}
	defer tx.Rollback()
	before, err := readLedger(tx)
	if err != nil {
		return Ledger{}, err
	}
	if c == nil {
		return before, nil
	}
	if before.Revision != c.Revision {
		return before, invalid("账本已有更新，请刷新后重试")
	}
	if err := before.apply(tx, *c); err != nil {
		return before, err
	}
	if _, err = tx.Exec("UPDATE version SET revision=revision+1"); err != nil {
		return before, err
	}
	after, err := readLedger(tx)
	if err != nil {
		return before, err
	}
	return after, tx.Commit()
}

func (l Ledger) apply(tx *sql.Tx, c Command) error {
	var person Item
	for _, p := range l.Employees {
		if p.ID == c.Employee {
			person = p
		}
	}
	if c.Action == "employee" || c.Action == "settings" || c.Action == "category" {
		name := strings.TrimSpace(c.Name)
		if name == "" || utf8.RuneCountInString(name) > 24 {
			return invalid("名称需要 1 至 24 个字符")
		}
		items := l.Employees
		if c.Action == "category" {
			items = l.Categories
		}
		for _, v := range items {
			if v.Name == name && !(c.Action == "settings" && person.ID == v.ID) {
				return invalid("名称已存在")
			}
		}
		if c.Action == "category" {
			_, err := tx.Exec("INSERT INTO categories(name) VALUES(?)", name)
			return err
		}
		if c.Standard < 1 || c.Standard > 1440 {
			return invalid("每日工时须在 1 分钟到 24 小时之间")
		}
		if c.Action == "employee" {
			_, err := tx.Exec("INSERT INTO employees(name,standard) VALUES(?,?)", name, c.Standard)
			return err
		}
		if person.ID == 0 {
			return invalid("找不到员工")
		}
		_, err := tx.Exec("UPDATE employees SET name=?,standard=? WHERE id=?", name, c.Standard, c.Employee)
		return err
	}
	if person.ID == 0 {
		return invalid("请选择员工")
	}
	active := map[int]Entry{}
	used := map[int]int{}
	for _, e := range l.Entries {
		if e.Employee == person.ID && !e.Void {
			active[e.ID] = e
		}
	}
	for _, a := range l.Links {
		if _, ok := active[a.Request]; ok {
			used[a.Source] += a.Minutes
		}
	}
	if c.Action == "void" {
		e, ok := active[c.Target]
		if !ok {
			return invalid("记录不存在或已撤销")
		}
		if used[e.ID] > 0 {
			return invalid("这笔额度已被使用，请先撤销关联请假")
		}
		if e.Kind == "work" && e.Minutes > 0 {
			for _, other := range active {
				if other.Kind == "work" && other.Date == e.Date && other.ID > e.ID && other.Actual > other.Minutes {
					return invalid("请先撤销当天后续受封顶影响的加班记录")
				}
			}
		}
		_, err := tx.Exec("UPDATE entries SET void=1 WHERE id=?", e.ID)
		return err
	}
	if _, err := time.Parse(time.DateOnly, c.Date); err != nil || c.Date < "1900-01-01" {
		return invalid("请选择有效日期")
	}
	if c.Action != "leave" && c.Date > time.Now().Format(time.DateOnly) {
		return invalid("加班和发放日期不能晚于今天")
	}
	if c.Minutes <= 0 || c.Minutes > 1440*366 || utf8.RuneCountInString(c.Note) > 200 {
		return invalid("时长或备注超出范围")
	}
	found := false
	for _, t := range l.Categories {
		if t.ID == c.Category {
			found = true
		}
	}
	if !found {
		return invalid("请选择假期类型")
	}
	standard, credited := person.Standard, c.Minutes
	var links []Allocation
	switch c.Action {
	case "work":
		if c.Category != 2 {
			return invalid("加班只能转为调休")
		}
		// The first active record fixes that date's cap even if settings change.
		total, actual := 0, 0
		for _, e := range l.Entries {
			if e.Employee == person.ID && !e.Void && e.Kind == "work" && e.Date == c.Date {
				standard = e.Standard
				total += e.Minutes
				actual += e.Actual
			}
		}
		if actual+c.Minutes > 1440 {
			return invalid("同一天的实际加班不能超过 24 小时")
		}
		credited = min(c.Minutes, standard-total)
	case "grant":
		if c.Category == 2 {
			return invalid("请通过加班记录获得调休")
		}
	case "leave":
		ids := c.Sources
		if len(ids) == 0 {
			for _, e := range l.Entries {
				if _, ok := active[e.ID]; ok && e.Kind != "leave" && e.Category == c.Category && e.Date <= c.Date && e.Minutes > used[e.ID] {
					ids = append(ids, e.ID)
				}
			}
		}
		left := c.Minutes
		seen := map[int]bool{}
		for _, id := range ids {
			e, ok := active[id]
			if !ok || seen[id] || e.Kind == "leave" || e.Category != c.Category || e.Date > c.Date || e.Minutes <= used[id] {
				return invalid("所选核销来源无效")
			}
			seen[id] = true
			take := min(left, e.Minutes-used[id])
			if take > 0 {
				links = append(links, Allocation{Source: id, Minutes: take})
				left -= take
			}
		}
		if left > 0 {
			return invalid(fmt.Sprintf("请假当日可用额度不足，还差 %d 小时 %d 分钟", left/60, left%60))
		}
	default:
		return invalid("未知操作")
	}
	result, err := tx.Exec("INSERT INTO entries(employee,category,date,kind,actual,minutes,standard,note) VALUES(?,?,?,?,?,?,?,?)", person.ID, c.Category, c.Date, c.Action, c.Minutes, credited, standard, strings.TrimSpace(c.Note))
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	for _, a := range links {
		if _, err = tx.Exec("INSERT INTO allocations VALUES(?,?,?)", id, a.Source, a.Minutes); err != nil {
			return err
		}
	}
	return nil
}
