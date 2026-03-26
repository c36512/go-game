package network

var workerChan chan func()

func PutJob(job func()) {
	workerChan <- job
}

func StartWorkerPool(poolNum, queueSize int) {
	workerChan = make(chan func(), queueSize)
	for i := 0; i < poolNum; i++ {
		go func() {
			for {
				select {
				case job, ok := <-workerChan:
					if !ok {
						return // worker退出
					}
					job()
				case <-ShutdownCtx.Done():
					return
				}
			}
		}()
	}
}
