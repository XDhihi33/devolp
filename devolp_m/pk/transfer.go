package main

import (
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/skip2/go-qrcode"
)

type trFrame struct {
	code    string
	caption string
}

func trLines(name string) []string {
	b, err := os.ReadFile(name)
	if err != nil {
		return nil
	}
	s := strings.TrimSpace(strings.ReplaceAll(string(b), "\r\n", "\n"))
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}

func trFrames() []trFrame {
	var lines []string
	for _, l := range trLines("history.txt") {
		lines = append(lines, "H|"+l)
	}
	for _, l := range trLines("journal.log") {
		lines = append(lines, "J|"+l)
	}
	n := len(lines)
	frames := []trFrame{{fmt.Sprintf("KV|BEGIN|%d", n), "Начало"}}
	for i, l := range lines {
		frames = append(frames, trFrame{
			fmt.Sprintf("KV|PART|%d|%d|%s", i+1, n, l),
			fmt.Sprintf("Кусок %d из %d", i+1, n),
		})
	}
	frames = append(frames, trFrame{fmt.Sprintf("KV|END|%d", n), "Конец"})
	return frames
}

const trPage = `<!DOCTYPE html>
<html lang="ru"><head><meta charset="utf-8"><title>Передача на телефон</title>
<style>body{font-family:Arial,sans-serif;text-align:center}img{width:320px;height:320px}#cap{font-size:24px;margin:12px}</style>
</head><body>
<h1>Передача на телефон</h1>
<img id="qr" alt="QR-код">
<div id="cap"></div>
<button id="stop">Остановить</button>
<script>
var caps=[],i=0,timer=null;
function show(){
document.getElementById("qr").src="/transfer/qr?i="+i+"&t="+Date.now();
document.getElementById("cap").textContent=caps[i];
i=(i+1)%caps.length;}
fetch("/transfer/frames").then(function(r){return r.json()}).then(function(c){
caps=c;show();timer=setInterval(show,2000);});
document.getElementById("stop").onclick=function(){clearInterval(timer);
document.getElementById("cap").textContent="Передача остановлена";};
</script></body></html>`

func registerTransfer() {
	http.HandleFunc("/transfer", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(trPage))
	})
	http.HandleFunc("/transfer/frames", func(w http.ResponseWriter, r *http.Request) {
		var parts []string
		for _, f := range trFrames() {
			parts = append(parts, strconv.Quote(f.caption))
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Write([]byte("[" + strings.Join(parts, ",") + "]"))
	})
	http.HandleFunc("/transfer/qr", func(w http.ResponseWriter, r *http.Request) {
		frames := trFrames()
		i, err := strconv.Atoi(r.URL.Query().Get("i"))
		if err != nil || i < 0 || i >= len(frames) {
			http.Error(w, "нет такого кадра", http.StatusNotFound)
			return
		}
		png, err := qrcode.Encode(frames[i].code, qrcode.Medium, 320)
		if err != nil {
			http.Error(w, "ошибка кода", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		w.Write(png)
	})
}
