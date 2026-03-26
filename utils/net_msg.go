package utils

import "encoding/binary"

/*
协议说明：
8字节 ver(1)|check(1)|packet_size(2,LE)|main_cmd(2,LE)|sub_cmd(2,LE)
紧跟 body_len(2,LE) + body(body_len)
packet_sz == 8 + 2 + body_len
*/

const NET_PKG_HEAD_LEN = 10

func UnpackNetData(data []byte) (uint16, uint16, []byte) {
	if len(data) < NET_PKG_HEAD_LEN {
		return 0, 0, nil
	}

	pkgSize := binary.LittleEndian.Uint16(data[2:4])
	if pkgSize < NET_PKG_HEAD_LEN || len(data) < int(pkgSize) {
		return 0, 0, nil
	}

	mainCmd := binary.LittleEndian.Uint16(data[4:6])
	subCmd := binary.LittleEndian.Uint16(data[6:8])

	return mainCmd, subCmd, data[NET_PKG_HEAD_LEN:pkgSize]
}

func GetNetPkgVer(data []byte) uint8 {
	return data[0]
}

func PackData(mainCmd, subCmd uint16, bodyLen uint16) []byte {
	head := make([]byte, 10)
	head[0] = 1
	head[1] = 1

	binary.LittleEndian.PutUint16(head[2:4], NET_PKG_HEAD_LEN+bodyLen)
	binary.LittleEndian.PutUint16(head[4:6], mainCmd)
	binary.LittleEndian.PutUint16(head[6:8], subCmd)
	binary.LittleEndian.PutUint16(head[8:10], bodyLen)
	return head
}
