package clients_test

import (
	"bufio"
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"example.org/clients/oapi"
	"example.org/clients/ogen"
)

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

func TestConsumers(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	server := exec.CommandContext(ctx, os.Getenv("SERVER"))
	out := must(server.StdoutPipe())
	server.Stderr = os.Stderr
	if err := server.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { cancel(); _ = server.Wait() }()
	addr := strings.TrimSpace(must(bufio.NewReader(out).ReadString('\n')))
	if !strings.HasPrefix(addr, "http://127.0.0.1:") {
		t.Fatal(addr)
	}
	t.Run("oapi-codegen", func(t *testing.T) {
		client := must(oapi.NewClientWithResponses(addr))
		created := must(client.PostApiV1ItemsWithResponse(ctx, oapi.Create{Name: "oak"}))
		if created.StatusCode() != 201 || created.JSON201.Name != "oak" || created.JSON201.Id != "42" {
			t.Fatal(created)
		}
		bad := must(client.PostApiV1ItemsWithResponse(ctx, oapi.Create{}))
		if bad.StatusCode() != 400 || bad.JSON400.Message != "name required" {
			t.Fatal(bad)
		}
		found := must(client.GetApiV1ItemsIdWithResponse(ctx, "42"))
		if found.StatusCode() != 200 || found.JSON200.Name != "alpha" {
			t.Fatal(found)
		}
		missing := must(client.GetApiV1ItemsIdWithResponse(ctx, "other"))
		if missing.StatusCode() != 404 || missing.JSON404.Message != "missing" {
			t.Fatal(missing)
		}
		page := "2"
		list := must(client.GetApiV1ItemsWithResponse(ctx, &oapi.GetApiV1ItemsParams{Page: &page}))
		if list.StatusCode() != 200 || list.JSON200.Page != page || (*list.JSON200.Items)[0].Id != "42" || list.HTTPResponse.Header.Get("X-Route") != "GET /api/v1/items?page=2" {
			t.Fatal(list)
		}
		name := "lime"
		change := must(client.PatchApiV1ItemsIdWithResponse(ctx, "42", oapi.Patch{Name: &name}))
		if change.StatusCode() != 200 || change.JSON200.Name != name {
			t.Fatal(change)
		}
		del := must(client.DeleteApiV1ItemsIdWithResponse(ctx, "42"))
		if del.StatusCode() != 204 || len(del.Body) != 0 {
			t.Fatal(del)
		}
	})
	t.Run("ogen", func(t *testing.T) {
		client := must(ogen.NewClient(addr))
		created := must(client.PostApiV1Items(ctx, &ogen.Create{Name: "oak"})).(*ogen.ItemHeaders)
		if created.Response.Name != "oak" || created.Response.ID != "42" {
			t.Fatal(created)
		}
		bad := must(client.PostApiV1Items(ctx, &ogen.Create{})).(*ogen.ProblemHeaders)
		if bad.Response.Message != "name required" {
			t.Fatal(bad)
		}
		found := must(client.GetApiV1ItemsId(ctx, ogen.GetApiV1ItemsIdParams{ID: "42"})).(*ogen.ItemHeaders)
		if found.Response.Name != "alpha" {
			t.Fatal(found)
		}
		missing := must(client.GetApiV1ItemsId(ctx, ogen.GetApiV1ItemsIdParams{ID: "other"})).(*ogen.ProblemHeaders)
		if missing.Response.Message != "missing" {
			t.Fatal(missing)
		}
		list := must(client.GetApiV1Items(ctx, ogen.GetApiV1ItemsParams{Page: ogen.NewOptString("2")}))
		if list.Response.Page != "2" || list.Response.Items[0].ID != "42" || list.XRoute.Or("") != "GET /api/v1/items?page=2" {
			t.Fatal(list)
		}
		change := must(client.PatchApiV1ItemsId(ctx, &ogen.Patch{Name: ogen.NewOptNilString("lime")}, ogen.PatchApiV1ItemsIdParams{ID: "42"})).(*ogen.ItemHeaders)
		if change.Response.Name != "lime" {
			t.Fatal(change)
		}
		del := must(client.DeleteApiV1ItemsId(ctx, ogen.DeleteApiV1ItemsIdParams{ID: "42"}))
		if del.XRoute.Or("") != "DELETE /api/v1/items/42" {
			t.Fatal(del)
		}
	})
}
