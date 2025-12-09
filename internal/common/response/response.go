package response

import (
	"net/http"

	"github.com/Wexyuan/rapid-go/internal/common/ecode"
	"github.com/gin-gonic/gin"
)

// Response 通用响应结构体
type Response struct {
	Code    int         `json:"code"`           // 状态码
	Message string      `json:"message"`        // 响应消息
	Data    interface{} `json:"data,omitempty"` // 响应数据
}

// HandleSuccess 成功响应处理函数
func HandleSuccess(ctx *gin.Context, data interface{}) {
	response := Response{
		Code:    200,
		Message: "success",
	}

	if data != nil {
		response.Data = data
	}

	ctx.JSON(http.StatusOK, response)
}

// HandleError 失败响应处理函数
func HandleError(ctx *gin.Context, httpCode int, errCode *ecode.ErrCode, data interface{}) {
	response := Response{
		Code:    errCode.Code,
		Message: errCode.Message,
	}

	if data != nil {
		response.Data = data
	}

	ctx.JSON(httpCode, response)
}
