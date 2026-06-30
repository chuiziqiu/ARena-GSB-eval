package handler

import (
	"html/template"
	"io/fs"
	"net/http"
)

var (
	templatesFS fs.FS
	staticFS    fs.FS
)

func SetEmbedFS(templates, static fs.FS) {
	templatesFS = templates
	staticFS = static
}

// HandlePage renders a page template.
func HandlePage(page string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tmpl, err := template.ParseFS(templatesFS,
			"layout.html",
			page+".html",
		)
		if err != nil {
			http.Error(w, "template error: "+err.Error(), http.StatusInternalServerError)
			return
		}

		data := map[string]interface{}{
			"Page": page,
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := tmpl.ExecuteTemplate(w, "layout", data); err != nil {
			http.Error(w, "render error: "+err.Error(), http.StatusInternalServerError)
		}
	}
}

// HandleStatic serves static files from the embedded filesystem.
func HandleStatic() http.Handler {
	return http.StripPrefix("/static/", http.FileServer(http.FS(staticFS)))
}
