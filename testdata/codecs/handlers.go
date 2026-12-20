package codecs

import (
	json "encoding/json"
	xml "encoding/xml"
	"example.org/codecs/easy"
	sonic "github.com/bytedance/sonic"
	fastjson "github.com/goccy/go-json"
	yaml "github.com/goccy/go-yaml"
	jsoniter "github.com/json-iterator/go"
	easyjson "github.com/mailru/easyjson"
	msgpack "github.com/vmihailenco/msgpack/v5"
	protojson "google.golang.org/protobuf/encoding/protojson"
	proto "google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/wrapperspb"
	"io"
	"net/http"
)

type Input struct {
	ID string `json:"id" xml:"id" yaml:"id" msgpack:"id"`
}

func Server() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /json", jsonHandler)
	mux.HandleFunc("POST /jsoniter", jsoniterHandler)
	mux.HandleFunc("POST /sonic", sonicHandler)
	mux.HandleFunc("POST /fastjson", fastjsonHandler)
	mux.HandleFunc("POST /easyjson", easyjsonHandler)
	mux.HandleFunc("POST /yaml", yamlHandler)
	mux.HandleFunc("POST /xml", xmlHandler)
	mux.HandleFunc("POST /msgpack", msgpackHandler)
	mux.HandleFunc("POST /proto", protoHandler)
	mux.HandleFunc("POST /protojson", protojsonHandler)
	additional(mux)
	return mux
}
func jsonHandler(w http.ResponseWriter, r *http.Request) {
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "read", 400)
		return
	}
	var data Input
	if err := json.Unmarshal(raw, &data); err != nil {
		http.Error(w, "decode", 400)
		return
	}
	encoded, err := json.Marshal(&data)
	if err != nil {
		http.Error(w, "encode", 500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(201)
	w.Write(encoded)
}
func jsoniterHandler(w http.ResponseWriter, r *http.Request) {
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "read", 400)
		return
	}
	var data Input
	if err := jsoniter.Unmarshal(raw, &data); err != nil {
		http.Error(w, "decode", 400)
		return
	}
	encoded, err := jsoniter.Marshal(&data)
	if err != nil {
		http.Error(w, "encode", 500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(201)
	w.Write(encoded)
}
func sonicHandler(w http.ResponseWriter, r *http.Request) {
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "read", 400)
		return
	}
	var data Input
	if err := sonic.Unmarshal(raw, &data); err != nil {
		http.Error(w, "decode", 400)
		return
	}
	encoded, err := sonic.Marshal(&data)
	if err != nil {
		http.Error(w, "encode", 500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(201)
	w.Write(encoded)
}
func fastjsonHandler(w http.ResponseWriter, r *http.Request) {
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "read", 400)
		return
	}
	var data Input
	if err := fastjson.Unmarshal(raw, &data); err != nil {
		http.Error(w, "decode", 400)
		return
	}
	encoded, err := fastjson.Marshal(&data)
	if err != nil {
		http.Error(w, "encode", 500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(201)
	w.Write(encoded)
}
func easyjsonHandler(w http.ResponseWriter, r *http.Request) {
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "read", 400)
		return
	}
	var data easy.Request
	if err := easyjson.Unmarshal(raw, &data); err != nil {
		http.Error(w, "decode", 400)
		return
	}
	encoded, err := easyjson.Marshal(&data)
	if err != nil {
		http.Error(w, "encode", 500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(201)
	w.Write(encoded)
}
func yamlHandler(w http.ResponseWriter, r *http.Request) {
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "read", 400)
		return
	}
	var data Input
	if err := yaml.Unmarshal(raw, &data); err != nil {
		http.Error(w, "decode", 400)
		return
	}
	encoded, err := yaml.Marshal(&data)
	if err != nil {
		http.Error(w, "encode", 500)
		return
	}
	w.Header().Set("Content-Type", "application/yaml")
	w.WriteHeader(201)
	w.Write(encoded)
}
func xmlHandler(w http.ResponseWriter, r *http.Request) {
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "read", 400)
		return
	}
	var data Input
	if err := xml.Unmarshal(raw, &data); err != nil {
		http.Error(w, "decode", 400)
		return
	}
	encoded, err := xml.Marshal(&data)
	if err != nil {
		http.Error(w, "encode", 500)
		return
	}
	w.Header().Set("Content-Type", "application/xml")
	w.WriteHeader(201)
	w.Write(encoded)
}
func msgpackHandler(w http.ResponseWriter, r *http.Request) {
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "read", 400)
		return
	}
	var data Input
	if err := msgpack.Unmarshal(raw, &data); err != nil {
		http.Error(w, "decode", 400)
		return
	}
	encoded, err := msgpack.Marshal(&data)
	if err != nil {
		http.Error(w, "encode", 500)
		return
	}
	w.Header().Set("Content-Type", "application/msgpack")
	w.WriteHeader(201)
	w.Write(encoded)
}
func protoHandler(w http.ResponseWriter, r *http.Request) {
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "read", 400)
		return
	}
	var data wrapperspb.StringValue
	if err := proto.Unmarshal(raw, &data); err != nil {
		http.Error(w, "decode", 400)
		return
	}
	encoded, err := proto.Marshal(&data)
	if err != nil {
		http.Error(w, "encode", 500)
		return
	}
	w.Header().Set("Content-Type", "application/protobuf")
	w.WriteHeader(201)
	w.Write(encoded)
}
func protojsonHandler(w http.ResponseWriter, r *http.Request) {
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "read", 400)
		return
	}
	var data wrapperspb.StringValue
	if err := protojson.Unmarshal(raw, &data); err != nil {
		http.Error(w, "decode", 400)
		return
	}
	encoded, err := protojson.Marshal(&data)
	if err != nil {
		http.Error(w, "encode", 500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(201)
	w.Write(encoded)
}
