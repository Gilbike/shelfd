package collection

import (
	"context"
	"net/http"

	"github.com/Gilbike/shelfd/internal/core/api"
	"github.com/Gilbike/shelfd/internal/core/errs"
	"github.com/Gilbike/shelfd/internal/middleware"
)

type service interface {
	Create(ctx context.Context, name string, userId int64) (*Collection, error)
	ListForUser(ctx context.Context, userId int64) ([]Collection, error)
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
