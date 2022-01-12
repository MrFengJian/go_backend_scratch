package roles

import (
	"backend_scratch/internal/code"
	"backend_scratch/internal/constants"
	"backend_scratch/internal/core"
	"backend_scratch/internal/db"
	"backend_scratch/internal/my_casbin"
	"backend_scratch/internal/validation"
	"backend_scratch/pkg/logging"
	"backend_scratch/pkg/timeutil"
	"github.com/pkg/errors"
	"go.uber.org/zap"
	"net/http"
)

type roleDetailResponse struct {
	Id          int64        `json:"id"`
	Name        string       `json:"name"`
	CreatedAt   string       `json:"created_at"`
	Permissions []permission `json:"permissions"` // 权限列表
}

// GetRole
// @Summary 角色详情
// @Description 角色详情
// @Tags    角色
// @Param   id    path    int64   true        "role's id"
// @Produce json
// @Success 200 {object} roleDetailResponse
// @Router /roles/{id} [get]
// @Security Bearer
func GetRole() core.HandlerFunc {
	return func(c core.Context) {
		params := idPathParams{}
		if err := c.ShouldBindURI(&params); err != nil {
			logging.Errorf("invalid id params", err)
			c.AbortWithError(
				core.Error(
					http.StatusBadRequest,
					code.RoleInfoError,
					validation.Error(err)).WithError(errors.New("id param is not found")),
			)
			return
		}
		roleDb, err := db.GetRoleById(c, params.Id)
		if err != nil {
			logging.Error("failed to get role by id", zap.Error(err))
			c.AbortWithError(
				core.Error(
					http.StatusNotFound,
					code.RoleInfoError,
					code.Text(code.RoleInfoError)).WithError(err),
			)
			return
		}
		permissions := make([]permission, 0)

		if roleDb.Name == constants.DefaultAdmin {
			permissions = append(permissions, permission{
				Url:    "*",
				Method: "*",
			})
		} else {
			// 字段为v0，为角色名称
			policies := my_casbin.GetEnforcer().GetFilteredPolicy(0, roleDb.Name)
			for _, policy := range policies {
				permissions = append(permissions, permission{
					Url:    policy[1],
					Method: policy[2],
				})
			}
		}
		c.Payload(roleDetailResponse{
			Id:          roleDb.Id,
			Name:        roleDb.Name,
			CreatedAt:   roleDb.CreatedAt.Format(timeutil.CSTLayout),
			Permissions: permissions,
		})
	}
}
