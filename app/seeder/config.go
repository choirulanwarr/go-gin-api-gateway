package seeder

import (
	"go-gin-api-gateway/app/constant"
	"go-gin-api-gateway/app/global"
	"go-gin-api-gateway/app/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func SeedConfigs(db *gorm.DB, config *global.EnvConfig) {
	configs := []model.Config{
		{
			ID:    1,
			Key:   constant.AppStatusKey,
			Value: config.AppStatus,
		},
	}

	db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "id"}},
		DoUpdates: clause.AssignmentColumns([]string{"key", "value"}),
	}).Create(&configs)
}
