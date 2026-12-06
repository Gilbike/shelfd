package collection

import (
	"context"
	"time"
	"uuid"

	"github.com/Gilbike/shelfd/internal/core/errs"
)

type repository interface {
	FindById(ctx context.Context, collectionId string) (*Collection, error)
	FetchForUser(ctx context.Context, userId int64) ([]Collection, error)
	Create(ctx context.Context, collection *Collection) error
	InsertBook(ctx context.Context, collectionId string, bookId int64) error
}

type Service struct {
	repository repository
}

func NewService(repository repository) *Service {
	return &Service{
		repository: repository,
	}
}

func (s *Service) Create(ctx context.Context, name string, userId int64) (*Collection, error) {
	id := uuid.NewV4()
	now := time.Now()

	collection := &Collection{
		ID:        id,
		Name:      name,
		UserId:    userId,
		CreatedAt: now,
		UpdatedAt: now,
	}

	err := collection.Validate()
	if err != nil {
		return nil, err
	}

	err = s.repository.Create(ctx, collection)
	if err != nil {
		return nil, err
	}

	return collection, nil
}

func (s *Service) ListForUser(ctx context.Context, userId int64) ([]Collection, error) {
	collections, err := s.repository.FetchForUser(ctx, userId)
	if err != nil {
		return nil, err
	}

	return collections, nil
}

func (s *Service) Get(ctx context.Context, collectionId string, userId int64) (*Collection, error) {
	collection, err := s.repository.FindById(ctx, collectionId)
	if err != nil {
		return nil, err
	}

	if collection.UserId != userId {
		return nil, errs.ErrForbidden
	}

	return collection, nil
}

func (s *Service) InsertBook(ctx context.Context, collectionId string, bookId int64, userId int64) error {
	collection, err := s.Get(ctx, collectionId, userId)
	if err != nil {
		return err
	}

	if collection.UserId != userId {
		return errs.ErrForbidden
	}

	err = s.repository.InsertBook(ctx, collectionId, bookId)
	if err != nil {
		return err
	}

	return nil
}
