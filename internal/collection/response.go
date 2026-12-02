package collection

type userCollectionsRepsonse struct {
	TotalCount int          `json:"total_count"`
	Data       []Collection `json:"data"`
}
