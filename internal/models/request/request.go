package request

type PageQuery struct {
	Marker int64 `form:"marker"`
	Limit  int   `form:"limit"`
}
