package collection

import (
	"context"
	"net/http"
	"strconv"
	"uuid"

	"github.com/Gilbike/shelfd/internal/core/api"
	"github.com/Gilbike/shelfd/internal/core/errs"
	"github.com/Gilbike/shelfd/internal/middleware"
)

type service interface {
	ListForUser(ctx context.Context, userId int64) ([]Collection, error)
	Get(ctx context.Context, collectionId uuid.UUID, userId int64) (*collectionDetailedResponse, error)
	Create(ctx context.Context, name string, userId int64) (*Collection, error)
	Update(ctx context.Context, id uuid.UUID, payload updatePayload, userId int64) error
	InsertBook(ctx context.Context, collectionId uuid.UUID, bookId int64, userId int64) error
	RemoveBook(ctx context.Context, collectionId uuid.UUID, bookId int64, userId int64) error
	Delete(ctx context.Context, collectionId uuid.UUID, userId int64) error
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
	mux.Handle("POST "+pattern, middlewares.HelperSecure(h.HandleCollectionCreate))
	mux.Handle("GET "+pattern+"/me", middlewares.HelperSecure(h.HandleCollectionListForUser))
	mux.Handle("GET "+pattern+"/{id}", middlewares.HelperSecure(h.HandleCollectionGet))
	mux.Handle("PATCH "+pattern+"/{id}", middlewares.HelperSecure(h.HandleCollectionUpdate))
	mux.Handle("DELETE "+pattern+"/{id}", middlewares.HelperSecure(h.HandleCollectionDelete))
	mux.Handle("POST "+pattern+"/{id}/books", middlewares.HelperSecure(h.HandleCollectionBookInsert))
	mux.Handle("DELETE "+pattern+"/{id}/books/{bid}", middlewares.HelperSecure(h.HandleCollectionBookRemove))
}

func (h *Handler) HandleCollectionCreate(w http.ResponseWriter, r *http.Request) {
	userId, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		api.Error(w, api.NewApiError(errs.ErrUnauthenticated))
		return
	}

	body, err := api.FromBody[createRequest](r.Body)
	if err != nil {
		api.Error(w, api.NewApiError(err))
		return
	}

	collection, err := h.service.Create(r.Context(), body.Name, userId)
	if err != nil {
		api.Error(w, api.NewApiError(err))
		return
	}

	api.JSON(w, http.StatusCreated, collection)
}

func (h *Handler) HandleCollectionGet(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := uuid.Parse(idStr)
	if idStr == "" || err != nil {
		api.Error(w, api.NewApiError(errs.ErrNotFound))
		return
	}

	userId, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		api.Error(w, api.NewApiError(errs.ErrUnauthenticated))
		return
	}

	collection, err := h.service.Get(r.Context(), id, userId)
	if err != nil {
		api.Error(w, api.NewApiError(err))
		return
	}

	api.JSON(w, http.StatusOK, collection)
}

func (h *Handler) HandleCollectionListForUser(w http.ResponseWriter, r *http.Request) {
	userId, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		api.Error(w, api.NewApiError(errs.ErrUnauthenticated))
		return
	}

	collections, err := h.service.ListForUser(r.Context(), userId)
	if err != nil {
		api.Error(w, api.NewApiError(err))
		return
	}

	api.JSON(w, http.StatusOK, userCollectionsRepsonse{TotalCount: len(collections), Data: collections})
}

func (h *Handler) HandleCollectionUpdate(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := uuid.Parse(idStr)
	if err != nil || idStr == "" {
		api.Error(w, api.NewApiError(errs.ErrNotFound))
		return
	}

	request, err := api.FromBody[updateRequest](r.Body)
	if err != nil {
		api.Error(w, api.NewApiError(err))
		return
	}

	userId, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		api.Error(w, api.NewApiError(errs.ErrUnauthenticated))
		return
	}

	err = h.service.Update(r.Context(), id, updatePayload{name: request.Name}, userId)
	if err != nil {
		api.Error(w, api.NewApiError(err))
		return
	}

	api.JSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (h *Handler) HandleCollectionBookInsert(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := uuid.Parse(idStr)
	if idStr == "" || err != nil {
		api.Error(w, api.NewApiError(errs.ErrNotFound))
		return
	}

	userId, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		api.Error(w, api.NewApiError(errs.ErrUnauthenticated))
		return
	}

	body, err := api.FromBody[bookInsertRequest](r.Body)
	if err != nil {
		api.Error(w, api.NewApiError(err))
		return
	}

	err = h.service.InsertBook(r.Context(), id, body.BookId, userId)
	if err != nil {
		api.Error(w, api.NewApiError(err))
		return
	}

	api.JSON(w, http.StatusCreated, map[string]any{"ok": true})
}

func (h *Handler) HandleCollectionDelete(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := uuid.Parse(idStr)
	if idStr == "" || err != nil {
		api.Error(w, api.NewApiError(errs.ErrNotFound))
		return
	}

	userId, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		api.Error(w, api.NewApiError(errs.ErrUnauthenticated))
		return
	}

	err = h.service.Delete(r.Context(), id, userId)
	if err != nil {
		api.Error(w, api.NewApiError(err))
		return
	}

	api.JSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (h *Handler) HandleCollectionBookRemove(w http.ResponseWriter, r *http.Request) {
	collectionIdStr := r.PathValue("id")
	collectionId, err := uuid.Parse(collectionIdStr)
	if collectionIdStr == "" || err != nil {
		api.Error(w, api.NewApiError(errs.ErrNotFound))
		return
	}

	bookIdStr := r.PathValue("bid")
	bookId, err := strconv.ParseInt(bookIdStr, 10, 64)
	if err != nil || bookId <= 0 {
		api.Error(w, api.NewApiError(errs.ErrNotFound))
		return
	}

	userId, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		api.Error(w, api.NewApiError(errs.ErrUnauthenticated))
		return
	}

	err = h.service.RemoveBook(r.Context(), collectionId, bookId, userId)
	if err != nil {
		api.Error(w, api.NewApiError(err))
		return
	}

	api.JSON(w, http.StatusOK, map[string]any{"ok": true})
}
