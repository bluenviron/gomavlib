// Package tlog contains a Telemetry log reader and writer.
package tlog

import (
	"bufio"
	"encoding/binary"
	"io"
	"time"

	"github.com/bluenviron/gomavlib/v4/pkg/dialect"
	"github.com/bluenviron/gomavlib/v4/pkg/frame"
)

// Entry is a Telemetry log entry.
type Entry struct {
	// Timestamp of the entry.
	Time time.Time

	// Mavlink frame.
	Frame frame.Frame
}

// Reader is a telemetry log reader.
// Specification: https://docs.qgroundcontrol.com/master/en/qgc-dev-guide/file_formats/mavlink.html
type Reader struct {
	// underlying byte reader.
	ByteReader io.Reader

	// (optional) dialect which contains the messages that will be read.
	// If not provided, messages are decoded into the MessageRaw struct.
	DialectRW *dialect.ReadWriter

	//
	// private
	//

	br          *bufio.Reader
	frameReader *frame.Reader
}

// Initialize initializes Reader.
func (r *Reader) Initialize() error {
	r.br = bufio.NewReader(r.ByteReader)

	r.frameReader = &frame.Reader{
		BufByteReader: r.br,
		DialectRW:     r.DialectRW,
	}
	err := r.frameReader.Initialize()
	if err != nil {
		return err
	}

	return nil
}

func (r *Reader) Read() (*Entry, error) {
	buf := make([]byte, 8)
	_, err := io.ReadFull(r.br, buf)
	if err != nil {
		return nil, err
	}

	epoch := int64(binary.BigEndian.Uint64(buf))
	t := time.Unix(epoch/1000000, (epoch%1000000)*1000).UTC()

	fr, err := r.frameReader.Read()
	if err != nil {
		return nil, err
	}

	return &Entry{
		Time:  t,
		Frame: fr,
	}, nil
}
