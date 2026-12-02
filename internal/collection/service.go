package collection

import (
	"context"
	"time"
	"uuid"
)

type repository interface {
	FetchForUser(ctx context.Context, userId int64) ([]Collection, error)
	Create(ctx context.Context, collection *Collection) error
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
