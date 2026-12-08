package collection

import "github.com/Gilbike/shelfd/internal/book"

type userCollectionsRepsonse struct {
	TotalCount int          `json:"total_count"`
	Data       []Collection `json:"data"`
}

type collectionDetailedResponse struct {
	Collection
	Books []book.Book `json:"books"`
}
