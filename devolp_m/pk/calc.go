package main

import (
	"log"
	"math"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	historyFile = "history.txt"
	journalFile = "journal.log"
)

var rates = map[string]float64{
	"черновая": 145000,
	"чистовая": 210000,
}

var (
	mu      sync.Mutex
	history []string
	journal *log.Logger
)

type fields struct {
	employee, lot, area, finish string
}

func initCalc() {
	data, err := os.ReadFile(historyFile)
	if err == nil {
		for _, l := range strings.Split(string(data), "\n") {
			l = strings.TrimRight(l, "\r")
			if strings.TrimSpace(l) != "" {
				history = append(history, l)
			}
		}
	}
	jf, err := os.OpenFile(journalFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		jf = os.Stderr
	}
	journal = log.New(jf, "", 0)
}

func parseArea(s string) (float64, bool) {
	s = strings.TrimSpace(strings.ReplaceAll(s, ",", "."))
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) || v <= 0 {
		return 0, false
	}
	return v, true
}

func inputAccepted(f fields) bool {
	if strings.TrimSpace(f.lot) == "" {
		return false
	}
	if _, ok := parseArea(f.area); !ok {
		return false
	}
	_, ok := rates[strings.ToLower(strings.TrimSpace(f.finish))]
	return ok
}

func lineTotal(f fields) float64 {
	area, _ := parseArea(f.area)
	return rates[strings.ToLower(strings.TrimSpace(f.finish))] * area
}

func showResult(sum float64) string {
	return "Стоимость лота: " + strconv.FormatFloat(sum, 'f', -1, 64)
}

func showReject() string {
	return "Ввод не принят"
}

func buildLine(f fields, phrase string) string {

	if f.employee == "" {
		return strings.Join([]string{
			time.Now().Format("15:04"),
			strings.TrimSpace(f.lot),
			strings.TrimSpace(f.area),
			strings.TrimSpace(f.finish),
		}, ", ") + " — " + phrase
	}

	return strings.Join([]string{
		time.Now().Format("15:04"),
		strings.TrimSpace(f.employee),
		strings.TrimSpace(f.lot),
		strings.TrimSpace(f.area),
		strings.TrimSpace(f.finish),
	}, ", ") + " — " + phrase
}

func addHistory(line string) {
	mu.Lock()
	defer mu.Unlock()
	history = append(history, line)
	if fh, err := os.OpenFile(historyFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644); err == nil {
		fh.WriteString(line + "\n")
		fh.Close()
	}
}

// calculate: фраза для экрана и признак «ввод принят».
func calculate(f fields) (string, bool) {
	if !inputAccepted(f) {
		phrase := showReject()
		journal.Printf("[ERROR] %s", buildLine(f, phrase))
		return phrase, false
	}
	sum := lineTotal(f)
	phrase := showResult(sum)
	line := buildLine(f, phrase)
	addHistory(line)
	journal.Printf("[INFO] %s", line)
	return phrase, true
}

func historyLines() []string {
	mu.Lock()
	defer mu.Unlock()
	return append([]string(nil), history...)
}

func clearAll(employee string) {
	mu.Lock()
	history = nil
	os.WriteFile(historyFile, nil, 0644)
	mu.Unlock()
	journal.Printf("[INFO] %s, %s, История очищена", time.Now().Format("15:04"), strings.TrimSpace(employee))
}
