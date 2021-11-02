package request

type PageQuery struct {
	Marker string `form:"marker"`
	Limit  int    `form:"limit"`
}

type IdPathParams struct {
	Id int64 `uri:"id" binding:"required"`
}

type LoginBody struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}
