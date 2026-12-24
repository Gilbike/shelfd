package shelf

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/Gilbike/shelfd/internal/core/api"
	"github.com/Gilbike/shelfd/internal/core/errs"
	"github.com/Gilbike/shelfd/internal/middleware"
)

type service interface {
	SetBookShelf(ctx context.Context, payload *UserBook) error
	RemoveFromShelf(ctx context.Context, bookId int64, userId int64) error
}

type Handler struct {
	service service
}

func NewHandler(service service) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux, pattern string, middlewares *middleware.Manager) {
	mux.Handle("PUT "+pattern, middlewares.HelperSecure(h.HandleBookShelfSet))
	mux.Handle("DELETE "+pattern, middlewares.HelperSecure(h.HandleBookShelfRemove))
}

func (h *Handler) HandleBookShelfSet(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	bookId, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || bookId <= 0 {
		api.Error(w, api.NewApiError(errs.ErrNotFound))
		return
	}

	userId, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		api.Error(w, api.NewApiError(errs.ErrUnauthenticated))
		return
	}

	request, err := api.FromBody[shelfSetRequest](r.Body)
	if err != nil {
		api.Error(w, api.NewApiError(err))
		return
	}

	userBook := &UserBook{
		UserId:    userId,
		BookId:    bookId,
		ShelfName: request.Shelf,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	err = h.service.SetBookShelf(r.Context(), userBook)
	if err != nil {
		api.Error(w, api.NewApiError(err))
		return
	}

	api.JSON(w, http.StatusCreated, map[string]any{"ok": true})
}

func (h *Handler) HandleBookShelfRemove(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	bookId, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || bookId <= 0 {
		api.Error(w, api.NewApiError(errs.ErrNotFound))
		return
	}

	userId, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		api.Error(w, api.NewApiError(errs.ErrUnauthenticated))
		return
	}

	err = h.service.RemoveFromShelf(r.Context(), bookId, userId)
	if err != nil {
		api.Error(w, api.NewApiError(err))
		return
	}

	api.JSON(w, http.StatusOK, map[string]any{"ok": true})
}
