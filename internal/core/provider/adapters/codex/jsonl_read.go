package codex

import (
	"errors"
	"io"
	"os"

	sdkjsonl "github.com/IAPro-Community/IAPro-SDK/providers/jsonl"
)

// errStopJSONL ends a bounded scan early without treating it as a failure.
var errStopJSONL = errors.New("stop jsonl scan")

// forEachJSONLLine streams JSONL lines from r to fn. Framing, per-event size
// and per-stream limits are owned by the shared SDK framer; the host only
// decides how far to consume. A positive limit stops after limit lines, and fn
// can stop earlier by returning errStopJSONL. A truncated or oversized stream
// is reported as an error instead of a silently short result.
//
// fn must not retain the line slice: it is reused between calls.
func forEachJSONLLine(r io.Reader, limit int, fn func(line []byte) error) error {
	count := 0
	framer := sdkjsonl.New(func(line []byte) error {
		if limit > 0 && count >= limit {
			return errStopJSONL
		}
		count++
		return fn(line)
	})
	if _, err := io.Copy(framer, r); err != nil && !errors.Is(err, errStopJSONL) {
		return err
	}
	if err := framer.Finish(); err != nil && !errors.Is(err, errStopJSONL) {
		return err
	}
	return nil
}

// forEachJSONLFile is forEachJSONLLine over a file path.
func forEachJSONLFile(path string, limit int, fn func(line []byte) error) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return forEachJSONLLine(f, limit, fn)
}
