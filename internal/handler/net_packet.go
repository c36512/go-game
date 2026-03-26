package handler

import (
	"time"
)

type NetPacket struct {
	MainCmd   uint16
	SubCmd    uint16
	Body      []byte
	Timestamp time.Time
}

func (pkt *NetPacket) GetMainCmd() uint16 {
	return pkt.MainCmd
}

func (pkt *NetPacket) GetSubCmd() uint16 {
	return pkt.SubCmd
}

func (pkt *NetPacket) GetBody() []byte {
	return pkt.Body
}
