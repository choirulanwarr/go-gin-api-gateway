package helper

import "gorm.io/gorm"

type PaginationParam struct {
	Page   int    `form:"page" validate:"min=1"`
	Limit  int    `form:"limit" validate:"min=1"`
	Search string `form:"search"`
}

func Paginate(limit int, page int, query *gorm.DB) (*gorm.DB, int64, error) {
	var count int64

	err := query.Count(&count).Error
	if err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit

	query = query.Offset(offset).Limit(limit)

	return query, count, nil
}
