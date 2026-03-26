package network

import "sync"

type SessionManager struct {
	lock     sync.RWMutex
	sessions map[*ClientSession]struct{}
}

var SessionMgr = &SessionManager{
	sessions: make(map[*ClientSession]struct{}),
}

func (m *SessionManager) Add(s *ClientSession) {
	m.lock.Lock()
	m.sessions[s] = struct{}{}
	m.lock.Unlock()
}

func (m *SessionManager) Remove(s *ClientSession) {
	m.lock.Lock()
	delete(m.sessions, s)
	m.lock.Unlock()
}

func (m *SessionManager) All() []*ClientSession {
	m.lock.RLock()
	defer m.lock.RUnlock()

	list := make([]*ClientSession, 0, len(m.sessions))
	for s := range m.sessions {
		list = append(list, s)
	}
	return list
}
