package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"

	"example.org/gateway/api"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/emptypb"
)

type service struct {
	api.UnimplementedInventoryServer
}

func (service) CreateItem(ctx context.Context, r *api.Create) (*api.Item, error) {
	if r.Name == "" {
		return nil, status.Error(codes.InvalidArgument, "name required")
	}
	return &api.Item{Id: "42", Name: r.Name}, nil
}
func (service) ReadItem(ctx context.Context, r *api.Path) (*api.Item, error) {
	if r.Id != "42" {
		return nil, status.Error(codes.NotFound, "missing")
	}
	return &api.Item{Id: r.Id, Name: "alpha"}, nil
}
func (service) ListItems(ctx context.Context, r *api.Search) (*api.Page, error) {
	return &api.Page{Page: r.Page, Items: []*api.Item{{Id: "42", Name: "alpha"}}}, nil
}
func (service) ChangeItem(ctx context.Context, r *api.Change) (*api.Item, error) {
	if r.Body == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid patch")
	}
	name := "alpha"
	if r.Body.Name != nil {
		name = *r.Body.Name
	}
	return &api.Item{Id: r.Id, Name: name}, nil
}
func (service) RemoveItem(context.Context, *api.Path) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type Problem struct {
	Message string `json:"message"`
}
type Item struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
type Page struct {
	Page  string `json:"page"`
	Items []Item `json:"items"`
}

func project(_ context.Context, msg proto.Message) (any, error) {
	switch v := msg.(type) {
	case *api.Item:
		return Item{v.Id, v.Name}, nil
	case *api.Page:
		result := Page{Page: v.Page}
		for _, it := range v.Items {
			result.Items = append(result.Items, Item{it.Id, it.Name})
		}
		return result, nil
	}
	return msg, nil
}
func respond(ctx context.Context, w http.ResponseWriter, _ proto.Message) error {
	method, _ := runtime.RPCMethod(ctx)
	switch method {
	case api.Inventory_CreateItem_FullMethodName:
		w.WriteHeader(http.StatusCreated)
	case api.Inventory_RemoveItem_FullMethodName:
		w.WriteHeader(http.StatusNoContent)
	}
	return nil
}
func failure(_ context.Context, _ *runtime.ServeMux, _ runtime.Marshaler, w http.ResponseWriter, _ *http.Request, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(runtime.HTTPStatusFromCode(status.Code(err)))
	json.NewEncoder(w).Encode(Problem{Message: status.Convert(err).Message()})
}
func router() http.Handler {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	server := grpc.NewServer()
	api.RegisterInventoryServer(server, service{})
	go func() {
		if err := server.Serve(listener); err != nil {
			panic(err)
		}
	}()
	mux := runtime.NewServeMux(runtime.WithForwardResponseOption(respond), runtime.WithErrorHandler(failure), runtime.WithForwardResponseRewriter(project))
	err = api.RegisterInventoryHandlerFromEndpoint(context.Background(), mux, listener.Addr().String(), []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())})
	if err != nil {
		panic(err)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Route", r.Method+" "+r.RequestURI)
		mux.ServeHTTP(w, r)
	})
}
func main() {

	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	r := router()
	fmt.Println("http://" + l.Addr().String())
	if err = http.Serve(l, r); err != nil {
		panic(err)
	}
}
