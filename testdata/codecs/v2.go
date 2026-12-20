//go:build go1.27

package codecs

import (
	jsonv2 "encoding/json/v2"
	"io"
	"net/http"
)

func additional(mux *http.ServeMux) {
	mux.HandleFunc("POST /jsonv2", jsonv2Handler)
}
func jsonv2Handler(w http.ResponseWriter, r *http.Request) {
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "read", 400)
		return
	}
	var data Input
	if err := jsonv2.Unmarshal(raw, &data); err != nil {
		http.Error(w, "decode", 400)
		return
	}
	encoded, err := jsonv2.Marshal(&data)
	if err != nil {
		http.Error(w, "encode", 500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(201)
	w.Write(encoded)
}

const v2Available = true
