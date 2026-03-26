package utils

import (
	"net/http"

	"github.com/liangdas/mqant/gate"
	"github.com/liangdas/mqantserver/internal/constant"

	"github.com/gin-gonic/gin"
	basemodule "github.com/liangdas/mqant/module/base"
	"github.com/liangdas/mqantserver/protocol/pb"
	//"github.com/liangdas/mqantserver/webapp/middleware"
	"google.golang.org/protobuf/proto"
)

// Response 为 HTTP 提供统一返回格式
type Response struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data,omitempty"`
}

func ResponseSuccess(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code: 0,
		Msg:  "success",
		Data: data,
	})
}

func ResponseFail(c *gin.Context, code pb.ErrorCode, msg string) {
	c.JSON(http.StatusOK, Response{
		Code: int(code),
		Msg:  msg,
		Data: nil,
	})
}

// HttpCallRpcHelper 优雅的 RPC -> HTTP 处理助手
func HttpCallRpcHelper(c *gin.Context, app *basemodule.BaseModule, module, handler string, arg interface{}, target proto.Message) {
	session := GetSession(c)

	err := RpcResultParseTarget(app, module, handler, session, arg, target)
	if err != nil {
		if rpcErr, ok := err.(*RpcError); ok {
			ResponseFail(c, pb.ErrorCode(rpcErr.Result.Code), rpcErr.Result.Msg)
		} else {
			ResponseFail(c, pb.ErrorCode_SYSTEM_RPC_CALL_ERROR, err.Error())
		}
		return
	}

	ResponseSuccess(c, target)
}

func GetSession(c *gin.Context) gate.Session {
	if val, ok := c.Get(constant.GlobalSessionKey); ok {
		return val.(gate.Session)
	}
	return nil
}
