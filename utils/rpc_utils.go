package utils

import (
	"errors"
	"fmt"
	"reflect"

	"github.com/liangdas/mqant/gate"
	basemodule "github.com/liangdas/mqant/module/base"
	"github.com/liangdas/mqantserver/protocol/pb"
	"google.golang.org/protobuf/proto"
)

// RpcError 包装 pb.Result 使其支持 error 接口
type RpcError struct {
	Result *pb.Result
}

func (e *RpcError) Error() string {
	return e.Result.Msg
}

// RPCSuccess 快速返回成功结果
// data: 可以是 proto.Message 或 []byte
func RPCResultSuccess(data interface{}) ([]byte, string) {
	return RPCResult(pb.ErrorCode_SUCCESS, data)
}

// RPCFail 快速返回失败结果
// code: 具体的业务错误码
// err: 可选的自定义错误信息，如果不传则使用 code 对应的默认 Msg
func RPCResultFail(code pb.ErrorCode, err ...error) ([]byte, string) {
	return RPCResult(code, nil, err...)
}

// RPCResult 统一封装 rpc 返回值
func RPCResult(code pb.ErrorCode, data interface{}, err ...error) ([]byte, string) {
	var body []byte
	if data != nil {
		switch v := data.(type) {
		case proto.Message:
			b, e := proto.Marshal(v)
			if e != nil {
				return nil, fmt.Sprintf("RPCResult 序列化业务数据失败: %v", e)
			}
			if e == nil {
				body = b
			}
		case []byte:
			body = v
		}
	}

	msg := ""
	if len(err) > 0 && err[0] != nil {
		msg = err[0].Error()
	} else {
		msg = GetMsg(code)
	}

	res := &pb.Result{
		Code: int32(code),
		Msg:  msg,
		Data: body,
	}

	bin, marshalErr := proto.Marshal(res)
	if marshalErr != nil {
		return nil, marshalErr.Error()
	}
	return bin, ""
}

// RpcResultParseTarget 调用 rpc 并解析到 target 上
func RpcResultParseTarget(app *basemodule.BaseModule, module, handler string, session gate.Session, arg interface{}, target proto.Message) error {
	data, err := RpcResultParseByte(app, module, handler, session, arg)
	if err != nil {
		return err
	}

	if len(data) > 0 && target != nil {
		if err := proto.Unmarshal(data, target); err != nil {
			return fmt.Errorf("RpcResultParseTarget 反序列化业务数据失败: %v", err)
		}
	}
	return nil
}

// RpcResultParseByte 返回二进制流
func RpcResultParseByte(app *basemodule.BaseModule, module, handler string, session gate.Session, arg interface{}) ([]byte, error) {
	if msg, ok := arg.(proto.Message); ok {
		if err := proto.CheckInitialized(msg); err != nil {
			return nil, fmt.Errorf("RPC 请求参数不完整: %v", err)
		}
	}

	rawResp, errStr := app.RpcInvoke(module, handler, session, arg)
	if errStr != "" {
		return nil, errors.New(errStr)
	}

	var data []byte
	if rawResp != nil {
		v := reflect.ValueOf(rawResp)
		method := v.MethodByName("GetData")
		if method.IsValid() {
			data = method.Call(nil)[0].Bytes()
		} else if b, ok := rawResp.([]byte); ok {
			data = b
		}
	}

	if len(data) == 0 {
		return nil, nil
	}

	result := &pb.Result{}
	if err := proto.Unmarshal(data, result); err != nil {
		return nil, fmt.Errorf("Result 解析失败: %v", err)
	}

	// 💡 如果业务 Code 不成功，返回包装后的 RpcError
	if result.Code != int32(pb.ErrorCode_SUCCESS) {
		if result.Msg == "" {
			result.Msg = GetMsg(pb.ErrorCode(result.Code))
		}
		return nil, &RpcError{Result: result}
	}

	return result.Data, nil
}
