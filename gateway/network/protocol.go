package network

import (
	"time"

	"github.com/liangdas/mqantserver/internal/handler"
)

const NET_PKT_HEAD_LEN = 10
const MaxPacketSize = 16 * 1024

func PackHead(mainCmd, subCmd uint16, bodyLen int) []byte {
	pkgLen := NET_PKT_HEAD_LEN + bodyLen
	data := make([]byte, NET_PKT_HEAD_LEN)

	data[0] = 1
	data[1] = 1

	data[2] = byte(pkgLen)
	data[3] = byte(pkgLen >> 8)

	data[4] = byte(mainCmd)
	data[5] = byte(mainCmd >> 8)

	data[6] = byte(subCmd)
	data[7] = byte(subCmd >> 8)

	data[8] = byte(bodyLen)
	data[9] = byte(bodyLen >> 8)

	return data
}

func UnpackNetData(data []byte) (*handler.NetPacket, bool) {
	if len(data) < NET_PKT_HEAD_LEN || len(data) > MaxPacketSize {
		return nil, false
	}

	pkgSize := int(uint16(data[2]) | uint16(data[3])<<8)
	if len(data) != pkgSize {
		return nil, false
	}

	mainCmd := uint16(data[4]) | uint16(data[5])<<8
	subCmd := uint16(data[6]) | uint16(data[7])<<8

	return &handler.NetPacket{
		MainCmd:   mainCmd,
		SubCmd:    subCmd,
		Body:      data[NET_PKT_HEAD_LEN:pkgSize],
		Timestamp: time.Now(),
	}, true
}
