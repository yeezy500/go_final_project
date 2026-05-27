package handlers

import (
	"net/http"
	"path/filepath"
)

const webDir = "web"

// обработка для корневого пути
func IndexHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	http.ServeFile(w, r, filepath.Join(webDir, "index.html"))
}

// обработка для остальных файлов из поддиректории web
func StaticHandler() http.Handler {
	return http.FileServer(http.Dir(webDir))
}
