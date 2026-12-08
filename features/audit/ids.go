package audit

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"
)

var (
	idMu     sync.Mutex
	idLastMs int64
	idSeq    uint16
)

// NewUUIDv7 geeft een UUIDv7 als tekst (36 tekens). Binnen één proces is de reeks stijgend (ook binnen
// dezelfde milliseconde en bij een klok die terugloopt), zodat sorteren op id = sorteren op aanmaakvolgorde.
func NewUUIDv7(now time.Time) string {
	idMu.Lock()
	ms := now.UnixMilli()
	if ms <= idLastMs {
		ms = idLastMs
		idSeq++
		if idSeq > 0xfff {
			ms++
			idSeq = 0
		}
	} else {
		idSeq = 0
	}
	idLastMs = ms
	seq := idSeq
	idMu.Unlock()

	var b [16]byte
	for i := 0; i < 6; i++ {
		b[i] = byte(ms >> (8 * (5 - i)))
	}
	b[6] = 0x70 | byte(seq>>8)
	b[7] = byte(seq)
	_, _ = rand.Read(b[8:])
	b[8] = b[8]&0x3f | 0x80
	h := hex.EncodeToString(b[:])
	return h[0:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:]
}
