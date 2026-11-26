package middleware

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"soybean-backend/common/database"
)

func WithContextDB(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set(database.OrmKey, db.WithContext(c.Request.Context()))
		c.Next()
	}
}
