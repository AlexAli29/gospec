package main

import (
	"database/sql"
	"encoding/json"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"time"

	"example.org/storage/data"
	gofrs "github.com/gofrs/uuid/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/shopspring/decimal"
	"go.uber.org/fx"
)

type Money struct{ Value decimal.Decimal }

func (m Money) MarshalJSON() ([]byte, error) { return json.Marshal(m.Value.StringFixed(2)) }

type Optional struct {
	Value string
	Valid bool
}

func (o Optional) MarshalJSON() ([]byte, error) {
	if !o.Valid {
		return []byte("null"), nil
	}
	return json.Marshal(o.Value)
}

type InvoiceSummary struct {
	Invoice   data.Invoice    `json:"invoice"`
	Discount  sql.NullString  `json:"discount"`
	Balance   pgtype.Int8     `json:"balance"`
	GUID      uuid.UUID       `json:"guid"`
	Alternate gofrs.UUID      `json:"alternate"`
	Amount    decimal.Decimal `json:"amount"`
	Price     Money           `json:"price"`
	Flag      Optional        `json:"flag"`
	Time      time.Time       `json:"time"`
	Delay     time.Duration   `json:"delay"`
	Link      url.URL         `json:"link"`
	Address   netip.Addr      `json:"address"`
	Raw       json.RawMessage `json:"raw"`
	Bytes     []byte          `json:"bytes"`
	Large     uint64          `json:"large,string"`
	Signed    int64           `json:"signed,string"`
}
type Controller struct{ value InvoiceSummary }

func newController() *Controller {
	amt := decimal.RequireFromString("9007199254740993.75")
	id := "f25a811b-8f63-4079-b65a-a45e9d559edd"
	return &Controller{value: InvoiceSummary{
		Invoice: data.Invoice{ID: 9, Customer: "Ada"},
		GUID:    uuid.MustParse(id), Alternate: gofrs.Must(gofrs.FromString(id)),
		Amount: amt, Price: Money{amt},
		Time: time.Date(2024, 2, 29, 23, 59, 0, 0, time.FixedZone("east", 3*3600)), Delay: time.Second,
		Link: url.URL{Scheme: "https", Host: "example.org"}, Address: netip.MustParseAddr("2001:db8::1"),
		Raw: json.RawMessage(`{"ready":true}`), Bytes: []byte{0, 1, 255},
		Large: 18446744073709551615, Signed: -9007199254740993,
	}}
}
func (c *Controller) read(w http.ResponseWriter, r *http.Request) {
	data := c.value
	if r.URL.Query().Get("valid") == "1" {
		data.Invoice.Note = pgtype.Text{String: "note", Valid: true}
		data.Discount = sql.NullString{String: "rate", Valid: true}
		data.Balance = pgtype.Int8{Int64: 7, Valid: true}
		data.Flag = Optional{Value: "ok", Valid: true}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}
func register(m *http.ServeMux, c *Controller) { m.HandleFunc("GET /fx", c.read) }
func router() *http.ServeMux {
	m := http.NewServeMux()
	wired := buildController()
	m.HandleFunc("GET /wire", wired.read)
	app := fx.New(fx.NopLogger, fx.Supply(m), fx.Provide(newController), fx.Invoke(register))
	if err := app.Err(); err != nil {
		panic(err)
	}
	return m
}
func main() {
	mux := router()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	if err = http.Serve(l, mux); err != nil {
		panic(err)
	}
}
