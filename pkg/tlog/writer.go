package tlog

import (
	"encoding/binary"
	"io"

	"github.com/bluenviron/gomavlib/v4/pkg/dialect"
	"github.com/bluenviron/gomavlib/v4/pkg/frame"
)

// Writer is a telemetry log writer.
// Specification: https://docs.qgroundcontrol.com/master/en/qgc-dev-guide/file_formats/mavlink.html
type Writer struct {
	// underlying byte writer.
	ByteWriter io.Writer

	// (optional) dialect which contains the messages that will be written.
	// If not provided, messages are encoded into the MessageRaw struct.
	DialectRW *dialect.ReadWriter

	//
	// private
	//

	frameWriter *frame.Writer
}

// Initialize initializes Writer.
func (w *Writer) Initialize() error {
	w.frameWriter = &frame.Writer{
		ByteWriter: w.ByteWriter,
		DialectRW:  w.DialectRW,
	}
	err := w.frameWriter.Initialize()
	if err != nil {
		return err
	}

	return nil
}

// Write writes a telemetry log entry.
func (w *Writer) Write(entry *Entry) error {
	epoch := entry.Time.UnixMicro()
	buf := make([]byte, 8)
	binary.BigEndian.PutUint64(buf, uint64(epoch))
	_, err := w.ByteWriter.Write(buf)
	if err != nil {
		return err
	}

	err = w.frameWriter.Write(entry.Frame)
	if err != nil {
		return err
	}

	return nil
}
