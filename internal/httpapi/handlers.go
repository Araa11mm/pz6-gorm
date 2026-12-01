package httpapi

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"

	"example.com/pz6-gorm/internal/models"
)

type Handlers struct {
	db *gorm.DB
}

func NewHandlers(db *gorm.DB) *Handlers {
	return &Handlers{db: db}
}

func (h *Handlers) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
	})
}

type createUserReq struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

func (h *Handlers) CreateUser(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var in createUserReq
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json")
		return
	}

	in.Name = strings.TrimSpace(in.Name)
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))

	if in.Name == "" || in.Email == "" {
		writeErr(w, http.StatusBadRequest, "name and email are required")
		return
	}

	if len([]rune(in.Name)) > 100 || len([]rune(in.Email)) > 200 {
		writeErr(w, http.StatusBadRequest, "name or email is too long")
		return
	}

	user := models.User{
		Name:  in.Name,
		Email: in.Email,
	}

	if err := h.db.WithContext(r.Context()).Create(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			writeErr(w, http.StatusConflict, "email already exists")
			return
		}

		serverError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, user)
}

func (h *Handlers) GetNoteByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		writeErr(w, http.StatusBadRequest, "bad id")
		return
	}

	var note models.Note
	err = h.db.WithContext(r.Context()).
		Preload("User").
		Preload("Tags").
		First(&note, id).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			writeErr(w, http.StatusNotFound, "note not found")
			return
		}

		serverError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, note)
}

type jsonErr struct {
	Error string `json:"error"`
}

func writeJSON(w http.ResponseWriter, code int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(value)
}

func writeErr(w http.ResponseWriter, code int, message string) {
	writeJSON(w, code, jsonErr{Error: message})
}

func serverError(w http.ResponseWriter, err error) {
	log.Printf("database error: %v", err)
	writeErr(w, http.StatusInternalServerError, "internal server error")
}
