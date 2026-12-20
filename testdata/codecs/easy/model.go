package easy

//go:generate go run github.com/mailru/easyjson/easyjson@v0.9.2 -all model.go

type Request struct {
	ID string `json:"id"`
}
