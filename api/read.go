package api

import (
	"io"
	"math"

	"tractor.dev/toolkit-go/duplex/rpc"
	"tractor.dev/wanix/fs"
)

func (s *syscaller) read(r rpc.Responder, c *rpc.Call) {
	var args []any

	if err := c.Receive(&args); err != nil {
		r.Return(err)
		return
	}

	if len(args) < 2 || len(args) > 3 {
		r.Return(fs.ErrInvalid)
		return
	}

	fd, ok := args[0].(uint64)
	if !ok || fd > math.MaxInt {
		r.Return(fs.ErrInvalid)
		return
	}

	count, ok := args[1].(uint64)
	if !ok || count > math.MaxInt {
		r.Return(fs.ErrInvalid)
		return
	}

	var offset *int64

	if len(args) == 3 {
		value, ok := args[2].(uint64)
		if !ok || value > math.MaxInt64 {
			r.Return(fs.ErrInvalid)
			return
		}

		at := int64(value)
		offset = &at
	}

	f, _, err := s.task.FD(int(fd))
	if err != nil {
		r.Return(err)
		return
	}

	data, err := readData(f, int(count), offset)
	if err != nil {
		r.Return(err)
		return
	}

	if data == nil {
		r.Return(nil)
		return
	}

	r.Return(data)
}

func readData(f io.Reader, count int, offset *int64) ([]byte, error) {
	buf := make([]byte, count)

	var n int
	var err error

	if offset != nil {
		reader, ok := f.(io.ReaderAt)
		if !ok {
			return nil, fs.ErrNotSupported
		}

		n, err = reader.ReadAt(buf, *offset)
	} else {
		n, err = f.Read(buf)
	}

	if err != nil && err != io.EOF {
		return nil, err
	}

	if n == 0 && err == io.EOF {
		return nil, nil
	}

	return buf[:n], nil
}
