package db

import (
	"backend_scratch/internal/core"
	"backend_scratch/internal/db/dto"
	"backend_scratch/pkg/logging"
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

func ListUsers(c core.Context, marker string, limit int) (users []*dto.User, total int64, err error) {
	users = make([]*dto.User, 0)
	if err = db.WithContext(c.RequestContext()).Where("id>?", marker).Order("created_at DESC").
		Limit(limit).Find(&users).Error; err != nil {
		return
	}
	if err = db.Model(&dto.User{}).Where("id>?", marker).Count(&total).Error; err != nil {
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
