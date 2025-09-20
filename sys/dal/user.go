package dal

import "gorm.io/gorm"

// @gos autogen
type UserDal struct {
	UserDb *gorm.DB
	BookDb *gorm.DB
}
