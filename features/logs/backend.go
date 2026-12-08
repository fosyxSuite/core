package logs

import "sync/atomic"

var current atomic.Pointer[FosyxLog]

// SetBackend zet de logdienst die de acties gebruiken (nil = geen: de acties geven dan ErrUnavailable).
func SetBackend(b FosyxLog) {
	if b == nil {
		current.Store(nil)
		return
	}
	current.Store(&b)
}

func currentBackend() FosyxLog {
	if p := current.Load(); p != nil {
		return *p
	}
	return nil
}
