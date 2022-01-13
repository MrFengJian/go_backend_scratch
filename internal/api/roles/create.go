package roles

import (
	"backend_scratch/internal/code"
	"backend_scratch/internal/core"
	"backend_scratch/internal/db"
	"backend_scratch/internal/db/dto"
	"backend_scratch/internal/my_casbin"
	"backend_scratch/internal/validation"
	"backend_scratch/pkg/logging"
	"backend_scratch/pkg/timeutil"
	"github.com/pkg/errors"
	"go.uber.org/zap"
	"net/http"
)

type createRoleRequest struct {
	Name        string       `json:"name" binding:"required,min=1"`
	Permissions []permission `json:"permissions" binding:"required,min=1"`
}

// CreateRole
// @Summary 添加角色
// @Description 添加角色
// @Tags    角色
// @Accept  json
// @Produce json
// @Param   role     body    createRoleRequest     true        "create role request"
// @Success 200 {object} roleDetailResponse
// @Router /roles [post]
// @Security Bearer
func CreateRole() core.HandlerFunc {
	return func(c core.Context) {
		request := &createRoleRequest{}
		if err := c.ShouldBindJSON(&request); err != nil {
			logging.Errorf("invalid create body [%v]", err)
			c.AbortWithError(
				core.Error(
					http.StatusBadRequest,
					code.ParamBindError,
					validation.Error(err)).WithError(err),
			)
			return
		}
		roleDb, err := db.GetRoleByName(c, request.Name)
		if err != nil {
			logging.Error("failed to check role name", zap.Error(err))
			c.AbortWithError(
				core.Error(
					http.StatusNotFound,
					code.RoleCreateError,
					code.Text(code.RoleCreateError)).WithError(err),
			)
			return
		}

		if roleDb != nil {
			logging.Errorf("role with name %s exists", request.Name)
			c.AbortWithError(
				core.Error(
					http.StatusConflict,
					code.RoleCreateError,
					code.Text(code.RoleCreateError)).WithError(errors.New("role exists")),
			)
			return
		}

		roleDb = new(dto.Role)
		roleDb.Name = request.Name
		if err := db.CreateRole(c, roleDb); err != nil {
			logging.Error("failed to create role", zap.Error(err))
			c.AbortWithError(
				core.Error(
					http.StatusInternalServerError,
					code.RoleCreateError,
					code.Text(code.RoleCreateError)).WithError(errors.WithStack(err)),
			)
			return
		}

		permissions := make([][]string, 0)
		for _, item := range request.Permissions {
			permissions = append(permissions, []string{
				request.Name, item.Url, item.Method,
			})
		}
		if err = my_casbin.AddRolePermissions(permissions); err != nil {
			logging.Error("failed to update role permission", zap.Error(err))
			c.AbortWithError(
				core.Error(
					http.StatusInternalServerError,
					code.RoleInfoError,
					code.Text(code.RoleInfoError)).WithError(err),
			)
			return
		}
		c.Payload(roleDetailResponse{
			Id:          roleDb.Id,
			Name:        roleDb.Name,
			CreatedAt:   roleDb.CreatedAt.Format(timeutil.CSTLayout),
			Permissions: request.Permissions,
		})

	}

}
