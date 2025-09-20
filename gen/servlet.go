package gen

import (
	gin "github.com/gin-gonic/gin"
	filter "github.com/wanjm/gosdemo/filter"
	schema "github.com/wanjm/gosdemo/sys/schema"
)

func cJSON(c *gin.Context, code int, response any) {
	c.JSON(code, response)
}

func getErrorCode(err error) (int, string) {
	if err == nil {
		return 0, ""
	}
	var errorCode int
	var errMessage = err.Error()
	if basicError, ok := err.(Coder); ok {
		errorCode = basicError.GetErrorCode()
	} else {
		errorCode = 1
	}
	return errorCode, errMessage
}

type Coder interface {
	GetErrorCode() int
}

func filter_filter_CheckToken(c *gin.Context) {
	res := filter.CheckToken(c, &c.Request)
	errorCode, errMessage := getErrorCode(res)
	if errorCode != 0 {
		cJSON(c, 200, Response{
			Code:    errorCode,
			Message: errMessage,
		})
		c.Abort()
	}
}
func init_servlet_biz_User_router(engine *gin.Engine) {
	receiver := __global__0
	engine.POST("user/say_hello", func(c *gin.Context) {

		request := &schema.Hello{
			Age: 10,
		}

		// 利用gin的自动绑定功能，将请求内容绑定到request对象上；兼容get,post等情况
		if err := c.ShouldBind(request); err != nil {
			cJSON(c, 200, Response{
				Code:    4,
				Message: "param error",
			})
			return
		}

		a, err := receiver.SayHello(c, request)

		var code = 200
		errorCode, errMessage := getErrorCode(err)
		cJSON(c, code, Response{
			Object:  a,
			Code:    errorCode,
			Message: errMessage,
		})
	})
	engine.POST("user/query/:Name", func(c *gin.Context) {

		request := &schema.Hello{
			Age: 10,
		}
		request.Name = c.Param("Name")

		// 利用gin的自动绑定功能，将请求内容绑定到request对象上；兼容get,post等情况
		if err := c.ShouldBind(request); err != nil {
			cJSON(c, 200, Response{
				Code:    4,
				Message: "param error",
			})
			return
		}

		a, err := receiver.QueryUser(c, request)

		var code = 200
		errorCode, errMessage := getErrorCode(err)
		cJSON(c, code, Response{
			Object:  a,
			Code:    errorCode,
			Message: errMessage,
		})
	})
	engine.POST("user/tk/get_info", filter_filter_CheckToken, func(c *gin.Context) {

		request := &schema.Hello{
			Age: 10,
		}

		// 利用gin的自动绑定功能，将请求内容绑定到request对象上；兼容get,post等情况
		if err := c.ShouldBind(request); err != nil {
			cJSON(c, 200, Response{
				Code:    4,
				Message: "param error",
			})
			return
		}

		a, err := receiver.GetInfo(c, request)

		var code = 200
		errorCode, errMessage := getErrorCode(err)
		cJSON(c, code, Response{
			Object:  a,
			Code:    errorCode,
			Message: errMessage,
		})
	})
}
