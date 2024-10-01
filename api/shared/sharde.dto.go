package shared

type PagingRequest struct {
	PageSize int    `json:"page_size,omitempty"`
	Order    string `json:"order,omitempty"`
	Page     int    `json:"page,omitempty"`
}

type PagingResponse[T any] struct {
	Total    int `json:"total"`
	PageSize int `json:"page_size"`
	Page     int `json:"page"`
	Data     []T `json:"data"`
}
