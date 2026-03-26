package protobuf

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"reflect"

	"github.com/name5566/leaf/chanrpc"
	"github.com/name5566/leaf/log"
	"google.golang.org/protobuf/proto"
)

// -------------------------
// | id | protobuf message |
// -------------------------
type Processor struct {
	littleEndian bool
	msgInfo      map[uint32]*MsgInfo
	msgID        map[reflect.Type]uint32
}

type MsgInfo struct {
	msgType       reflect.Type
	msgRouter     *chanrpc.Server
	msgHandler    MsgHandler
	msgRawHandler MsgHandler
}

type MsgHandler func([]interface{})

type MsgRaw struct {
	msgID      uint32
	msgRawData []byte
}

func NewProcessor() *Processor {
	p := new(Processor)
	p.littleEndian = false
	p.msgID = make(map[reflect.Type]uint32)
	p.msgInfo = make(map[uint32]*MsgInfo)
	return p
}

// It's dangerous to call the method on routing or marshaling (unmarshaling)
func (p *Processor) SetByteOrder(littleEndian bool) {
	p.littleEndian = littleEndian
}

// It's dangerous to call the method on routing or marshaling (unmarshaling)
func (p *Processor) Register(mainCmd, subCmd uint16, msg proto.Message) uint32 {
	msgType := reflect.TypeOf(msg)
	if msgType == nil || msgType.Kind() != reflect.Ptr {
		log.Fatal("protobuf message pointer required")
	}
	if _, ok := p.msgID[msgType]; ok {
		log.Fatal("message %s is already registered", msgType)
	}

	i := new(MsgInfo)
	i.msgType = msgType
	id := uint32(mainCmd)<<16 + uint32(subCmd)
	p.msgInfo[id] = i
	p.msgID[msgType] = id
	return id
}

// It's dangerous to call the method on routing or marshaling (unmarshaling)
func (p *Processor) SetRouter(msg proto.Message, msgRouter *chanrpc.Server) {
	msgType := reflect.TypeOf(msg)
	id, ok := p.msgID[msgType]
	if !ok {
		log.Fatal("message %s not registered", msgType)
	}

	p.msgInfo[id].msgRouter = msgRouter
}

// It's dangerous to call the method on routing or marshaling (unmarshaling)
func (p *Processor) SetHandler(msg proto.Message, msgHandler MsgHandler) {
	msgType := reflect.TypeOf(msg)
	id, ok := p.msgID[msgType]
	if !ok {
		log.Fatal("message %s not registered", msgType)
	}

	p.msgInfo[id].msgHandler = msgHandler
}

// It's dangerous to call the method on routing or marshaling (unmarshaling)
func (p *Processor) SetRawHandler(id uint32, msgRawHandler MsgHandler) {
	if _, ok := p.msgInfo[id]; !ok {
		log.Fatal("message id %v not registered", id)
	}

	p.msgInfo[id] = &MsgInfo{
		msgHandler: msgRawHandler,
	}
}

// goroutine safe
func (p *Processor) Route(msg interface{}, userData interface{}) error {
	// raw
	if msgRaw, ok := msg.(MsgRaw); ok {
		if msgRaw.msgID >= uint32(len(p.msgInfo)) {
			return fmt.Errorf("message id %v not registered", msgRaw.msgID)
		}
		i := p.msgInfo[msgRaw.msgID]
		if i.msgRawHandler != nil {
			i.msgRawHandler([]interface{}{msgRaw.msgID, msgRaw.msgRawData, userData})
		}
		return nil
	}

	// protobuf
	msgType := reflect.TypeOf(msg)
	id, ok := p.msgID[msgType]
	if !ok {
		return fmt.Errorf("message %s not registered", msgType)
	}
	i := p.msgInfo[id]
	if i.msgHandler != nil {
		i.msgHandler([]interface{}{msg, userData})
	}
	if i.msgRouter != nil {
		i.msgRouter.Go(msgType, msg, userData)
	}
	return nil
}

// goroutine safe
func (p *Processor) Unmarshal(data []byte) (interface{}, error) {
	if len(data) < 2 {
		return nil, errors.New("protobuf data too short")
	}

	// id
	var id uint32
	if p.littleEndian {
		id = uint32(binary.LittleEndian.Uint16(data[4:]))<<16 + uint32(binary.LittleEndian.Uint16(data[6:]))
	} else {
		id = uint32(binary.BigEndian.Uint16(data[4:]))<<16 + uint32(binary.BigEndian.Uint16(data[6:]))
	}
	/*
		if id >= uint16(len(p.msgInfo)) {
			return nil, fmt.Errorf("message id %v not registered", id)
		}
	*/

	// msg
	i := p.msgInfo[id]
	if i.msgRawHandler != nil {
		return MsgRaw{id, data[10:]}, nil
	} else {
		msg := reflect.New(i.msgType.Elem()).Interface()
		return msg, proto.Unmarshal(data[10:], msg.(proto.Message))
	}
}

// goroutine safe
func (p *Processor) Marshal(msg interface{}) ([][]byte, error) {
	msgType := reflect.TypeOf(msg)

	// id
	_id, ok := p.msgID[msgType]
	if !ok {
		err := fmt.Errorf("message %s not registered", msgType)
		return nil, err
	}

	id := make([]byte, 10)
	hi := uint16(_id >> 16)
	lo := uint16(_id & 0xffff)

	if p.littleEndian {
		binary.LittleEndian.PutUint16(id[4:], hi)
		binary.LittleEndian.PutUint16(id[6:], lo)
	} else {
		binary.BigEndian.PutUint16(id[4:], hi)
		binary.BigEndian.PutUint16(id[6:], lo)
	}

	// data
	data, err := proto.Marshal(msg.(proto.Message))
	return [][]byte{id, data}, err
}

// goroutine safe
func (p *Processor) Range(f func(id uint16, t reflect.Type)) {
	for id, i := range p.msgInfo {
		f(uint16(id), i.msgType)
	}
}

/*
自定义协议
| ver(1) | check(1) | packet_size(2,LE) | main_cmd(2,LE) | sub_cmd(2,LE) | body_len(2,LE) | protobuf message |
协议说明 =>
8字节 ver(1)|check(1)|packet_size(2,LE)|main_cmd(2,LE)|sub_cmd(2,LE)
紧跟 body_len(2,LE) + body(body_len)
packet_sz == 8 + 2 + body_len
标识 LE => 小端序读写
8 字节头 => 心跳包
*/
const HeaderSize = 10    // 协议头长度固定为 10 字节
const ver = 0            // 版本号
const check = 0          // 校验
const heartbeat_size = 8 // 8 字节头 => 心跳包

/*
CmdConfig 自动添加了，注册顺序对应的指令对
ID 0 => main_cmd 1, sub_cmd 11
ID 1 => main_cmd 2, sub_cmd 21
*/
var cmdConfigs = []struct {
	main_cmd uint16
	sub_cmd  uint16
}{}

type ProcessorCustom struct {
	littleEndian bool
	msgInfo      []*MsgInfoCustom
	msgID        map[reflect.Type]uint16
	cmdToIDMap   map[uint32]uint16 // 反向映射逻辑 => key 为 (main << 16 | sub)，value 为自增 ID
}

type MsgInfoCustom struct {
	msgType       reflect.Type
	msgRouter     *chanrpc.Server
	msgHandler    MsgHandlerCustom
	msgRawHandler MsgHandlerCustom
	mainCmd       uint16
	subCmd        uint16
}

type MsgHandlerCustom func([]interface{})

type MsgRawCustom struct {
	mainCmd    uint16
	subCmd     uint16
	msgRawData []byte
}

func NewProcessorCustom() *ProcessorCustom {
	p := new(ProcessorCustom)
	// p.littleEndian = false
	p.littleEndian = true // 小端序
	p.msgID = make(map[reflect.Type]uint16)
	p.cmdToIDMap = make(map[uint32]uint16)

	return p
}

func (p *ProcessorCustom) idToCmd(id uint16) (uint16, uint16) { // 内部映射逻辑 => 根据自增 ID 从预定义配置表，获取对应 main_cmd 与 sub_cmd
	if int(id) < len(cmdConfigs) {
		return cmdConfigs[id].main_cmd, cmdConfigs[id].sub_cmd
	}

	return id >> 8, id & 0xFF // 如果超出预定义范围，默认采用高低位拆分方案（作为兜底）
}

func (p *ProcessorCustom) cmdToID(main uint16, sub uint16) (uint16, bool) { // 逆向映射逻辑 => 通过位运算组合 key ，从 map 快速查找索引 ID
	key := uint32(main)<<16 | uint32(sub)
	id, ok := p.cmdToIDMap[key]

	return id, ok
}

func (p *ProcessorCustom) SetByteOrder(littleEndian bool) {
	p.littleEndian = littleEndian
}

// Register 注册协议，显式传入 main_cmd 和 sub_cmd 指令号
func (p *ProcessorCustom) Register(msg proto.Message, main_cmd uint16, sub_cmd uint16) uint16 {
	msgType := reflect.TypeOf(msg)

	if msgType == nil || msgType.Kind() != reflect.Ptr {
		log.Debug("My: protobuf message pointer required")
	}

	if _, ok := p.msgID[msgType]; ok {
		log.Debug("My: message %s is already registered", msgType)
	}

	if _, exists := p.cmdToID(main_cmd, sub_cmd); exists { // 检查该指令对是否已被占用
		// log.Debug("My: cmd %v-%v is already registered", main_cmd, sub_cmd)
		log.Debug("My: main_cmd => %v , sub_cmd => %v 已被注册过 \n", main_cmd, sub_cmd)
	}

	if len(p.msgInfo) >= math.MaxUint16 {
		log.Debug("My: too many protobuf messages")
	}

	cmdConfigs = append(cmdConfigs, struct { // 将配置动态添加到 cmdConfigs 切片中，保持索引一致
		main_cmd uint16
		sub_cmd  uint16
	}{main_cmd, sub_cmd})

	id := uint16(len(p.msgInfo)) // 获取分配的 ID（即当前 msgInfo 的长度）

	i := new(MsgInfoCustom)
	i.msgType = msgType
	i.mainCmd = main_cmd
	i.subCmd = sub_cmd

	p.msgInfo = append(p.msgInfo, i) // 填充映射表
	p.msgID[msgType] = id
	p.cmdToIDMap[uint32(main_cmd)<<16|uint32(sub_cmd)] = id

	log.Debug("My: main_cmd => %v , sub_cmd => %v 注册已成功 \n", main_cmd, sub_cmd)

	return id
}

func (p *ProcessorCustom) SetRouter(msg proto.Message, msgRouter *chanrpc.Server) { // 设置消息路由
	msgType := reflect.TypeOf(msg)
	id, ok := p.msgID[msgType]

	if !ok {
		log.Debug("My: message %s not registered", msgType)
	}

	p.msgInfo[id].msgRouter = msgRouter
}

func (p *ProcessorCustom) SetHandler(msg proto.Message, msgHandler MsgHandlerCustom) { // 设置消息处理者
	msgType := reflect.TypeOf(msg)
	id, ok := p.msgID[msgType]

	if !ok {
		log.Debug("My: message %s not registered", msgType)
	}

	p.msgInfo[id].msgHandler = msgHandler
}

func (p *ProcessorCustom) SetRawHandler(id uint16, msgRawHandler MsgHandlerCustom) {
	if id >= uint16(len(p.msgInfo)) {
		log.Debug("My: message id %v not registered", id)
	}

	p.msgInfo[id].msgRawHandler = msgRawHandler
}

func (p *ProcessorCustom) Route(msg interface{}, userData interface{}) error { // goroutine safe ，路由
	if msgRaw, ok := msg.(MsgRawCustom); ok { // raw 处理
		id, ok := p.cmdToID(msgRaw.mainCmd, msgRaw.subCmd)

		if !ok {
			// return fmt.Errorf("My: cmd %v-%v not registered", msgRaw.mainCmd, msgRaw.subCmd)
			log.Debug("My: mainCmd => %v , subCmd => %v not registered", msgRaw.mainCmd, msgRaw.subCmd)
		}

		i := p.msgInfo[id]

		if i.msgRawHandler != nil {
			i.msgRawHandler([]interface{}{msgRaw.mainCmd, msgRaw.subCmd, msgRaw.msgRawData, userData})
		}

		return nil
	}

	msgType := reflect.TypeOf(msg) // protobuf 处理
	id, ok := p.msgID[msgType]

	if !ok {
		return fmt.Errorf("My: message %s not registered", msgType)
	}

	i := p.msgInfo[id]

	if i.msgHandler != nil {
		i.msgHandler([]interface{}{msg, userData})
	}

	if i.msgRouter != nil {
		i.msgRouter.Go(i.msgType, msg, userData)
	}

	return nil
}

func (p *ProcessorCustom) Unmarshal(data []byte) (interface{}, error) { // goroutine safe ，解码
	if (HeaderSize > len(data)) && (heartbeat_size != len(data)) { // heartbeat_size 字节头 => 心跳包
		// return nil, errors.New("data too short")
		log.Debug("My: data too short")
	}

	var byteOrder binary.ByteOrder = binary.BigEndian

	if p.littleEndian {
		byteOrder = binary.LittleEndian
	}

	// 解析: | ver(1) | check(1) | packet_size(2) | main_cmd(2) | sub_cmd(2) | body_len(2) |
	mainCmd := byteOrder.Uint16(data[4:6])
	subCmd := byteOrder.Uint16(data[6:8])
	bodyLen := byteOrder.Uint16(data[8:10])

	if (HeaderSize+int(bodyLen) > len(data)) && (heartbeat_size != len(data)) { // heartbeat_size 字节头 => 心跳包
		// return nil, errors.New("protobuf body data too short")
		log.Debug("My: protobuf body data too short")
	}

	id, ok := p.cmdToID(mainCmd, subCmd)

	if !ok {
		// return nil, fmt.Errorf("My: cmd %v-%v not registered", mainCmd, subCmd)
		log.Debug("My: mainCmd => %v , subCmd => %v not registered", mainCmd, subCmd)
	} else {
		// log.Debug("My: 解码的命令，mainCmd => %v , subCmd => %v", mainCmd, subCmd)
	}

	i := p.msgInfo[id]
	body := data[HeaderSize : HeaderSize+int(bodyLen)]

	if i.msgRawHandler != nil {
		return MsgRawCustom{mainCmd, subCmd, body}, nil
	}

	msg := reflect.New(i.msgType.Elem()).Interface()

	return msg, proto.Unmarshal(body, msg.(proto.Message))
}

func (p *ProcessorCustom) Marshal(msg interface{}) ([][]byte, error) { // goroutine safe ，编码
	msgType := reflect.TypeOf(msg)
	id, ok := p.msgID[msgType]

	if !ok {
		return nil, fmt.Errorf("My: message %s not registered", msgType)
	}

	msg_info := p.msgInfo[id]
	data, err := proto.Marshal(msg.(proto.Message))

	if err != nil {
		return nil, err
	}

	var header []byte

	if (5 == msg_info.mainCmd) && (0 == msg_info.subCmd) { // 心跳包
		header = make([]byte, heartbeat_size)
		var byteOrder binary.ByteOrder = binary.BigEndian

		if p.littleEndian {
			byteOrder = binary.LittleEndian
		}

		header[0] = 5     // 版本号 => 5 ，心跳包专用
		header[1] = check // 校验

		packetSize := uint16(heartbeat_size)
		byteOrder.PutUint16(header[2:4], packetSize)
		byteOrder.PutUint16(header[4:6], 0) // 主指令 => 0 ，次指令 => 0 ，心跳包专用
		byteOrder.PutUint16(header[6:8], msg_info.subCmd)
	} else {
		header = make([]byte, HeaderSize)
		var byteOrder binary.ByteOrder = binary.BigEndian

		if p.littleEndian {
			byteOrder = binary.LittleEndian
		}

		header[0] = ver   // 版本号
		header[1] = check // 校验

		packetSize := uint16(HeaderSize + len(data))
		byteOrder.PutUint16(header[2:4], packetSize)
		byteOrder.PutUint16(header[4:6], msg_info.mainCmd)
		byteOrder.PutUint16(header[6:8], msg_info.subCmd)
		byteOrder.PutUint16(header[8:10], uint16(len(data)))
	}

	// log.Debug("My: 编码的命令，msg_info.mainCmd => %v , msg_info.subCmd => %v", msg_info.mainCmd, msg_info.subCmd)

	return [][]byte{header, data}, nil
}

func (p *ProcessorCustom) Range(f func(id uint16, t reflect.Type)) {
	for id, i := range p.msgInfo {
		f(uint16(id), i.msgType)
	}
}
