package todo

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
)

const maxRequestBody = 1 << 20

type Handler struct {
	svc Service
}

func NewHandler(svc Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/todos", h.handleTodos)
	mux.HandleFunc("/todos/", h.handleTodoByID)
}

func (h *Handler) handleTodos(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.GetAll(w, r)
	case http.MethodPost:
		h.Create(w, r)
	default:
		w.Header().Set("Allow", "GET, POST")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (h *Handler) handleTodoByID(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) != 2 {
		http.NotFound(w, r)
		return
	}
	id, err := strconv.ParseInt(parts[1], 10, 32)
	if err != nil || id <= 0 {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	switch r.Method {
	case http.MethodGet:
		h.GetOne(w, r, int(id))
	case http.MethodPut:
		h.Update(w, r, int(id))
	case http.MethodDelete:
		h.Delete(w, r, int(id))
	default:
		w.Header().Set("Allow", "GET, PUT, DELETE")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// GetTodos godoc
// @Summary      List all todos
// @Tags         todos
// @Produce      json
// @Success      200  {array}   Todo
// @Failure      500  {string}  string
// @Router       /todos [get]
func (h *Handler) GetAll(w http.ResponseWriter, r *http.Request) {
	todos, err := h.svc.GetTodos(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, todos)
}

// GetTodo godoc
// @Summary      Get todo by ID
// @Tags         todos
// @Produce      json
// @Param        id   path      int   true  "Todo ID"
// @Success      200  {object}  Todo
// @Failure      400  {string}  string
// @Failure      404  {string}  string
// @Failure      500  {string}  string
// @Router       /todos/{id} [get]
func (h *Handler) GetOne(w http.ResponseWriter, r *http.Request, id int) {
	todo, err := h.svc.GetTodo(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, todo)
}

type createTodoRequest struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description,omitempty"`
}

// CreateTodo godoc
// @Summary      Create a new todo
// @Tags         todos
// @Accept       json
// @Produce      json
// @Param        todo  body      createTodoRequest  true  "Todo to create"
// @Success      201   {object}  Todo
// @Failure      400   {string}  string
// @Failure      413   {string}  string
// @Failure      500   {string}  string
// @Router       /todos [post]
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req *createTodoRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if req == nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	todo, err := h.svc.AddTodo(r.Context(), req.Title, req.Description)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, todo)
}

// UpdateTodo godoc
// @Summary      Update a todo
// @Description  Omitted fields are unchanged. Send an empty description to clear it.
// @Tags         todos
// @Accept       json
// @Produce      json
// @Param        id    path      int           true  "Todo ID"
// @Param        todo  body      UpdateFields  true  "Fields to update"
// @Success      200   {object}  Todo
// @Failure      400   {string}  string
// @Failure      404   {string}  string
// @Failure      413   {string}  string
// @Failure      500   {string}  string
// @Router       /todos/{id} [put]
func (h *Handler) Update(w http.ResponseWriter, r *http.Request, id int) {
	var req *UpdateFields
	if !decodeJSON(w, r, &req) {
		return
	}
	if req == nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	updated, err := h.svc.UpdateTodo(r.Context(), id, *req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

// DeleteTodo godoc
// @Summary      Delete a todo
// @Tags         todos
// @Param        id   path      int  true  "Todo ID"
// @Success      204  "No Content"
// @Failure      400  {string}  string
// @Failure      500  {string}  string
// @Router       /todos/{id} [delete]
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request, id int) {
	if err := h.svc.DeleteTodo(r.Context(), id); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBody)
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(dst)
	if err == nil {
		err = decoder.Decode(new(any))
		if err == io.EOF {
			return true
		}
	}
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		http.Error(w, "request body too large", http.StatusRequestEntityTooLarge)
	} else {
		http.Error(w, "invalid json", http.StatusBadRequest)
	}
	return false
}

func writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		http.Error(w, ErrNotFound.Error(), http.StatusNotFound)
	case errors.Is(err, ErrInvalidTitle):
		http.Error(w, ErrInvalidTitle.Error(), http.StatusBadRequest)
	default:
		log.Print("todo operation failed")
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Print("could not write todo response")
	}
}
