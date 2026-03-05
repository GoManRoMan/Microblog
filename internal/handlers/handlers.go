package handlers

import (
	"encoding/json"
	"errors"
	"microblogvsroman/internal/service"
	"net/http"
)

type Handler struct {
	svc *service.Service
}

func RegisterRoutes(mux *http.ServeMux, svc *service.Service) {
	h := &Handler{svc: svc}
	mux.HandleFunc("POST /register", h.register)
	mux.HandleFunc("POST /posts", h.createPost)
	mux.HandleFunc("GET /posts", h.feed)
	mux.HandleFunc("POST /posts/{id}/like", h.likePost)
}

type registerRequest struct {
	Username string `json:"username"`
}

type createPostRequest struct {
	AuthorID string `json:"author_id"`
	Text     string `json:"text"`
}

type likePostRequest struct {
	UserID string `json:"user_id"`
}

func (h *Handler) register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json body")
		return
	}

	user, err := h.svc.Register(req.Username)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidInput):
			writeError(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, service.ErrUserExists):
			writeError(w, http.StatusConflict, err.Error())
		default:
			writeError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	writeJSON(w, http.StatusCreated, user)
}

func (h *Handler) createPost(w http.ResponseWriter, r *http.Request) {
	var req createPostRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json body")
		return
	}

	post, err := h.svc.CreatePost(req.AuthorID, req.Text)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidInput):
			writeError(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, service.ErrUserNotFound):
			writeError(w, http.StatusNotFound, err.Error())
		default:
			writeError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	writeJSON(w, http.StatusCreated, post)
}

func (h *Handler) feed(w http.ResponseWriter, _ *http.Request) {
	posts := h.svc.Feed()
	writeJSON(w, http.StatusOK, posts)
}

func (h *Handler) likePost(w http.ResponseWriter, r *http.Request) {
	var req likePostRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json body")
		return
	}

	postID := r.PathValue("id")
	post, err := h.svc.LikePost(postID, req.UserID)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidInput):
			writeError(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, service.ErrUserNotFound), errors.Is(err, service.ErrPostNotFound):
			writeError(w, http.StatusNotFound, err.Error())
		case errors.Is(err, service.ErrAlreadyLiked):
			writeError(w, http.StatusConflict, err.Error())
		default:
			writeError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	writeJSON(w, http.StatusOK, post)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{
		"error": message,
	})
}
