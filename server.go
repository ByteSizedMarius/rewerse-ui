package main

import (
	"embed"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"sort"
	"strings"

	rewerse "github.com/ByteSizedMarius/rewerse-engineering/pkg"
)

//go:embed templates static
var content embed.FS

var funcMap = template.FuncMap{
	"lower": strings.ToLower,
}

var (
	layoutTmpl        = template.Must(template.New("layout.html").Funcs(funcMap).ParseFS(content, "templates/layout.html"))
	indexTmpl         = template.Must(template.Must(layoutTmpl.Clone()).ParseFS(content, "templates/index.html"))
	marketTmpl        = template.Must(template.Must(layoutTmpl.Clone()).ParseFS(content, "templates/market.html"))
	errorTmpl         = template.Must(template.Must(layoutTmpl.Clone()).ParseFS(content, "templates/error.html"))
	marketResultsTmpl = template.Must(template.New("").Funcs(funcMap).ParseFS(content, "templates/partials/market_results.html"))
)

type pageData struct {
	Title string
	Data  any
}

type marketPageData struct {
	Market    rewerse.MarketDetails
	Discounts rewerse.Discounts
}

func setupRoutes() *http.ServeMux {
	mux := http.NewServeMux()

	staticFS, err := fs.Sub(content, "static")
	if err != nil {
		log.Fatal(err)
	}
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServerFS(staticFS)))

	mux.HandleFunc("GET /{$}", handleIndex)
	mux.HandleFunc("GET /markets", handleMarketSearch)
	mux.HandleFunc("GET /market/{id}", handleMarket)

	return mux
}

func handleIndex(w http.ResponseWriter, r *http.Request) {
	render(w, indexTmpl, pageData{Title: "Angebote finden"})
}

func handleMarketSearch(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	if q == "" {
		w.WriteHeader(200)
		return
	}

	markets, err := rewerse.MarketSearch(q)
	if err != nil {
		log.Printf("market search error: %v", err)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		marketResultsTmpl.ExecuteTemplate(w, "market_results.html", nil)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	marketResultsTmpl.ExecuteTemplate(w, "market_results.html", markets)
}

func handleMarket(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	details, err := rewerse.GetMarketDetails(id)
	if err != nil {
		renderError(w, http.StatusNotFound, "Markt nicht gefunden.")
		return
	}

	discounts, err := rewerse.GetDiscounts(id)
	if err != nil {
		renderError(w, http.StatusBadGateway, "Angebote konnten nicht geladen werden.")
		return
	}

	grouped := discounts.GroupByProductCategory()
	sort.Slice(grouped.Categories, func(i, j int) bool {
		return grouped.Categories[i].Title < grouped.Categories[j].Title
	})

	render(w, marketTmpl, pageData{
		Title: details.Market.Name + " — Angebote",
		Data: marketPageData{
			Market:    details,
			Discounts: grouped,
		},
	})
}

func render(w http.ResponseWriter, tmpl *template.Template, data pageData) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.ExecuteTemplate(w, "layout", data); err != nil {
		log.Printf("template error: %v", err)
		http.Error(w, "Internal error", 500)
	}
}

func renderError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := errorTmpl.ExecuteTemplate(w, "layout", pageData{Title: "Fehler", Data: msg}); err != nil {
		log.Printf("error template error: %v", err)
		http.Error(w, msg, status)
	}
}
