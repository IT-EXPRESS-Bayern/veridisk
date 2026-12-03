// Package check implements the capacity test and the speed benchmark.
package check

import (
	"bytes"
	"encoding/binary"
	"io"
	"time"
)

// BlockSize is the unit of all test I/O.
const BlockSize = 1 << 20

// Progress is a snapshot of a running operation.
type Progress struct {
	Phase string  `json:"phase"`          // prepare, write, verify, format, read
	Step  string  `json:"step,omitempty"` // benchmark test name
	Done  int64   `json:"done"`
	Total int64   `json:"total"`
	Rate  float64 `json:"rate"` // bytes per second
}

// Reporter receives progress updates; it may be nil.
type Reporter func(Progress)

type meter struct {
	phase       string
	total       int64
	start, last time.Time
	report      Reporter
}

func newMeter(phase string, total int64, report Reporter) *meter {
	now := time.Now()
	m := &meter{phase: phase, total: total, start: now, report: report}
	m.send(0, now)
	return m
}

func (m *meter) update(done int64) {
	if now := time.Now(); now.Sub(m.last) >= 200*time.Millisecond || done >= m.total {
		m.send(done, now)
	}
}

func (m *meter) send(done int64, now time.Time) {
	m.last = now
	if m.report == nil {
		return
	}
	rate := 0.0
	if s := now.Sub(m.start).Seconds(); s > 0 {
		rate = float64(done) / s
	}
	m.report(Progress{Phase: m.phase, Done: done, Total: m.total, Rate: rate})
}

// fill writes a value unique to every 8-byte position. Multiplying by an odd
// constant is a bijection, so a drive that maps several addresses onto the
// same cell can never return matching data for all of them.
func fill(b []byte, seed uint64, pos int64) {
	for i := 0; i < len(b); i += 8 {
		binary.LittleEndian.PutUint64(b[i:], uint64(pos+int64(i))*0x9E3779B97F4A7C15^seed)
	}
}

// verifyBlock reads the block at off and compares it with the pattern for pos.
func verifyBlock(r io.ReaderAt, buf, want []byte, seed uint64, pos, off int64) bool {
	fill(want, seed, pos)
	if _, err := r.ReadAt(buf, off); err != nil {
		return false
	}
	return bytes.Equal(buf, want)
}

func newSeed() uint64 { return uint64(time.Now().UnixNano()) }
