package response

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

const (
	SuccessCode   = "0000"
	ParamsErrCode = 9001
	NormalErrCode = 1
	AuthErrCode   = 8889
)

type Resp[T any] struct {
	Code string `json:"code"`
	Msg  string `json:"msg"`
	Data T      `json:"data"`
}

type Page[T any] struct {
	Current int   `json:"current"`
	Size    int   `json:"size"`
	Total   int64 `json:"total"`
	Records T     `json:"records"`
}

func OK(c *gin.Context, data any, msg string) {
	c.JSON(http.StatusOK, Resp[any]{Code: SuccessCode, Msg: msg, Data: data})
}

func PageOK(c *gin.Context, current, size int, total int64, records any, msg string) {
	if total == 0 {
		records = []any{}
	}
	c.JSON(http.StatusOK, Resp[any]{
		Code: SuccessCode,
		Msg:  msg,
		Data: Page[any]{Current: current, Size: size, Total: total, Records: records},
	})
}

func Error(c *gin.Context, code int, msg string) {
	c.JSON(http.StatusOK, Resp[any]{Code: strconv.Itoa(code), Msg: msg, Data: nil})
}
