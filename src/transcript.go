package main

import (
	"errors"
	"io"
	"os"
	"strings"

	"github.com/klauspost/compress/zstd"
)

type compressedTranscript struct {
	*zstd.Decoder
	file *os.File
}

func (r *compressedTranscript) Close() error {
	r.Decoder.Close()
	return r.file.Close()
}

// Codex may compress an older transcript while metadata still has its plain path.
func openTranscript(path string) (io.ReadCloser, error) {
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) && strings.HasSuffix(path, ".jsonl") {
		path += ".zst"
		f, err = os.Open(path)
	}
	if err != nil {
		return nil, err
	}
	if !strings.HasSuffix(path, ".zst") {
		return f, nil
	}
	decoder, err := zstd.NewReader(f, zstd.WithDecoderConcurrency(1), zstd.WithDecoderLowmem(true))
	if err != nil {
		f.Close()
		return nil, err
	}
	return &compressedTranscript{decoder, f}, nil
}
