package files

import (
	"io"
	"os"
	"sync"
	"sync/atomic"

	"github.com/baibeicha/fflow/pkg/files/countingwriter"
	"github.com/panjf2000/ants/v2"
)

// CalculateStats iterates through the passed list of files and calculates the selected metrics
func CalculateStats(filesList []FileInfo, cfg *StatsConfig, pool *ants.Pool, onProgress func()) (*FileStats, error) {
	var totalStats FileStats

	var wg sync.WaitGroup
	var firstError error
	var errorOnce sync.Once

	for _, f := range filesList {
		fileInfo := f
		wg.Add(1)

		err := pool.Submit(func() {
			defer wg.Done()

			if firstError != nil {
				return
			}

			if onProgress != nil {
				defer onProgress()
			}

			stats, err := calculateFileStats(fileInfo, cfg)
			if err != nil {
				errorOnce.Do(func() { firstError = err })
				return
			}

			atomic.AddInt64(&totalStats.Files, stats.Files)
			atomic.AddInt64(&totalStats.Lines, stats.Lines)
			atomic.AddInt64(&totalStats.Words, stats.Words)
			atomic.AddInt64(&totalStats.Characters, stats.Characters)
			atomic.AddInt64(&totalStats.CharactersNoSpace, stats.CharactersNoSpace)
			atomic.AddInt64(&totalStats.Bytes, stats.Bytes)
		})
		if err != nil {
			wg.Done()
			errorOnce.Do(func() { firstError = err })
			break
		}
	}

	wg.Wait()

	if firstError != nil {
		return &totalStats, firstError
	}

	return &totalStats, nil
}

var statsBufPool = sync.Pool{
	New: func() any {
		return new(make([]byte, 64*1024))
	},
}

func calculateFileStats(f FileInfo, cfg *StatsConfig) (FileStats, error) {
	var stats FileStats
	stats.Files = 1
	stats.Bytes = f.Size

	file, err := os.Open(f.Path)
	if err != nil {
		return stats, err
	}
	defer file.Close()

	if stats.Bytes == 0 {
		if info, err := file.Stat(); err == nil {
			stats.Bytes = info.Size()
		}
	}

	var opts []countingwriter.Option
	if cfg.CountLines {
		opts = append(opts, countingwriter.WithLines())
	}
	if cfg.CountWords {
		opts = append(opts, countingwriter.WithWords())
	}
	if cfg.CountChars {
		opts = append(opts, countingwriter.WithCharacters())
	}
	if cfg.CountCharsNoSpc {
		opts = append(opts, countingwriter.WithCharactersNoSpace())
	}

	cw := countingwriter.New(io.Discard, opts...)
	bufPtr := statsBufPool.Get().(*[]byte)
	_, copyErr := io.CopyBuffer(cw, file, *bufPtr)
	statsBufPool.Put(bufPtr)
	if copyErr != nil {
		return stats, copyErr
	}

	cwStats := cw.Stats()
	stats.Lines = cwStats.Lines
	stats.Words = cwStats.Words
	stats.Characters = cwStats.Characters
	stats.CharactersNoSpace = cwStats.CharactersNoSpc
	if cwStats.Bytes > 0 {
		stats.Bytes = cwStats.Bytes
	}

	return stats, nil
}
