package api

import (
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"

	"tractor.dev/wanix/fs"
)

func TestReadData(t *testing.T) {
	zero := int64(0)
	two := int64(2)
	four := int64(4)
	eof := int64(6)

	tests := []struct {
		name   string
		count  int
		offset *int64
		want   string
	}{
		{"sequential", 3, nil, "abc"},
		{"positioned", 3, &two, "cde"},
		{"offset zero", 3, &zero, "abc"},
		{"partial EOF", 8, &four, "ef"},
		{"EOF", 3, &eof, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := strings.NewReader("abcdef")

			data, err := readData(f, tt.count, tt.offset)
			if err != nil {
				t.Fatal(err)
			}

			if string(data) != tt.want {
				t.Fatalf("got %q, want %q", data, tt.want)
			}
		})
	}
}

func TestReadDataPreservesPosition(t *testing.T) {
	f := strings.NewReader("abcdef")

	offset := int64(3)

	data, err := readData(f, 2, &offset)
	if err != nil || string(data) != "de" {
		t.Fatalf("positioned read: %q, %v", data, err)
	}

	data, err = readData(f, 2, nil)
	if err != nil || string(data) != "ab" {
		t.Fatalf("sequential read: %q, %v", data, err)
	}
}

func TestReadDataSequentialStream(t *testing.T) {
	f := struct {
		io.Reader
	}{
		strings.NewReader("abcdef"),
	}

	for _, want := range []string{"abc", "def", ""} {
		data, err := readData(f, 3, nil)
		if err != nil || string(data) != want {
			t.Fatalf("got %q, %v; want %q", data, err, want)
		}
	}
}

func TestReadDataUnsupportedOffset(t *testing.T) {
	f := struct {
		io.Reader
	}{
		strings.NewReader("abcdef"),
	}

	offset := int64(0)

	_, err := readData(f, 3, &offset)
	if !errors.Is(err, fs.ErrNotSupported) {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestReadDataPartialSequentialEOF(t *testing.T) {
	f := iotest.DataErrReader(strings.NewReader("abc"))

	data, err := readData(f, 16, nil)
	if err != nil || string(data) != "abc" {
		t.Fatalf("got %q, %v", data, err)
	}
}
