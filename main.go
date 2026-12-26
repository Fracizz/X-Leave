package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"flag"
	"io"
	"log"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

func routes(db *sql.DB, web string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/ledger", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		var c *Command
		switch r.Method {
		case "POST":
			typ, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
			dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 65536))
			dec.DisallowUnknownFields()
			c = &Command{}
			if typ != "application/json" || dec.Decode(c) != nil || dec.Decode(new(any)) != io.EOF {
				http.Error(w, "请检查输入格式", 400)
				return
			}
		case "GET":
		default:
			http.Error(w, "请求方法不支持", 405)
			return
		}
		l, err := transact(db, c)
		if err != nil {
			var msg invalid
			if errors.As(err, &msg) {
				http.Error(w, msg.Error(), 422)
				return
			}
			log.Print(err)
			http.Error(w, "账本读写失败，请稍后重试", 500)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(l)
	})
	mux.HandleFunc("GET /api/backup", func(w http.ResponseWriter, r *http.Request) {
		dir, err := os.MkdirTemp("", "x-leave-")
		if err != nil {
			http.Error(w, "无法创建临时目录", 500)
			return
		}
		defer os.RemoveAll(dir)
		path := filepath.Join(dir, "backup.db")
		if _, err := db.Exec("VACUUM INTO ?", path); err != nil {
			log.Print(err)
			http.Error(w, "备份失败", 500)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Disposition", "attachment; filename=X-Leave-"+time.Now().Format("20060102-150405")+".db")
		http.ServeFile(w, r, path)
	})
	mux.Handle("/", http.FileServer(http.Dir(web)))
	return http.NewCrossOriginProtection().Handler(mux)
}
func main() {
	addr := flag.String("addr", "127.0.0.1:8068", "HTTP address")
	path := flag.String("db", "data/leave.db", "SQLite path")
	web := flag.String("web", "web/dist", "frontend build")
	flag.Parse()
	if err := os.MkdirAll(filepath.Dir(*path), 0755); err != nil {
		log.Fatal(err)
	}
	db, err := openDB(*path)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	log.Printf("X-Leave http://%s  %s", *addr, *path)
	s := http.Server{Addr: *addr, Handler: routes(db, *web), ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(s.ListenAndServe())
}
