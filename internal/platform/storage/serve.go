package storage

import (
	"net/http"
)

// ServeHTTP streams a stored object with cache-friendly headers.
func ServeHTTP(w http.ResponseWriter, r *http.Request, name string, obj *StoredObject) {
	if obj == nil || obj.Reader == nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	if obj.Info.ContentType != "" {
		w.Header().Set("Content-Type", obj.Info.ContentType)
	}
	w.Header().Set("Cache-Control", "private, max-age=300")
	http.ServeContent(w, r, name, modTimeOrNow(obj.Info.ModTime), obj.Reader)
}
