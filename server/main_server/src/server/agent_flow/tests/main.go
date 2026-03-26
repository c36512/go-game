package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"server/agent_flow/model"
	"server/msg"

	"github.com/gorilla/websocket"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

func main() {
	AddUserRelation()
}

func AddUserRelation() {
	db := Gorm()
	model.AddUserRelation(db, 13000002, 11000002)
}

const (
	HEADER_SIZE = 10

	MY_MAIN_CMD_REQUEST  = 1000
	MY_SUB_CMD_REQUEST   = 101
	MY_MAIN_CMD_RESPONSE = 1000
	MY_SUB_CMD_RESPONSE  = 102
)

func RunB() {
	wsURL := "ws://192.168.31.86:50044"

	// ❗关键：禁用代理（防止 7890）
	dialer := websocket.Dialer{
		Proxy: http.ProxyFromEnvironment,
	}

	conn, _, err := dialer.Dial(wsURL, nil)
	if err != nil {
		log.Fatal("ws dial failed:", err)
	}
	defer conn.Close()

	log.Println("My: WebSocket 已连接")

	// ========== 构造 protobuf body ==========
	req := &msg.AgentLevelListReq{
		UserId: proto.Int64(16000032),
	}

	bodyBytes, err := proto.Marshal(req)
	if err != nil {
		log.Fatal("proto marshal failed:", err)
	}

	bodyLen := len(bodyBytes)
	packetSize := HEADER_SIZE + bodyLen

	// ========== 构造完整 packet ==========
	buf := bytes.NewBuffer(make([]byte, 0, packetSize))

	// 协议头
	buf.WriteByte(1) // ver
	buf.WriteByte(0) // check

	_ = binary.Write(buf, binary.LittleEndian, uint16(packetSize))
	_ = binary.Write(buf, binary.LittleEndian, uint16(MY_MAIN_CMD_REQUEST))
	_ = binary.Write(buf, binary.LittleEndian, uint16(MY_SUB_CMD_REQUEST))
	_ = binary.Write(buf, binary.LittleEndian, uint16(bodyLen))

	// body
	buf.Write(bodyBytes)

	// ========== 发送 ==========
	err = conn.WriteMessage(websocket.BinaryMessage, buf.Bytes())
	if err != nil {
		log.Fatal("ws send failed:", err)
	}

	log.Printf("My: 已发送, main_cmd=%d, sub_cmd=%d, 总长度=%d\n",
		MY_MAIN_CMD_REQUEST, MY_SUB_CMD_REQUEST, packetSize)

	// ========== 接收 ==========
	for {
		msgType, data, err := conn.ReadMessage()
		if err != nil {
			log.Println("ws read failed:", err)
			return
		}

		if msgType != websocket.BinaryMessage {
			continue
		}

		if len(data) < HEADER_SIZE {
			log.Println("My: 收到的数据长度不足协议头")
			continue
		}

		mainCmd := binary.LittleEndian.Uint16(data[4:6])
		subCmd := binary.LittleEndian.Uint16(data[6:8])
		bodyLen := binary.LittleEndian.Uint16(data[8:10])

		log.Printf("My: 收到包, main_cmd=%d, sub_cmd=%d, body_len=%d\n",
			mainCmd, subCmd, bodyLen)

		if int(HEADER_SIZE+bodyLen) > len(data) {
			log.Println("My: body 长度不合法")
			continue
		}

		body := data[HEADER_SIZE : HEADER_SIZE+bodyLen]

		if mainCmd == MY_MAIN_CMD_RESPONSE && subCmd == MY_SUB_CMD_RESPONSE {
			var resp msg.AgentLevelListResp
			if err := proto.Unmarshal(body, &resp); err != nil {
				log.Println("My: 解码失败:", err)
				continue
			}

			b, _ := protojson.MarshalOptions{
				Multiline: true,
				Indent:    "  ",
			}.Marshal(&resp)

			fmt.Println(string(b))
		} else {
			log.Printf("My: 未知指令对 %d-%d\n", mainCmd, subCmd)
		}
	}
}
func RunA() {
	wsAddr := getEnv("WS_ADDR", "192.168.31.86:50043")
	wsPath := getEnv("WS_PATH", "/ws")

	u := url.URL{
		Scheme: "ws",
		Host:   wsAddr,
		Path:   wsPath,
	}

	log.Println("connect to", u.String())

	conn, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
	if err != nil {
		log.Fatal("ws dial failed:", err)
	}
	defer conn.Close()

	// 启动接收协程（长期可用）
	go readLoop(conn)

	// ========== 测试心跳 ==========
	//sendHeartbeat(conn)
	//getAgentInfo(conn)
	getAgentLevelList(conn)
	// 阻塞，防止退出
	select {}
	fmt.Println("done")
}
func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
func readLoop(conn *websocket.Conn) {
	for {

		// 阻塞等待服务端消息
		msgType, data, err := conn.ReadMessage()
		if err != nil {
			log.Println("read error:", err)
			return
		}

		// 只处理二进制消息
		if msgType != websocket.BinaryMessage {
			log.Println("ignore non-binary msg")
			continue
		}

		// 用你现成的 Processor 解码
		msgObj, err := msg.Processor.Unmarshal(data)
		if err != nil {
			log.Println("unmarshal error:", err)
			continue
		}

		log.Printf("<<< recv %T %+v\n", msgObj, msgObj)
	}
}
func getAgentInfo(conn *websocket.Conn) {
	// 构造请求
	err := sendMsg(conn, &msg.AgentInfoReq{
		UserId: proto.Int64(37000005),
	})
	if err != nil {
		log.Println("send getAgentInfo failed:", err)
	}

	log.Println(">>> getAgentInfo sent")
}

func getAgentLevelList(conn *websocket.Conn) {
	// 构造请求
	err := sendMsg(conn, &msg.AgentLevelListReq{
		UserId: proto.Int64(37000005),
	})
	if err != nil {
		log.Println("send getAgentLevelList failed:", err)
	}

	log.Println(">>> getAgentLevelList sent")
}
func sendHeartbeat(conn *websocket.Conn) {
	// 构造心跳请求
	err := sendMsg(conn, &msg.HeartbeatRequest{})
	if err != nil {
		log.Println("send heartbeat failed:", err)
	}

	log.Println(">>> heartbeat sent")
}
func sendMsg(conn *websocket.Conn, msgObj interface{}) error {
	parts, err := msg.Processor.Marshal(msgObj)
	if err != nil {
		return err
	}

	packet := make([]byte, 0, 1024) // 预分配容量
	for _, b := range parts {
		packet = append(packet, b...)
	}

	return conn.WriteMessage(websocket.BinaryMessage, packet)
}
