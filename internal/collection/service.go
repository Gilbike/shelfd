package collection

// FIXME: for checking permissions the .Get method is resource wasting, because it fetches all the books on every request, thus making large collections slow to update, delete or add/remove books

import (
	"context"
	"time"
	"uuid"

	"github.com/Gilbike/shelfd/internal/book"
	"github.com/Gilbike/shelfd/internal/core/errs"
)

type repository interface {
	FindById(ctx context.Context, collectionId string) (*Collection, error)
	FetchForUser(ctx context.Context, userId int64) ([]Collection, error)
	Create(ctx context.Context, collection *Collection) error
	Update(ctx context.Context, id uuid.UUID, dirtyFields map[string]any) error
	InsertBook(ctx context.Context, collectionId string, bookId int64) error
	RemoveBook(ctx context.Context, collectionId uuid.UUID, bookId int64) error
	Delete(ctx context.Context, collectionId uuid.UUID) error
}

type bookRepository interface {
	FetchForCollection(ctx context.Context, collectionId uuid.UUID) ([]book.Book, error)
}

type updatePayload struct {
	name *string
}

type Service struct {
	repository     repository
	bookRepository bookRepository
}

func NewService(repository repository, bookRepository bookRepository) *Service {
	return &Service{
		repository:     repository,
		bookRepository: bookRepository,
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

func (s *Service) Update(ctx context.Context, id uuid.UUID, payload updatePayload, userId int64) error {
	collection, err := s.Get(ctx, id.String(), userId)
	if err != nil {
		return err
	}

	if collection.UserId != userId {
		return errs.ErrForbidden
	}

	fields := make(map[string]any)

	if payload.name != nil {
		fields["name"] = *payload.name
		collection.Name = *payload.name
	}

	if len(fields) == 0 {
		return errs.ErrInvalidInput
	}

	if err = collection.Validate(); err != nil {
		return err
	}

	err = s.repository.Update(ctx, id, fields)

	return err
}

func (s *Service) Get(ctx context.Context, collectionId string, userId int64) (*collectionDetailedResponse, error) {
	collection, err := s.repository.FindById(ctx, collectionId)
	if err != nil {
		return nil, err
	}

	if collection.UserId != userId {
		return nil, errs.ErrForbidden
	}

	books, err := s.bookRepository.FetchForCollection(ctx, collection.ID)
	if err != nil {
		return nil, err
	}

	return &collectionDetailedResponse{
		Collection: *collection,
		Books:      books,
	}, nil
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

func (s *Service) RemoveBook(ctx context.Context, collectionId uuid.UUID, bookId int64, userId int64) error {
	collection, err := s.Get(ctx, collectionId.String(), userId)
	if err != nil {
		return err
	}

	if collection.UserId != userId {
		return errs.ErrForbidden
	}

	err = s.repository.RemoveBook(ctx, collectionId, bookId)

	return err
}

func (s *Service) Delete(ctx context.Context, collectionId uuid.UUID, userId int64) error {
	collection, err := s.Get(ctx, collectionId.String(), userId)
	if err != nil {
		return err
	}

	if collection.UserId != userId {
		return errs.ErrForbidden
	}

	err = s.repository.Delete(ctx, collection.ID)

	return err
}
