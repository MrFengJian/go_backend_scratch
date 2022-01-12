package dto

import (
	"backend_scratch/pkg/snow_flake"
	"backend_scratch/pkg/timeutil"
	"github.com/jinzhu/gorm"
	"time"
)

type Base struct {
	Id        int64 `gorm:"primary_key"`
	CreatedAt time.Time
	UpdatedAt time.Time
	//现在保持硬删除
	DeletedAt *time.Time `sql:"index"`
}

func (b *Base) BeforeCreate(tx *gorm.DB) error {
	if b.Id == 0 {
		//scope.SetColumn("Id", common.GenerateId())
		b.Id = snow_flake.GenerateId()
	}
	if b.CreatedAt.IsZero() {
		b.CreatedAt = timeutil.GetUtcNow()
	}
	if b.UpdatedAt.IsZero() {
		b.UpdatedAt = timeutil.GetUtcNow()
	}
	return nil
}

type User struct {
	Base
	Username string `gorm:"varchar(64);index" json:"username"`
	Password string `json:"-"`
	State    int
	Role     string
}

type Version struct {
	Base
	Version int `json:"version"`
}

type Role struct {
	Base
	Name  string `gorm:"varchar(64);index"`
	State int
}
