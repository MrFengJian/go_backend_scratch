package proposal

type CurrentUser struct {
	Id       int64    `json:"id"`
	Username string   `json:"username"`
	Role     string   `json:"role"`
	Roles    []string `json:"roles,omitempty"`
}
