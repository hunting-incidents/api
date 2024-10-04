package shared

type PagingRequest struct {
	PageSize int    `query:"page_size,omitempty"`
	Order    string `query:"order,omitempty"`
	Page     int    `query:"page,omitempty"`
}

type PagingResponse[T any] struct {
	Total    int `json:"total"`
	PageSize int `json:"page_size"`
	Page     int `json:"page"`
	Data     []T `json:"data"`
}
