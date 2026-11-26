package jwt

import "github.com/gin-gonic/gin"

const UserIDKey = "soybean:userId"

func SetUserID(c *gin.Context, userID int) {
	c.Set(UserIDKey, userID)
}

func GetUserID(c *gin.Context) (int, bool) {
	value, exists := c.Get(UserIDKey)
	if !exists {
		return 0, false
	}
	userID, ok := value.(int)
	return userID, ok
}
