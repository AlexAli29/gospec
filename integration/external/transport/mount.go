package transport

import "net/http"

func Mount(handler http.HandlerFunc, mux *http.ServeMux, method, path string) {
	mux.Handle(method+" "+path, wrap(handler))
}
func wrap(next http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { next(w, r) })
}
