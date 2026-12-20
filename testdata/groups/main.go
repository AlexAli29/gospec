package groups

import (
	"encoding/json"
	"net/http"
)

type Store struct {
	StoreID string `json:"storeId"`
}
type Product struct {
	ID string `json:"id"`
}
type ProductGroup struct {
	Store
	ID       string         `json:"id"`
	ParentID *string        `json:"parentId"`
	Note     *string        `json:"note,omitempty"`
	Children []ProductGroup `json:"children"`
	Enabled  bool           `json:"enabled,omitempty"`
	Products []Product      `json:"products,omitempty"`
}
type Required struct {
	ID string `json:"id" binding:"required"`
}

func Save(w http.ResponseWriter, r *http.Request) {
	var body ProductGroup
	if json.NewDecoder(r.Body).Decode(&body) != nil {
		http.Error(w, "invalid", 400)
		return
	}
	json.NewEncoder(w).Encode(ProductGroup{Children: []ProductGroup{}})
}
func Broken(w http.ResponseWriter, r *http.Request) { json.NewEncoder(w).Encode(ProductGroup{}) }
func Routes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /groups", Save)
	mux.HandleFunc("GET /broken", Broken)
	return mux
}
