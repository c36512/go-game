package utils

import "time"

type CancelTicker struct {
	ticker   *time.Ticker
	done     chan struct{}
	callback func()
}

func NewCancelTicker() *CancelTicker {
	t := &CancelTicker{}

	return t
}

func (t *CancelTicker) Stop() {
	if t.ticker != nil {
		t.ticker.Stop()
	}

	if t.done != nil {
		t.done <- struct{}{}
	}
}

func (t *CancelTicker) Start(d time.Duration, fun func()) {
	t.Stop()
	if t.ticker == nil {
		t.ticker = time.NewTicker(d)
	} else {
		t.ticker.Reset(d)
	}

	t.callback = fun

	go func() {
		for {
			select {
			case <-t.ticker.C:
				t.callback()
				return
			case <-t.done:
				return
			}
		}
	}()
}
