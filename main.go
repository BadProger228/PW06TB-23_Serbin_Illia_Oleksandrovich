package main

import (
	"fmt"
	"html/template"
	"log"
	"math"
	"net/http"
	"strconv"
)

type Result struct {
	Text string
}

type EP struct {
	n  int
	Pn float64
	kv float64
	tg float64
}

func main() {

	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/calculate", calculateHandler)

	log.Println("Server running http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func render(w http.ResponseWriter, data any) {

	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	tmpl.Execute(w, data)
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	render(w, nil)
}

func calculateHandler(w http.ResponseWriter, r *http.Request) {

	PnGrinder, _ := strconv.ParseFloat(r.FormValue("pnGrinder"), 64)
	kvPolish, _ := strconv.ParseFloat(r.FormValue("kvPolish"), 64)
	tgSaw, _ := strconv.ParseFloat(r.FormValue("tgSaw"), 64)

	res := calc(PnGrinder, kvPolish, tgSaw)

	text := fmt.Sprintf(
		`Результати розрахунку:

Активне навантаження Pp: %.2f кВт
Реактивне навантаження Qp: %.2f квар
Повна потужність Sp: %.2f кВА
Струм Ip: %.2f А`,
		res.Pp, res.Qp, res.Sp, res.Ip)

	render(w, Result{Text: text})
}

type CalcResult struct {
	Pp float64
	Qp float64
	Sp float64
	Ip float64
}

func calc(pnGrinder float64, kvPolish float64, tgSaw float64) CalcResult {

	epList := []EP{
		{4, pnGrinder, 0.15, 1.33},
		{2, 14.0, 0.12, 1.00},
		{4, 42.0, 0.15, 1.33},
		{1, 36.0, 0.30, tgSaw},
		{1, 20.0, 0.50, 0.75},
		{1, 40.0, kvPolish, 1.00},
		{2, 32.0, 0.20, 1.00},
		{1, 20.0, 0.65, 0.75},
	}

	U := 0.38

	var sum_nP float64
	var sum_nPk float64
	var sum_nPk_tg float64
	var sum_nP2 float64

	for _, ep := range epList {

		nPn := float64(ep.n) * ep.Pn

		sum_nP += nPn
		sum_nPk += nPn * ep.kv
		sum_nPk_tg += nPn * ep.kv * ep.tg
		sum_nP2 += math.Pow(nPn, 2)
	}

	Kv := sum_nPk / sum_nP
	ne := (sum_nP * sum_nP) / sum_nP2
	_ = ne

	Kp := 1.25

	Pp := Kp * Kv * sum_nP
	Qp := Kp * Kv * sum_nP * (sum_nPk_tg / sum_nPk)
	Sp := math.Sqrt(Pp*Pp + Qp*Qp)
	Ip := Sp / (math.Sqrt(3) * U)

	return CalcResult{Pp, Qp, Sp, Ip}
}
