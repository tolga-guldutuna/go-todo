package todo

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type failingRepository struct {
	Repository
	err error
}

func (r failingRepository) GetAll(context.Context) ([]Todo, error)                { return nil, r.err }
func (r failingRepository) GetByID(context.Context, int) (*Todo, error)           { return nil, r.err }
func (r failingRepository) Create(context.Context, string, string) (*Todo, error) { return nil, r.err }
func (r failingRepository) Update(context.Context, int, UpdateFields) (*Todo, error) {
	return nil, r.err
}
func (r failingRepository) Delete(context.Context, int) error { return r.err }

func serveRequest(mux http.Handler, method, path, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
	return rec
}

func TestHandlerValidationAndErrors(t *testing.T) {
	mux := http.NewServeMux()
	NewHandler(NewService(failingRepository{err: errors.New("private database detail")})).RegisterRoutes(mux)
	for _, tc := range []struct {
		method, path, body string
		status             int
	}{
		{"GET", "/todos", "", 500},
		{"GET", "/todos/1", "", 500},
		{"PUT", "/todos/1", `{}`, 500},
		{"POST", "/todos", `{"title":"hello"}`, 500},
		{"DELETE", "/todos/1", "", 500},
		{"POST", "/todos", `{"title":" "}`, 400},
		{"PUT", "/todos/1", `{"title":""}`, 400},
		{"POST", "/todos", `{"title":"a"}{}`, 400},
		{"POST", "/todos", `null`, 400},
		{"PUT", "/todos/1", `null`, 400},
		{"POST", "/todos", `{"title":"` + strings.Repeat("x", maxRequestBody) + `"}`, 413},
		{"GET", "/todos/0", "", 400},
		{"GET", "/todos/-1", "", 400},
		{"GET", "/todos/2147483648", "", 400},
		{"GET", "/todos/abc", "", 400},
		{"GET", "/todos/1/extra", "", 404},
		{"PATCH", "/todos/1", "", 405},
	} {
		t.Run(tc.method+" "+tc.path+" status "+http.StatusText(tc.status), func(t *testing.T) {
			rec := serveRequest(mux, tc.method, tc.path, tc.body)
			if rec.Code != tc.status {
				t.Fatalf("got %d, want %d", rec.Code, tc.status)
			}
			if strings.Contains(rec.Body.String(), "private") {
				t.Fatal("internal error leaked")
			}
			if tc.status == 405 && rec.Header().Get("Allow") != "GET, PUT, DELETE" {
				t.Fatal("missing Allow header")
			}
		})
	}
}

func TestHandlerMissingRow(t *testing.T) {
	mux := http.NewServeMux()
	NewHandler(NewService(failingRepository{err: ErrNotFound})).RegisterRoutes(mux)
	for _, method := range []string{"GET", "PUT"} {
		rec := serveRequest(mux, method, "/todos/1", `{}`)
		if rec.Code != 404 {
			t.Fatalf("%s returned %d", method, rec.Code)
		}
	}
}
