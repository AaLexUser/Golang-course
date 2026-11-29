package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"uuid"

	"github.com/go-chi/chi/v5"
	"hw5/internal/domain"
	"hw5/internal/logger"
)

type UserService interface {
	Get(context.Context) ([]domain.User, error)
	GetById(context.Context, string) (domain.User, error)
	Create(context.Context, string, domain.CreateUser) (domain.User, error)
	Update(context.Context, string, domain.User) error
	Delete(context.Context, string) error
}

type UserHandler struct {
	service UserService
}

func NewUserHandler(service UserService) *UserHandler {
	return &UserHandler{service: service}
}

type userPayload struct {
	Name *string `json:"name"`
	Age  *int    `json:"age"`
}

type createUserResponse struct {
	ID string `json:"id"`
}

func decodeAndValidateUser(r *http.Request) (domain.CreateUser, error) {
	dec := json.NewDecoder(r.Body)

	var payload userPayload
	if err := dec.Decode(&payload); err != nil {
		return domain.CreateUser{}, errors.New("invalid json body")
	}

	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return domain.CreateUser{}, errors.New("invalid json body")
	}

	var errs []string
	var name string
	if payload.Name == nil || strings.TrimSpace(*payload.Name) == "" {
		errs = append(errs, "name is required")
	} else {
		name = strings.TrimSpace(*payload.Name)
	}

	var age int
	if payload.Age == nil {
		errs = append(errs, "age is required")
	} else if *payload.Age <= 0 {
		errs = append(errs, "age must be greater than 0")
	} else {
		age = *payload.Age
	}

	if len(errs) > 0 {
		return domain.CreateUser{}, errors.New(strings.Join(errs, "; "))
	}

	return domain.CreateUser{
		Name: name,
		Age:  age,
	}, nil
}

func (h *UserHandler) Create(w http.ResponseWriter, r *http.Request) {
	input, err := decodeAndValidateUser(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	id := uuid.NewV7().String()
	user, err := h.service.Create(r.Context(), id, input)
	if err != nil {
		logger.Error(r.Context(), "failed to create user", slog.String("error", err.Error()))
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	writeJSON(w, http.StatusOK, createUserResponse{ID: user.ID})
}

func (h *UserHandler) List(w http.ResponseWriter, r *http.Request) {
	users, err := h.service.Get(r.Context())
	if err != nil {
		logger.Error(r.Context(), "failed to get users", slog.String("error", err.Error()))
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	if users == nil {
		users = []domain.User{}
	}

	writeJSON(w, http.StatusOK, users)
}

func (h *UserHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "user_id")

	user, err := h.service.GetById(r.Context(), userID)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			writeError(w, http.StatusNotFound, domain.ErrUserNotFound.Error())
			return
		}
		logger.Error(r.Context(), "failed to get user", slog.String("user_id", userID), slog.String("error", err.Error()))
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	writeJSON(w, http.StatusOK, user)
}

func (h *UserHandler) Update(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "user_id")

	input, err := decodeAndValidateUser(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	updated := domain.User{
		ID:   userID,
		Name: input.Name,
		Age:  input.Age,
	}

	if err := h.service.Update(r.Context(), userID, updated); err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			writeError(w, http.StatusNotFound, domain.ErrUserNotFound.Error())
			return
		}
		logger.Error(r.Context(), "failed to update user", slog.String("user_id", userID), slog.String("error", err.Error()))
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	writeJSON(w, http.StatusOK, updated)
}

func (h *UserHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "user_id")

	if err := h.service.Delete(r.Context(), userID); err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			writeError(w, http.StatusNotFound, domain.ErrUserNotFound.Error())
			return
		}
		logger.Error(r.Context(), "failed to delete user", slog.String("user_id", userID), slog.String("error", err.Error()))
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
