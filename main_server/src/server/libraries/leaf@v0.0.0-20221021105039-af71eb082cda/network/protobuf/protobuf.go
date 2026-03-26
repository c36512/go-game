package protobuf

import (
	"fmt"
	"math"
	"errors"
	"reflect"
	"encoding/binary"

	"github.com/name5566/leaf/log"
	"github.com/name5566/leaf/chanrpc"

	"google.golang.org/protobuf/proto"
)

// -------------------------
// | id | protobuf message |
// -------------------------
type Processor struct {
	littleEndian bool
	msgInfo      []*MsgInfo
	msgID        map[reflect.Type]uint16
}

type MsgInfo struct {
	msgType       reflect.Type
	msgRouter     *chanrpc.Server
	msgHandler    MsgHandler
	msgRawHandler MsgHandler
}

type MsgHandler func([]interface{})

type MsgRaw struct {
	msgID      uint16
	msgRawData []byte
}

func NewProcessor() *Processor {
	p := new(Processor)
	p.littleEndian = false
	p.msgID = make(map[reflect.Type]uint16)
	return p
}

// It's dangerous to call the method on routing or marshaling (unmarshaling)
func (p *Processor) SetByteOrder(littleEndian bool) {
	p.littleEndian = littleEndian
}

// It's dangerous to call the method on routing or marshaling (unmarshaling)
func (p *Processor) Register(msg proto.Message) uint16 {
	msgType := reflect.TypeOf(msg)
	if msgType == nil || msgType.Kind() != reflect.Ptr {
		log.Fatal("protobuf message pointer required")
	}
	if _, ok := p.msgID[msgType]; ok {
		log.Fatal("message %s is already registered", msgType)
	}
	if len(p.msgInfo) >= math.MaxUint16 {
		log.Fatal("too many protobuf messages (max = %v)", math.MaxUint16)
	}

	i := new(MsgInfo)
	i.msgType = msgType
	p.msgInfo = append(p.msgInfo, i)
	id := uint16(len(p.msgInfo) - 1)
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
func (p *Processor) SetRawHandler(id uint16, msgRawHandler MsgHandler) {
	if id >= uint16(len(p.msgInfo)) {
		log.Fatal("message id %v not registered", id)
	}

	p.msgInfo[id].msgRawHandler = msgRawHandler
}

// goroutine safe
func (p *Processor) Route(msg interface{}, userData interface{}) error {
	// raw
	if msgRaw, ok := msg.(MsgRaw); ok {
		if msgRaw.msgID >= uint16(len(p.msgInfo)) {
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
	var id uint16
	if p.littleEndian {
		id = binary.LittleEndian.Uint16(data)
	} else {
		id = binary.BigEndian.Uint16(data)
	}
	if id >= uint16(len(p.msgInfo)) {
		return nil, fmt.Errorf("message id %v not registered", id)
	}

	// msg
	i := p.msgInfo[id]
	if i.msgRawHandler != nil {
		return MsgRaw{id, data[2:]}, nil
	} else {
		msg := reflect.New(i.msgType.Elem()).Interface()
		// return msg, proto.UnmarshalMerge(data[2:], msg.(proto.Message))

		return msg, proto.Unmarshal( data[2:], msg.(proto.Message) )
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

	id := make([]byte, 2)
	if p.littleEndian {
		binary.LittleEndian.PutUint16(id, _id)
	} else {
		binary.BigEndian.PutUint16(id, _id)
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
const header_size = 10    // 协议头长度固定为 10 字节
const ver = 0    // 版本号
const check = 0    // 校验
const heartbeat_size = 8    // 8 字节头 => 心跳包

/*
cmd_configs 指令对，按注册顺序，ID 自增
ID 0 => main_cmd 1, sub_cmd 11
ID 1 => main_cmd 2, sub_cmd 21
*/
var cmd_configs = []struct {
	main_cmd uint16
	sub_cmd uint16
}{}

type ProcessorCustom struct {
	little_endian bool
	msg_info []*MsgInfoCustom
	msg_id map[reflect.Type]uint16
	cmd_to_id_map map[uint32]uint16    // 反向映射逻辑 => key 为 (main << 16 | sub)，value 为自增 ID
}

type MsgInfoCustom struct {
	msg_type reflect.Type
	msg_router *chanrpc.Server
	msg_handler MsgHandlerCustom
	msg_raw_handler MsgHandlerCustom
	main_cmd uint16
	sub_cmd uint16
}

type MsgHandlerCustom func([]any)

type MsgRawCustom struct {
	main_cmd uint16
	sub_cmd uint16
	msg_raw_data []byte
}

func (processor *ProcessorCustom) id_to_cmd(id uint16) (uint16, uint16) {    // 内部映射逻辑 => 从配置表，根据自增 ID ，获取对应 main_cmd 与 sub_cmd
	if int(id) < len(cmd_configs) {
		return cmd_configs[id].main_cmd, cmd_configs[id].sub_cmd
	}

	return id >> 8, id & 0xFF    // 如果超出预定义范围，默认采用高低位拆分方案，作为兜底
}

func (processor *ProcessorCustom) cmd_to_id(main uint16, sub uint16) (uint16, bool) {    // 逆向映射逻辑 => 位运算组合 key ，从 map 查找索引 ID
	key := uint32(main) << 16 | uint32(sub)
	id, ok := processor.cmd_to_id_map[key]

	return id, ok
}

func NewProcessorCustom() *ProcessorCustom {
	processor := new(ProcessorCustom)
	// processor.little_endian = false
	processor.little_endian = true    // 小端序
	processor.msg_id = make(map[reflect.Type]uint16)
	processor.cmd_to_id_map = make(map[uint32]uint16)

	return processor
}

func (processor *ProcessorCustom) SetByteOrder(little_endian bool) {    // 设置字节序
	processor.little_endian = little_endian
}

// Register 协议注册函数，显式传入 main_cmd 和 sub_cmd 指令
func (processor *ProcessorCustom) Register(msg proto.Message, main_cmd uint16, sub_cmd uint16) uint16 {
	msg_type := reflect.TypeOf(msg)

	if nil == msg_type || msg_type.Kind() != reflect.Pointer {
		log.Debug("My: protobuf message pointer required")
	}

	if _, ok := processor.msg_id[msg_type]; ok {
		log.Debug("My: message %s is already registered", msg_type)
	}

	if _, exists := processor.cmd_to_id(main_cmd, sub_cmd); exists {    // 检查该指令对是否已被占用
		log.Debug("My: main_cmd => %v , sub_cmd => %v 已被注册过", main_cmd, sub_cmd)
	}

	if len(processor.msg_info) >= math.MaxUint16 {
		log.Debug("My: too many protobuf messages")
	}

	cmd_configs = append(cmd_configs, struct {    // 将配置动态添加到 cmd_configs 切片中，保持索引一致
		main_cmd uint16
		sub_cmd uint16
	}{main_cmd, sub_cmd})

	id := uint16( len(processor.msg_info) )    // 获取分配的 ID ，即当前 msg_info 的长度

	msg_info_custom := new(MsgInfoCustom)
	msg_info_custom.msg_type = msg_type
	msg_info_custom.main_cmd = main_cmd
	msg_info_custom.sub_cmd = sub_cmd

	processor.msg_info = append(processor.msg_info, msg_info_custom)    // 填充映射表
	processor.msg_id[msg_type] = id
	processor.cmd_to_id_map[ uint32(main_cmd) << 16 | uint32(sub_cmd) ] = id

	log.Debug("My: main_cmd => %v , sub_cmd => %v 注册已成功", main_cmd, sub_cmd)

	return id
}

func (processor *ProcessorCustom) SetRouter(msg proto.Message, msg_router *chanrpc.Server) {    // 设置消息路由
	msg_type := reflect.TypeOf(msg)
	id, ok := processor.msg_id[msg_type]

	if !ok {
		log.Debug("My: message %s not registered", msg_type)
	}

	processor.msg_info[id].msg_router = msg_router
}

func (processor *ProcessorCustom) SetHandler(msg proto.Message, msg_handler MsgHandlerCustom) {    // 设置消息处理者
	msg_type := reflect.TypeOf(msg)
	id, ok := processor.msg_id[msg_type]

	if !ok {
		log.Debug("My: message %s not registered", msg_type)
	}

	processor.msg_info[id].msg_handler = msg_handler
}

func (processor *ProcessorCustom) SetRawHandler(id uint16, msg_raw_handler MsgHandlerCustom) {    // 设置原始处理者
	if id >= uint16( len(processor.msg_info) ) {
		log.Debug("My: message id %v not registered", id)
	}

	processor.msg_info[id].msg_raw_handler = msg_raw_handler
}

func (processor *ProcessorCustom) Route(msg any, user_data any) error {    // 路由 ，goroutine safe
	if msg_raw, ok := msg.(MsgRawCustom); ok {    // raw 处理
		id, ok := processor.cmd_to_id(msg_raw.main_cmd, msg_raw.sub_cmd)

		if !ok {
			log.Debug("My: main_cmd => %v , sub_cmd => %v not registered", msg_raw.main_cmd, msg_raw.sub_cmd)

			return fmt.Errorf("My: main_cmd => %v , sub_cmd => %v not registered", msg_raw.main_cmd, msg_raw.sub_cmd)
		}

		msg_info_custom := processor.msg_info[id]

		if nil != msg_info_custom.msg_raw_handler {
			msg_info_custom.msg_raw_handler( []any{msg_raw.main_cmd, msg_raw.sub_cmd, msg_raw.msg_raw_data, user_data} )
		}

		return nil
	}

	msg_type := reflect.TypeOf(msg)    // 处理 Protobuf 
	id, ok := processor.msg_id[msg_type]

	if !ok {
		log.Debug("My: message %s not registered", msg_type)

		return fmt.Errorf("My: message %s not registered", msg_type)
	}

	msg_info_custom := processor.msg_info[id]

	if nil != msg_info_custom.msg_handler {
		msg_info_custom.msg_handler( []any{msg, user_data} )
	}

	if nil != msg_info_custom.msg_router {
		msg_info_custom.msg_router.Go(msg_info_custom.msg_type, msg, user_data)
	}

	return nil
}

func (processor *ProcessorCustom) Marshal(msg any) ( [][]byte, error ) {    // 编码 ，goroutine safe
	msg_type := reflect.TypeOf(msg)
	id, ok := processor.msg_id[msg_type]

	if !ok {
		log.Debug("My: message %s not registered", msg_type)

		return nil, fmt.Errorf("My: message %s not registered", msg_type)
	}

	msg_info_custom := processor.msg_info[id]
	data, error_proto := proto.Marshal( msg.(proto.Message) )

	if nil != error_proto {
		return nil, error_proto
	}

	var header []byte

	if (5 == msg_info_custom.main_cmd) && (0 == msg_info_custom.sub_cmd) {    // 心跳包
		header = make( []byte, heartbeat_size )
		var byte_order binary.ByteOrder = binary.BigEndian

		if processor.little_endian {
			byte_order = binary.LittleEndian
		}

		header[0] = 5    // 版本号 => 5 ，心跳包专用
		header[1] = check    // 校验

		packet_size := uint16(heartbeat_size)
		byte_order.PutUint16(header[2:4], packet_size)
		byte_order.PutUint16(header[4:6], 0)    // 主指令 => 0 ，次指令 => 0 ，心跳包专用
		byte_order.PutUint16(header[6:8], msg_info_custom.sub_cmd)
	} else {
		header = make( []byte, header_size )
		var byte_order binary.ByteOrder = binary.BigEndian

		if processor.little_endian {
			byte_order = binary.LittleEndian
		}

		header[0] = ver    // 版本号
		header[1] = check    // 校验

		packet_size := uint16( header_size + len(data) )
		byte_order.PutUint16(header[2:4], packet_size)
		byte_order.PutUint16(header[4:6], msg_info_custom.main_cmd)
		byte_order.PutUint16(header[6:8], msg_info_custom.sub_cmd)
		byte_order.PutUint16( header[8:10], uint16( len(data) ) )
	}

	// log.Debug("My: 编码的命令，msg_info_custom.main_cmd => %v , msg_info_custom.sub_cmd => %v", 
	//           msg_info_custom.main_cmd, msg_info_custom.sub_cmd)

	return [][]byte{header, data}, nil
}

func (processor *ProcessorCustom) Unmarshal(data []byte) (any, error) {    // 解码 ，goroutine safe
	if ( header_size > len(data) ) && ( heartbeat_size != len(data) ) {    // heartbeat_size 字节头 => 心跳包
		log.Debug("My: data too short")

		return nil, errors.New("My: data too short")
	}

	var byte_order binary.ByteOrder = binary.BigEndian

	if processor.little_endian {
		byte_order = binary.LittleEndian
	}

	// 解析 => | ver(1) | check(1) | packet_size(2) | main_cmd(2) | sub_cmd(2) | body_len(2) |
	main_cmd := byte_order.Uint16( data[4:6] )
	sub_cmd := byte_order.Uint16( data[6:8] )
	body_len := byte_order.Uint16( data[8:10] )

	if ( header_size + int(body_len) > len(data) ) && ( heartbeat_size != len(data) ) {    // heartbeat_size 字节头 => 心跳包
		log.Debug("My: protobuf body data too short")

		return nil, errors.New("protobuf body data too short")
	}

	id, ok := processor.cmd_to_id(main_cmd, sub_cmd)

	if !ok {
		log.Debug("My: main_cmd => %v , sub_cmd => %v not registered", main_cmd, sub_cmd)

		return nil, fmt.Errorf("My: main_cmd => %v , sub_cmd => %v not registered", main_cmd, sub_cmd)
	} else {
		// log.Debug("My: 解码的命令，main_cmd => %v , sub_cmd => %v", main_cmd, sub_cmd)
	}

	msg_info_custom := processor.msg_info[id]
	body := data[ header_size : header_size + int(body_len) ]

	if nil != msg_info_custom.msg_raw_handler {
		return MsgRawCustom{main_cmd, sub_cmd, body}, nil
	}

	msg := reflect.New( msg_info_custom.msg_type.Elem() ).Interface()

	return msg, proto.Unmarshal( body, msg.(proto.Message) )
}

func (processor *ProcessorCustom) Range( f func(id uint16, t reflect.Type) ) {    // Goroutine safe
	for id, msg_info_custom := range processor.msg_info {
		f(uint16(id), msg_info_custom.msg_type)
	}
}