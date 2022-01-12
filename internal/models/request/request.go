package request

type PageQuery struct {
	Page     int `form:"page"`
	PageSize int `form:"page_size"`
}
