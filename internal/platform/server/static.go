package server

import (
	"mime"
	"net/http"
	"path"
	"strings"
)

// staticMount es el montaje de /static/ que usan el router y sus pruebas. El prefijo se quita
// sin la barra final para que staticHandler vea rutas como «/widget/opencarrito.js»; con
// «/static/» quedaban sin barra inicial y las reglas de Cache-Control nunca coincidían.
func staticMount(dir string) http.Handler {
	return http.StripPrefix("/static", staticHandler(dir))
}

// staticHandler serves files from dir with pre-compressed brotli/gzip support
// and long-lived caching for Vite's content-hashed build assets.
func staticHandler(dir string) http.Handler {
	root := http.Dir(dir)
	plain := http.FileServer(root)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Vite build assets use content-hashed filenames — safe to cache forever.
		if strings.HasPrefix(r.URL.Path, "/build/assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		}
		if strings.HasPrefix(r.URL.Path, "/widget/") {
			w.Header().Set("Cache-Control", "public, max-age=300")
		}

		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			plain.ServeHTTP(w, r)
			return
		}

		accept := r.Header.Get("Accept-Encoding")
		clean := path.Clean("/" + r.URL.Path)

		type encoding struct{ ext, header string }
		var candidates []encoding
		if strings.Contains(accept, "br") {
			candidates = append(candidates, encoding{".br", "br"})
		}
		if strings.Contains(accept, "gzip") {
			candidates = append(candidates, encoding{".gz", "gzip"})
		}

		for _, c := range candidates {
			f, err := root.Open(clean + c.ext)
			if err != nil {
				continue
			}
			fi, err := f.Stat()
			if err != nil {
				f.Close()
				continue
			}

			ct := mime.TypeByExtension(path.Ext(clean))
			if ct == "" {
				ct = "application/octet-stream"
			}
			w.Header().Set("Content-Type", ct)
			w.Header().Set("Content-Encoding", c.header)
			w.Header().Set("Vary", "Accept-Encoding")
			http.ServeContent(w, r, "", fi.ModTime(), f)
			f.Close()
			return
		}

		plain.ServeHTTP(w, r)
	})
}
