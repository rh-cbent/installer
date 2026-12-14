package cache

import (
	"bytes"
	"compress/gzip"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/ulikunitz/xz"
)

func TestCacheFileDecompressesArchives(t *testing.T) {
	// Use data that stays larger than the cache's 512-byte format probe after compression.
	payload := make([]byte, 1024)
	_, _ = rand.NewChaCha8([32]byte{}).Read(payload)

	for _, tc := range []struct {
		name      string
		newWriter func(io.Writer) (io.WriteCloser, error)
	}{
		{"gzip", func(w io.Writer) (io.WriteCloser, error) { return gzip.NewWriter(w), nil }},
		{"xz", func(w io.Writer) (io.WriteCloser, error) { return xz.NewWriter(w) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var archive bytes.Buffer
			writer, err := tc.newWriter(&archive)
			if !assert.NoError(t, err) {
				return
			}
			_, err = writer.Write(payload)
			assert.NoError(t, err)
			if !assert.NoError(t, writer.Close()) {
				return
			}

			path := filepath.Join(t.TempDir(), "image")
			if !assert.NoError(t, cacheFile(&archive, path, "")) {
				return
			}
			data, err := os.ReadFile(path)
			assert.NoError(t, err)
			assert.Equal(t, payload, data)
		})
	}
}
