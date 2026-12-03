package check

import (
	"context"
	"crypto/rand"
	"errors"
	mrand "math/rand"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/IT-EXPRESS-Bayern/veridisk/internal/disk"
)

const (
	benchFileSize = 1 << 30
	benchDuration = 5 * time.Second
)

// BenchResult holds the throughput of one benchmark in bytes per second.
type BenchResult struct {
	Name  string  `json:"name"`
	Read  float64 `json:"read"`
	Write float64 `json:"write"`
}

var benchmarks = []struct {
	name    string
	block   int
	threads int
	random  bool
}{
	{"SEQ1M T8", 1 << 20, 8, false},
	{"SEQ1M T1", 1 << 20, 1, false},
	{"RND4K T32", 4 << 10, 32, true},
	{"RND4K T1", 4 << 10, 1, true},
}

// Bench measures sequential and random throughput using a temporary file on
// the volume mounted at dir. A cancelled run returns the results so far.
//
// shortcut: queue depth is emulated with parallel synchronous workers, not
// async I/O, so figures are close to but not identical with CrystalDiskMark's
// Q values. Switch to IOCP/io_uring if exact queue depths are needed.
func Bench(ctx context.Context, dir string, report Reporter) ([]BenchResult, error) {
	free, err := disk.FreeSpace(dir)
	if err != nil {
		return nil, err
	}
	size := free / 2
	if size > benchFileSize {
		size = benchFileSize
	}
	size = size / BlockSize * BlockSize
	if size < 64*BlockSize {
		return nil, errors.New("not enough free space, at least 128 MB needed")
	}
	f, err := os.CreateTemp(dir, ".veridisk-bench-")
	if err != nil {
		return nil, err
	}
	path := f.Name()
	defer os.Remove(path)
	err = prefill(ctx, f, size, report)
	f.Close()
	if err != nil || ctx.Err() != nil {
		return nil, err
	}

	var results []BenchResult
	for i, b := range benchmarks {
		r := BenchResult{Name: b.name}
		for j, write := range []bool{false, true} {
			phase := "read"
			if write {
				phase = "write"
			}
			step := Progress{Phase: phase, Step: b.name, Done: int64(i*2 + j), Total: int64(len(benchmarks) * 2)}
			rate, err := measure(ctx, path, size, b.block, b.threads, b.random, write, func(rate float64) {
				if report != nil {
					step.Rate = rate
					report(step)
				}
			})
			if err != nil {
				return results, err
			}
			if ctx.Err() != nil {
				return results, nil
			}
			if write {
				r.Write = rate
			} else {
				r.Read = rate
			}
		}
		results = append(results, r)
	}
	return results, nil
}

// prefill writes incompressible data, so compressing controllers cannot cheat.
func prefill(ctx context.Context, f *os.File, size int64, report Reporter) error {
	buf := make([]byte, BlockSize)
	if _, err := rand.Read(buf); err != nil {
		return err
	}
	m := newMeter("prepare", size, report)
	for off := int64(0); off < size && ctx.Err() == nil; off += BlockSize {
		if _, err := f.WriteAt(buf, off); err != nil {
			return err
		}
		m.update(off + BlockSize)
	}
	if err := f.Sync(); err != nil {
		return err
	}
	disk.DropCache(f)
	return nil
}

func measure(ctx context.Context, path string, size int64, block, threads int, random, write bool, tick func(float64)) (float64, error) {
	blocks := size / int64(block)
	var done int64
	var firstErr error
	var once sync.Once
	var wg sync.WaitGroup
	start := time.Now()
	deadline := start.Add(benchDuration)
	for t := 0; t < threads; t++ {
		wg.Add(1)
		go func(t int) {
			defer wg.Done()
			fail := func(err error) { once.Do(func() { firstErr = err }) }
			f, err := disk.OpenDirect(path, write, false)
			if err != nil {
				fail(err)
				return
			}
			defer f.Close()
			buf := disk.AlignedBuffer(block)
			if write {
				if _, err := rand.Read(buf); err != nil {
					fail(err)
					return
				}
			}
			rng := mrand.New(mrand.NewSource(int64(t) + 1))
			for k := int64(t); time.Now().Before(deadline) && ctx.Err() == nil; k += int64(threads) {
				n := k % blocks
				if random {
					n = rng.Int63n(blocks)
				}
				if write {
					_, err = f.WriteAt(buf, n*int64(block))
				} else {
					_, err = f.ReadAt(buf, n*int64(block))
				}
				if err != nil {
					fail(err)
					return
				}
				atomic.AddInt64(&done, int64(block))
			}
		}(t)
	}

	finished := make(chan struct{})
	go func() { wg.Wait(); close(finished) }()
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()
	for running := true; running; {
		select {
		case <-finished:
			running = false
		case <-ticker.C:
			tick(float64(atomic.LoadInt64(&done)) / time.Since(start).Seconds())
		}
	}
	return float64(done) / time.Since(start).Seconds(), firstErr
}
