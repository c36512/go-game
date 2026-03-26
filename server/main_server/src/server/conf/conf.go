package conf

import (
	"log"
	"time"
)

var (
	// log conf
	// LogFlag = log.LstdFlags
	LogFlag = log.Ldate | log.Ltime | log.Llongfile    // 输出时间、文件名和行号

	// gate conf
	PendingWriteNum        = 2000
	MaxMsgLen       uint32 = 4096
	HTTPTimeout            = 10 * time.Second
	LenMsgLen              = 2
	LittleEndian           = false

	// skeleton conf
	GoLen              = 10000
	TimerDispatcherLen = 10000
	AsynCallLen        = 10000
	ChanRPCLen         = 10000
)
