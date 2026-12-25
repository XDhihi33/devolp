package main

import (
	"fmt"
	"html/template"
	"net/http"
	"os/user"
	"strings"
)

type page struct {
	Employee, Lot, Area, Finish, Result string
	History                             []string
}

var tpl = template.Must(template.New("p").Parse(`<!DOCTYPE html><img src="/icon.png" width="56" height="56" alt="Девелопер «Квартал»">
<html lang="ru"><head><link rel="icon" href="/icon.png"><meta charset="utf-8"><title>Девелопер «Квартал»</title>
<style>body{font-family:sans-serif;max-width:520px;margin:40px auto}
label{display:block;margin-top:12px}input{width:100%;padding:6px;box-sizing:border-box}
button{margin-top:16px;margin-right:8px;padding:8px 16px}.r{margin-top:20px;font-size:1.2em}
.h div{margin-top:6px}</style></head>
<body>
<h2>Стоимость лота</h2>
<form method="POST" action="/">
<label>Сотрудник <input name="employee" value="{{.Employee}}"></label>
<label>Лот <input name="lot" value="{{.Lot}}"></label>
<label>Площадь <input name="area" value="{{.Area}}"></label>
<label>Отделка <input name="finish" value="{{.Finish}}"></label>
<button type="submit" name="action" value="calc">Рассчитать</button>
<button type="submit" name="action" value="clear">Очистить</button>
<button type="button" onclick="window.open('/transfer')">Передать на телефон</button>
</form>
{{if .Result}}<div class="r">{{.Result}}</div>{{end}}
<h3>История</h3>
<div class="h">{{if .History}}{{range .History}}<div>{{.}}</div>{{end}}{{else}}<div>История пуста</div>{{end}}</div>
</body></html>`))

func render(w http.ResponseWriter, p *page) {
	p.History = historyLines()
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	tpl.Execute(w, p)
}

func currentUser() string {
	u, err := user.Current()
	if err != nil {
		return ""
	}
	name := u.Username
	if i := strings.LastIndex(name, "\\"); i >= 0 {
		name = name[i+1:]
	}
	return name
}

func start(p *page) {
	p.Result = ""
}

func readFields(r *http.Request, p *page) fields {
	r.ParseForm()
	p.Employee = r.FormValue("employee")
	p.Lot = r.FormValue("lot")
	p.Area = r.FormValue("area")
	p.Finish = r.FormValue("finish")
	return fields{p.Employee, p.Lot, p.Area, p.Finish}
}

func stopReject(w http.ResponseWriter, p *page) {
	render(w, p)
}

func stop(w http.ResponseWriter, p *page) {
	render(w, p)
}

func handler(w http.ResponseWriter, r *http.Request) {
	p := &page{}
	if r.Method != http.MethodPost {
		p.Employee = currentUser()
		render(w, p)
		return
	}
	if r.FormValue("action") == "clear" {
		p.Employee = r.FormValue("employee")
		clearAll(p.Employee)
		render(w, p)
		return
	}
	start(p)
	f := readFields(r, p)
	phrase, ok := calculate(f)
	p.Result = phrase
	if !ok {
		stopReject(w, p)
		return
	}
	stop(w, p)
}

func main() {
	initCalc()
	http.HandleFunc("/icon.png", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "icon.png")
	})
	http.HandleFunc("/", handler)
	fmt.Println("Девелопер «Квартал»")
	fmt.Println("Откройте в браузере: http://localhost:8080")
	registerTransfer()
	if err := http.ListenAndServe("localhost:8080", nil); err != nil {
		fmt.Println(err)
	}
}
