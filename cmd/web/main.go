package main

import (
	"html/template"
	"log"
	"net/http"
	"path/filepath"
)

type App struct {
	templates map[string]*template.Template
}

func main() {
	// Parse base once
	basePath := filepath.Join("templates", "base.gohtml")
	baseTpl, err := template.ParseFiles(basePath)
	if err != nil {
		log.Fatalf("parsing base template: %v", err)
	}

	// Build per-page template sets so `{{ define "content" }}` can exist in each page safely
	pages := []string{"splash.gohtml", "home.gohtml"}
	tpls := make(map[string]*template.Template, len(pages))

	for _, page := range pages {
		t, err := baseTpl.Clone()
		if err != nil {
			log.Fatalf("cloning base template: %v", err)
		}

		pagePath := filepath.Join("templates", page)
		if _, err := t.ParseFiles(pagePath); err != nil {
			log.Fatalf("parsing page template %s: %v", page, err)
		}

		tpls[page] = t
	}

	app := &App{templates: tpls}

	mux := http.NewServeMux()

	// Static files
	fs := http.FileServer(http.Dir("public"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	mux.HandleFunc("/", app.splash)
	mux.HandleFunc("/home", app.home)

	addr := ":8666"
	log.Printf("darkplace web server listening on http://localhost%s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}

func (a *App) splash(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	a.render(w, "splash.gohtml", map[string]any{
		"Title": "Garth Merenghi's Darkplace (Unofficial)",
	})
}

func (a *App) home(w http.ResponseWriter, r *http.Request) {
	a.render(w, "home.gohtml", map[string]any{
		"Title": "Darkplace Archive",
	})
}

func (a *App) render(w http.ResponseWriter, page string, data any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	tpl, ok := a.templates[page]
	if !ok {
		http.Error(w, "Template not found (deeply evil).", http.StatusInternalServerError)
		log.Printf("missing template: %s", page)
		return
	}

	if err := tpl.ExecuteTemplate(w, page, data); err != nil {
		http.Error(w, "Something went wrong (possibly evil).", http.StatusInternalServerError)
		log.Printf("execute template %s: %v", page, err)
	}
}
