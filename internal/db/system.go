package db

import (
	"backend_scratch/internal/core"
	"backend_scratch/internal/db/dto"
	"backend_scratch/pkg/logging"
	"backend_scratch/pkg/pass"
	"database/sql"
	"github.com/jinzhu/gorm"
	"go.uber.org/zap"
)

func GetUser(c core.Context, username string) (*dto.User, error) {
	user := new(dto.User)
	if err := db.WithContext(c.RequestContext()).Where("username=?", username).First(user).Error; err != nil {
		if gorm.IsRecordNotFoundError(err) {
			return nil, nil
		}
		logging.Logger.Error("failed to get user by name", zap.Error(err))
		return nil, err
	}
	return user, nil
}

func ListUsers(c core.Context, page, pageSize int) (users []*dto.User, total int64, err error) {
	users = make([]*dto.User, 0)
	tx := db.Begin(&sql.TxOptions{ReadOnly: true}).WithContext(c.RequestContext())
	tx.Order("created_at DESC")
	if pageSize >= 0 {
		offsetValue := page * pageSize
		tx.Limit(pageSize).Offset(offsetValue)
	}
	if err = tx.Find(&users).Error; err != nil {
		logging.Error("failed to list users", zap.Error(err))
		return nil, 0, err
	}

	if err = db.WithContext(c.RequestContext()).Model(&dto.User{}).Count(&total).Error; err != nil {
		return
	}
	return
}

func GetUserById(c core.Context, id int64) (*dto.User, error) {
	user := new(dto.User)
	if err := db.WithContext(c.RequestContext()).Where("id=?", id).First(user).Error; err != nil {
		if gorm.IsRecordNotFoundError(err) {
			return nil, nil
		}
		return nil, err
	}
	return user, nil
}

func UpdateUserPass(c core.Context, id int64, password string) error {
	if err := db.WithContext(c.RequestContext()).Where("id=?", id).
		Update("password", pass.GenerateHashPassword(password)).Error; err != nil {
		return err
	}
	return nil
}

func ListRoles(c core.Context, page, pageSize int) (roles []*dto.Role, total int64, err error) {
	roles = make([]*dto.Role, 0)
	tx := db.Begin(&sql.TxOptions{ReadOnly: true}).WithContext(c.RequestContext())
	tx.Order("created_at DESC")
	if pageSize >= 0 {
		offsetValue := page * pageSize
		tx.Limit(pageSize).Offset(offsetValue)
	}
	if err = tx.Find(&roles).Error; err != nil {
		logging.Error("failed to list roles", zap.Error(err))
		return nil, 0, err
	}

	if err = db.WithContext(c.RequestContext()).
		Model(&dto.Role{}).Count(&total).Error; err != nil {
		return
	}
	return
}

func GetRoleById(c core.Context, id int64) (*dto.Role, error) {
	role := new(dto.Role)
	if err := db.WithContext(c.RequestContext()).Where("id=?", id).First(role).Error; err != nil {
		if gorm.IsRecordNotFoundError(err) {
			return nil, nil
		}
		return nil, err
	}
	return role, nil
}
