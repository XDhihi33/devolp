package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

//go:embed index.html
var page []byte

const historyFile = "history.txt"
const journalFile = "journal.log"

var mu sync.Mutex

type state struct {
	Version string   `json:"version"`
	History []string `json:"history"`
	Message string   `json:"message"`
}

func readLines(name string) []string {
	b, err := os.ReadFile(name)
	if err != nil {
		return []string{}
	}
	s := strings.TrimSpace(strings.ReplaceAll(string(b), "\r\n", "\n"))
	if s == "" {
		return []string{}
	}
	return strings.Split(s, "\n")
}

func appendLine(name, line string) {
	f, err := os.OpenFile(name, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return
	}
	defer f.Close()
	f.WriteString(line + "\n")
}

func version() string {
	b, err := os.ReadFile("VERSION")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func writeState(w http.ResponseWriter, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(state{version(), readLines(historyFile), msg})
}

func handleCalc(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	emp := strings.TrimSpace(r.FormValue("emp"))
	lot := strings.TrimSpace(r.FormValue("lot"))
	area := strings.TrimSpace(r.FormValue("area"))
	fin := strings.ToLower(strings.TrimSpace(r.FormValue("fin")))
	mu.Lock()
	defer mu.Unlock()
	stamp := time.Now().Format("2006-01-02 15:04:05")
	cost, ok := calculate(lot, area, fin)
	if !ok {
		appendLine(journalFile, "[ERROR] "+stamp+" Ввод не принят")
		writeState(w, "Ввод не принят")
		return
	}
	phrase := fmt.Sprintf("Стоимость лота: %d", cost)
	if emp == "" {
		emp = "—"
	}
	line := fmt.Sprintf("%s %s %s, %s, %s — %s", time.Now().Format("15:04:05"), emp, lot, area, fin, phrase)
	appendLine(historyFile, line)
	appendLine(journalFile, "[INFO] "+stamp+" "+lot+", "+area+", "+fin)
	writeState(w, phrase)
}

func handleClear(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	os.WriteFile(historyFile, []byte(""), 0644)
	writeState(w, "История пуста")
}

func handleReceive(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	h := strings.TrimSpace(r.FormValue("history"))
	j := strings.TrimSpace(r.FormValue("journal"))
	mu.Lock()
	defer mu.Unlock()
	if h != "" {
		h += "\n"
	}
	if j != "" {
		j += "\n"
	}
	os.WriteFile(historyFile, []byte(h), 0644)
	os.WriteFile(journalFile, []byte(j), 0644)
	writeState(w, "Приём закончен")
}

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(page)
	})
	http.HandleFunc("/api/state", func(w http.ResponseWriter, r *http.Request) {
		writeState(w, "")
	})
	http.HandleFunc("/api/calc", handleCalc)
	http.HandleFunc("/api/clear", handleClear)
	http.HandleFunc("/api/receive", handleReceive)
	http.HandleFunc("/icon.png", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "icon.png")
	})
	http.HandleFunc("/manifest.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Write([]byte(`{"name":"Девелопер «Квартал»","short_name":"Квартал","start_url":"/","display":"standalone","icons":[{"src":"/icon.png","sizes":"512x512","type":"image/png"}]}`))
	})
	http.HandleFunc("/jsQR.js", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "jsQR.js")
	})
	http.HandleFunc("/journal", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		b, _ := os.ReadFile(journalFile)
		w.Write(b)
	})
	fmt.Println("Телефонная версия: http://localhost:8081")
	http.ListenAndServe("0.0.0.0:8081", nil)
}
