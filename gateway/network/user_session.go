package network

import (
	"sync"
)

// UserID -> Session
var userSessions sync.Map // map[uint64]*Session

// BindUser 绑定用户到当前 Session（会踢掉旧连接）
func BindUser(s *ClientSession, uid int64) {
	if old, ok := userSessions.Load(uid); ok {
		session := old.(*ClientSession)
		if session == s {
			return
		}

		session.Close()
	}
	userSessions.Store(uid, s)
	s.UserID = uid
}

// GetUserSession 查询在线用户 Session
func GetUserSession(uid int64) (*ClientSession, bool) {
	if v, ok := userSessions.Load(uid); ok {
		return v.(*ClientSession), true
	}
	return nil, false
}

// UnbindUser 在 Session Close 时调用
func UnbindUser(uid int64) {
	userSessions.Delete(uid)
}
