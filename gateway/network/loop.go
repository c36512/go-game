package network

import (
	"sync/atomic"

	"github.com/gorilla/websocket"
	"github.com/liangdas/mqantserver/internal/logger"
)

func (s *ClientSession) readLoop() {
	defer s.Close()
	defer close(s.RecvChan)

	for {
		_, data, err := s.Conn.ReadMessage()
		if err != nil {
			return
		}

		if !s.AllowRequest() {
			logger.Infof("RateLimter Deny:ip=%v, UserID=%v", s.Conn.RemoteAddr(), s.GetUserIdInt64())
			return
		}

		pkt, ok := UnpackNetData(data)
		if !ok || pkt == nil {
			return
		}

		if atomic.LoadInt32(&s.Closed) == 1 {
			return
		}

		select {
		case <-s.Done:
			return
		case s.RecvChan <- pkt:
		}
	}
}

func (s *ClientSession) dispatchLoop() {
	for {
		select {
		case <-s.Done:
			return
		case pkt, ok := <-s.RecvChan:
			if !ok || pkt == nil {
				return
			}

			workerChan <- func() {
				if dispatchFunc == nil {
					return
				}
				dispatchFunc(s, pkt)
			}
		}
	}
}

func (s *ClientSession) writeLoop() {
	defer s.Close()
	for {
		select {
		case <-s.Done:
			return
		case pkt, ok := <-s.SendChan:
			if !ok || pkt == nil {
				return
			}
			w, err := s.Conn.NextWriter(websocket.BinaryMessage)
			if err != nil {
				return
			}

			head := PackHead(pkt.MainCmd, pkt.SubCmd, len(pkt.Body))
			if _, err := w.Write(head); err != nil {
				return
			}
			if _, err := w.Write(pkt.Body); err != nil {
				return
			}
			w.Close()
		}
	}
}
