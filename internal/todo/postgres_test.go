package todo

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestPostgresCRUD(t *testing.T) {
	dsn := os.Getenv("TODO_TEST_DB_DSN")
	if dsn == "" {
		t.Skip("TODO_TEST_DB_DSN is not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	admin, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal("could not configure test database")
	}
	defer admin.Close()
	schema := fmt.Sprintf("todo_test_%d", time.Now().UnixNano())
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatalf("create test schema: %v", err)
	}
	defer func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := admin.Exec(cleanupCtx, "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Errorf("drop test schema: %v", err)
		}
	}()
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal("could not configure test pool")
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal("could not create test pool")
	}
	defer pool.Close()
	migration, err := os.ReadFile("../../migrations/0001_init.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, string(migration)); err != nil {
		t.Fatalf("migration: %v", err)
	}

	mux := http.NewServeMux()
	NewHandler(NewService(NewRepository(pool))).RegisterRoutes(mux)
	request := func(method, path, body string, status int) string {
		t.Helper()
		rec := serveRequest(mux, method, path, body)
		if rec.Code != status {
			t.Fatalf("%s %s: got %d, want %d; body %s", method, path, rec.Code, status, rec.Body.String())
		}
		return rec.Body.String()
	}
	decode := func(body string) Todo {
		t.Helper()
		var actual Todo
		if err := json.Unmarshal([]byte(body), &actual); err != nil {
			t.Fatal(err)
		}
		return actual
	}

	if actual := request("GET", "/todos", "", 200); strings.TrimSpace(actual) != "[]" {
		t.Fatalf("empty list: %q", actual)
	}
	created := decode(request("POST", "/todos", `{"title":"hello", "description":"text"}`, 201))
	if created.ID <= 0 || created.Title != "hello" || created.Description != "text" || created.IsDone || created.CreatedAt.IsZero() {
		t.Fatalf("created: %+v", created)
	}
	path := "/todos/" + strconv.Itoa(created.ID)
	if actual := decode(request("GET", path, "", 200)); actual != created {
		t.Fatalf("retrieved: %+v", actual)
	}
	updated := decode(request("PUT", path, `{"description":"", "isDone":true}`, 200))
	if updated.Description != "" || !updated.IsDone || updated.Title != "hello" || updated.UpdatedAt.Before(created.UpdatedAt) {
		t.Fatalf("updated: %+v", updated)
	}
	request("PUT", path, `{"title":"  "}`, 400)

	// Independent concurrent field updates must not overwrite each other.
	var wg sync.WaitGroup
	for _, body := range []string{`{"title":"renamed"}`, `{"isDone":false}`} {
		wg.Add(1)
		go func(body string) {
			defer wg.Done()
			if rec := serveRequest(mux, "PUT", path, body); rec.Code != 200 {
				t.Errorf("concurrent update: %d", rec.Code)
			}
		}(body)
	}
	wg.Wait()
	actual := decode(request("GET", path, "", 200))
	if actual.Title != "renamed" || actual.IsDone {
		t.Fatalf("concurrent updates: %+v", actual)
	}

	// Earlier schema allowed null descriptions.
	var legacyID int
	if err := pool.QueryRow(ctx, "INSERT INTO todos (title, description) VALUES ('legacy', NULL) RETURNING id").Scan(&legacyID); err != nil {
		t.Fatal(err)
	}
	if legacy := decode(request("GET", "/todos/"+strconv.Itoa(legacyID), "", 200)); legacy.Description != "" {
		t.Fatalf("legacy row: %+v", legacy)
	}
	var list []Todo
	if err := json.Unmarshal([]byte(request("GET", "/todos", "", 200)), &list); err != nil || len(list) != 2 || list[0].ID != created.ID {
		t.Fatalf("unexpected list: %+v, %v", list, err)
	}
	request("DELETE", path, "", 204)
	request("DELETE", path, "", 204)
	request("GET", path, "", 404)
	request("PUT", path, `{}`, 404)
}
