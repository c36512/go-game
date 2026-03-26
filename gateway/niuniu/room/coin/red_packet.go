package coin

import (
	"github.com/liangdas/mqantserver/gateway/common"
	"github.com/liangdas/mqantserver/protocol/pb"
)

// ValidateSendRedPacket 校验房间内发红包请求的业务参数。
func ValidateSendRedPacket(senderUID int64, remainGold int32, req *pb.SendRedPacketReq, receiverExists bool) *pb.SendRedPacketRsp {
	rsp := &pb.SendRedPacketRsp{}
	if req != nil {
		rsp.Receiver = req.Receiver
		rsp.Amount = req.Amount
	}

	if senderUID <= 0 {
		rsp.Result = -1
		rsp.Msg = "玩家不存在"
		return rsp
	}
	if req == nil {
		rsp.Result = -6
		rsp.Msg = "请求不能为空"
		return rsp
	}
	if req.Receiver <= 0 {
		rsp.Result = -2
		rsp.Msg = "接收人不能为空"
		return rsp
	}
	if req.Receiver == senderUID {
		rsp.Result = -3
		rsp.Msg = "不能给自己发红包"
		return rsp
	}
	if req.Amount <= 0 {
		rsp.Result = -4
		rsp.Msg = "红包金额必须大于0"
		return rsp
	}
	if req.Amount > remainGold {
		rsp.Result = -7
		rsp.Msg = "红包金额不能大于剩余余额"
		return rsp
	}
	if !receiverExists {
		rsp.Result = -5
		rsp.Msg = "接收人不在房间内"
		return rsp
	}

	return rsp
}

// SendRedPacketAsync 发起资产服务请求，并把结果组装成房间层可直接回包/广播的数据。
func SendRedPacketAsync(senderUID int64, req *pb.SendRedPacketReq, done func(rsp *pb.SendRedPacketRsp, bro *pb.SendRedPacketBro)) {
	if req == nil || done == nil {
		return
	}

	receiverUID := req.Receiver
	amount := req.Amount

	go func() {
		rsp := &pb.SendRedPacketRsp{
			Receiver: receiverUID,
			Amount:   amount,
		}

		if err := common.SendRedPacket(senderUID, receiverUID, amount); err != nil {
			rsp.Result = 1
			rsp.Msg = err.Error()
			done(rsp, nil)
			return
		}

		done(rsp, &pb.SendRedPacketBro{
			Sender:   senderUID,
			Receiver: receiverUID,
			Amount:   amount,
		})
	}()
}
