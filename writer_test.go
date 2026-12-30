package psx_test

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/bodgit/psx"
	"github.com/stretchr/testify/assert"
)

func TestNewWriter(t *testing.T) {
	t.Parallel()

	buf := new(bytes.Buffer)

	w, err := psx.NewWriter(buf)
	if err != nil {
		t.Fatal(err)
	}

	if err := w.Close(); err != nil {
		t.Fatal(err)
	}

	b, err := os.ReadFile(filepath.Join("testdata", "blank.mcd"))
	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, b, buf.Bytes())
}

func TestCopy(t *testing.T) {
	t.Parallel()

	rc, err := psx.OpenReader(filepath.Join("testdata", "MemoryCard2-1.mcd"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rc.Close() }()

	wc, err := psx.NewWriter(io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = wc.Close() }()

	fr, err := rc.File[0].Open()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = fr.Close() }()

	fw, err := wc.Create()
	if err != nil {
		t.Fatal(err)
	}

	if _, err := io.Copy(fw, fr); err != nil {
		t.Fatal(err)
	}

	assert.NoError(t, fw.Close())
}

func ExampleWriter() {
	buf := new(bytes.Buffer)

	w, err := psx.NewWriter(buf)
	if err != nil {
		panic(err)
	}

	if err := w.Close(); err != nil {
		panic(err)
	}

	fmt.Println(buf.Len())
	// Output: 131072
}

func TestWriterCloseOpenFile(t *testing.T) {
	t.Parallel()

	rc, err := psx.OpenReader(filepath.Join("testdata", "MemoryCard2-1.mcd"))
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = rc.Close() }()

	fr, err := rc.File[0].Open()
	if err != nil {
		t.Fatal(err)
	}

	buf := new(bytes.Buffer)

	w, err := psx.NewWriter(buf)
	if err != nil {
		t.Fatal(err)
	}

	fw, err := w.Create()
	if err != nil {
		t.Fatal(err)
	}

	if _, err := io.Copy(fw, fr); err != nil {
		t.Fatal(err)
	}

	// The file is still open
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}

	r, err := psx.NewReader(buf)
	if err != nil {
		t.Fatal(err)
	}

	if assert.Len(t, r.File, 1) {
		assert.Equal(t, rc.File[0].Name, r.File[0].Name)
	}
}
