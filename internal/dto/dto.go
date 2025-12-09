package dto

// GetPageReq 获取分页请求
type GetPageReq struct {
	PageNum  int64  `json:"pageNum" form:"pageNum" binding:"required,min=1"`
	PageSize int64  `json:"pageSize" form:"pageSize" binding:"required,min=1,max=100"`
	SortBy   string `json:"sortBy" form:"sortBy" binding:"omitempty,oneof=id created_at updated_at order"`
	Order    string `json:"order" form:"order" binding:"omitempty,oneof=asc desc"`
}

// GetPageResp 获取分页响应
type GetPageResp[T any] struct {
	List     []T   `json:"list"`
	Total    int64 `json:"total"`
	PageNum  int64 `json:"pageNum"`
	PageSize int64 `json:"pageSize"`
}
