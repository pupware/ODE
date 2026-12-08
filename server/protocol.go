package main

import (
	"encoding/binary"
	"errors"
	"io"
)

const max = 4096

func write(w io.Writer, msg []byte) error {
	if len(msg) > max {
		return errors.New("Message too long")
	}

	if err := binary.Write(w, binary.BigEndian, uint32(len(msg))); err != nil {
		return err
	}

	n, err := w.Write(msg)
	if err == nil && n != len(msg) {
		return io.ErrShortWrite
	}
	return err
}

func read(r io.Reader) ([]byte, error) {
	var size uint32

	if err := binary.Read(r, binary.BigEndian, &size); err != nil {
		return nil, err
	}

	if size > max {
		return nil, errors.New("Message too long")
	}

	msg := make([]byte, size)
	_, err := io.ReadFull(r, msg)
	return msg, err
}
