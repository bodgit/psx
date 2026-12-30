package psx_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/bodgit/psx"
	"github.com/stretchr/testify/assert"
)

func TestFS(t *testing.T) {
	t.Parallel()

	rc, err := psx.OpenReader(filepath.Join("testdata", "MemoryCard2-1.mcd"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rc.Close() }()

	if err := fstest.TestFS(rc, "BESLES-00024TOMBRAID", "BESCES-01237TEKKEN-3"); err != nil {
		t.Fatal(err)
	}
}

func TestIssue83(t *testing.T) {
	t.Parallel()

	rc, err := psx.OpenReader(filepath.Join("testdata", "m1.mcd"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rc.Close() }()
}

func TestTrailingFrame(t *testing.T) {
	t.Parallel()

	const offset = 63 * 128

	b, err := os.ReadFile(filepath.Join("testdata", "m1.mcd"))
	if err != nil {
		t.Fatal(err)
	}

	want, err := psx.NewReader(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}

	// Blank, as on cards from the PSP and Vita
	copy(b[offset:], make([]byte, 128))

	got, err := psx.NewReader(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}

	assert.NotEmpty(t, got.File)
	assert.Len(t, got.File, len(want.File))

	// Neither blank nor a header
	b[offset+1] = 1

	_, err = psx.NewReader(bytes.NewReader(b))
	assert.Error(t, err)
}

func TestOpenBadLink(t *testing.T) {
	t.Parallel()

	const frameSize = 128

	b, err := os.ReadFile(filepath.Join("testdata", "MemoryCard2-1.mcd"))
	if err != nil {
		t.Fatal(err)
	}

	// The directory frame of the first block
	frame := b[frameSize:][:frameSize]
	assert.Equal(t, byte(0x51), frame[0])

	tables := map[string]byte{
		"itself":       0,
		"out of range": 15,
	}

	for name, link := range tables {
		frame[8], frame[9] = link, 0

		frame[frameSize-1] = 0
		for _, x := range frame[:frameSize-1] {
			frame[frameSize-1] ^= x
		}

		r, err := psx.NewReader(bytes.NewReader(b))
		if err != nil {
			t.Fatal(err)
		}

		_, err = r.File[0].Open()
		assert.Error(t, err, name)
	}
}
