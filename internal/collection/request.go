package collection

type createRequest struct {
	Name string `json:"name"`
}

type bookInsertRequest struct {
	BookId int64 `json:"book_id"`
}

type updateRequest struct {
	Name *string `json:"name"`
}
