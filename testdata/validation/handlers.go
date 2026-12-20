package validation

import (
	"encoding/json"
	"net/http"
	"strings"

	ozzo "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/go-playground/form/v4"
	"github.com/go-playground/validator/v10"
	"github.com/gorilla/schema"
)

type Search struct {
	Page   int      `json:"page" schema:"page,required" form:"page" validate:"required,min=1"`
	Labels []string `json:"labels" schema:"label" form:"label"`
}
type Booking struct {
	Code  string `json:"code" validate:"required,upper"`
	Start int    `json:"start" validate:"min=0"`
	End   int    `json:"end" validate:"min=1"`
}

func bindSchema(w http.ResponseWriter, r *http.Request) {
	var q Search
	if err := schema.NewDecoder().Decode(&q, r.URL.Query()); err != nil {
		http.Error(w, "invalid page", 400)
		return
	}
	if err := ozzo.ValidateStruct(&q, ozzo.Field(&q.Page, ozzo.Required, ozzo.Min(1))); err != nil {
		http.Error(w, "page out of range", 400)
		return
	}
	json.NewEncoder(w).Encode(q)
}
func bindForm(w http.ResponseWriter, r *http.Request) {
	var q Search
	if err := form.NewDecoder().Decode(&q, r.URL.Query()); err != nil {
		http.Error(w, "invalid page", 400)
		return
	}
	if err := validator.New().Struct(q); err != nil {
		http.Error(w, "missing page", 400)
		return
	}
	json.NewEncoder(w).Encode(q)
}
func book(w http.ResponseWriter, r *http.Request) {
	var b Booking
	if json.NewDecoder(r.Body).Decode(&b) != nil {
		http.Error(w, "invalid", 400)
		return
	}
	v := validator.New()
	if err := v.RegisterValidation("upper", func(fl validator.FieldLevel) bool {
		code := fl.Field().String()
		return code == strings.ToUpper(code)
	}); err != nil {
		panic(err)
	}
	v.RegisterStructValidation(func(sl validator.StructLevel) {
		b := sl.Current().Interface().(Booking)
		if b.Start >= b.End {
			sl.ReportError(b.End, "end", "End", "afterStart", "")
		}
	}, Booking{})
	if v.Struct(b) != nil {
		http.Error(w, "validation failed", http.StatusUnprocessableEntity)
		return
	}
	json.NewEncoder(w).Encode(b)
}
func Server() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /schema", bindSchema)
	mux.HandleFunc("GET /form", bindForm)
	mux.HandleFunc("POST /booking", book)
	return mux
}
