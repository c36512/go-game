package common

import (
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

func ProtoToJson(msg proto.Message) string {
	data, _ := protojson.Marshal(msg)
	return string(data)
}

func JsonToProto(data []byte, msg proto.Message) {
	protojson.Unmarshal(data, msg)
}
