package network

import "time"

func StartHeartbeatCheck(heartbeatInterval, heartbeatTimeout int64) {
	go func() {
		ticker := time.NewTicker(time.Duration(heartbeatInterval) * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				now := time.Now().Unix()
				for _, s := range SessionMgr.All() {
					if now-s.LastPing > heartbeatTimeout {
						s.Close()
					}
				}
			case <-ShutdownCtx.Done():
				return
			}
		}
	}()
}
