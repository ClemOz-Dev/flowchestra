package http

import (
	"encoding/json"
	"net/http"

	"flowchestra/internal/auth/application"
	"flowchestra/internal/platform/http/response"
)

type Handler struct {
	register *application.RegisterUseCase
	login    *application.LoginUseCase
}

func NewHandler(register *application.RegisterUseCase, login *application.LoginUseCase) *Handler {
	return &Handler{register: register, login: login}
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.WriteError(w, err, mapAuthError)
		return
	}
	if err := validateRegister(req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	out, err := h.register.Execute(r.Context(), application.RegisterInput{
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		response.WriteError(w, err, mapAuthError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(RegisterResponse{UserID: out.UserID})
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.WriteError(w, err, mapAuthError)
		return
	}
	if err := validateLogin(req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	out, err := h.login.Execute(r.Context(), application.LoginInput{
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		response.WriteError(w, err, mapAuthError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(LoginResponse{
		UserID: out.UserID,
		Token:  out.Token,
	})
}
