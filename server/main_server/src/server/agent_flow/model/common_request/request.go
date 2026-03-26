package common_request

import "gorm.io/gorm"

func Paginate(pageI, pageSizeI *int32) func(db *gorm.DB) *gorm.DB {
	page, pageSize := 0, 0
	if pageI != nil {
		page = int(*pageI)
	}
	if pageSizeI != nil {
		pageSize = int(*pageSizeI)
	}
	return func(db *gorm.DB) *gorm.DB {
		if page <= 0 {
			page = 1
		}
		switch {
		case pageSize > 100:
			pageSize = 100
		case pageSize <= 0:
			pageSize = 10
		}
		offset := (page - 1) * pageSize
		return db.Offset(offset).Limit(pageSize)
	}
}
