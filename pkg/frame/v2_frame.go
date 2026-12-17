package frame

import (
	"bufio"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"

	"github.com/bluenviron/gomavlib/v4/pkg/message"
	"github.com/bluenviron/gomavlib/v4/pkg/x25"
)

const (
	// V2MagicByte is the magic byte of a V2 frame.
	V2MagicByte = 0xFD

	// V2FlagSigned is the flag of a V2 frame that indicates that the frame is signed.
	V2FlagSigned = 0x01
)

func littleEndianUint24(in []byte) uint32 {
	return uint32(in[2])<<16 | uint32(in[1])<<8 | uint32(in[0])
}

func littleEndianPutUint24(buf []byte, in uint32) {
	buf[0] = byte(in)
	buf[1] = byte(in >> 8)
	buf[2] = byte(in >> 16)
}

func littleEndianUint48(in []byte) uint64 {
	return uint64(binary.LittleEndian.Uint16(in[4:]))<<32 | uint64(binary.LittleEndian.Uint32(in))
}

func littleEndianPutUint48(buf []byte, in uint64) {
	binary.LittleEndian.PutUint32(buf, uint32(in))
	binary.LittleEndian.PutUint16(buf[4:], uint16(in>>32))
}

// V2Key is a key able to sign and validate V2 frames.
type V2Key [32]byte

// NewV2Key allocates a V2Key.
func NewV2Key(in []byte) *V2Key {
	key := new(V2Key)
	copy(key[:], in)
	return key
}

// V2Signature is a V2 frame signature.
type V2Signature [6]byte

// V2Frame is a Mavlink V2 frame.
type V2Frame struct {
	IncompatibilityFlag byte
	CompatibilityFlag   byte
	SequenceNumber      byte
	SystemID            byte
	ComponentID         byte
	Message             message.Message
	Checksum            uint16
	SignatureLinkID     byte
	SignatureTimestamp  uint64
	Signature           *V2Signature
}

// GetSystemID implements Frame.
func (f V2Frame) GetSystemID() byte {
	return f.SystemID
}

// GetComponentID implements Frame.
func (f V2Frame) GetComponentID() byte {
	return f.ComponentID
}

// GetSequenceNumber implements Frame.
func (f V2Frame) GetSequenceNumber() byte {
	return f.SequenceNumber
}

// GetMessage implements Frame.
func (f V2Frame) GetMessage() message.Message {
	return f.Message
}

// IsSigned checks whether the frame contains a signature. It does not validate the signature.
func (f V2Frame) IsSigned() bool {
	return (f.IncompatibilityFlag & V2FlagSigned) != 0
}

// GetChecksum implements Frame.
func (f V2Frame) GetChecksum() uint16 {
	return f.Checksum
}

// GenerateChecksum implements Frame.
func (f V2Frame) GenerateChecksum(crcExtra byte) uint16 {
	msg := f.GetMessage().(*message.MessageRaw)
	h := x25.New()

	buf := make([]byte, 3)
	h.Write([]byte{byte(len(msg.Payload))})
	h.Write([]byte{f.IncompatibilityFlag})
	h.Write([]byte{f.CompatibilityFlag})
	h.Write([]byte{f.SequenceNumber})
	h.Write([]byte{f.SystemID})
	h.Write([]byte{f.ComponentID})
	littleEndianPutUint24(buf, msg.ID)
	h.Write(buf)
	h.Write(msg.Payload)

	h.Write([]byte{crcExtra})

	return h.Sum16()
}

// GenerateSignature generates the frame signature.
func (f V2Frame) GenerateSignature(key *V2Key) *V2Signature {
	msg := f.GetMessage().(*message.MessageRaw)
	h := sha256.New()

	// secret key
	h.Write(key[:])

	// the signature covers the whole message, excluding the signature itself
	buf := make([]byte, 6)
	h.Write([]byte{V2MagicByte})
	h.Write([]byte{byte(len(msg.Payload))})
	h.Write([]byte{f.IncompatibilityFlag})
	h.Write([]byte{f.CompatibilityFlag})
	h.Write([]byte{f.SequenceNumber})
	h.Write([]byte{f.SystemID})
	h.Write([]byte{f.ComponentID})
	littleEndianPutUint24(buf, msg.GetID())
	h.Write(buf[:3])
	h.Write(msg.Payload)
	binary.LittleEndian.PutUint16(buf, f.Checksum)
	h.Write(buf[:2])
	h.Write([]byte{f.SignatureLinkID})
	littleEndianPutUint48(buf, f.SignatureTimestamp)
	h.Write(buf)

	sig := new(V2Signature)
	copy(sig[:], h.Sum(nil)[:6])
	return sig
}

func (f *V2Frame) unmarshal(br *bufio.Reader) error {
	// header
	buf, err := peekAndDiscard(br, 9)
	if err != nil {
		return err
	}

	msgLen := buf[0]
	f.IncompatibilityFlag = buf[1]
	f.CompatibilityFlag = buf[2]
	f.SequenceNumber = buf[3]
	f.SystemID = buf[4]
	f.ComponentID = buf[5]
	msgID := littleEndianUint24(buf[6:])

	// discard frame if incompatibility flag is not understood, as in recommendations
	if f.IncompatibilityFlag != 0 && f.IncompatibilityFlag != V2FlagSigned {
		return fmt.Errorf("unknown incompatibility flag: %d", f.IncompatibilityFlag)
	}

	// message
	var msgEncoded []byte
	if msgLen > 0 {
		msgEncoded = make([]byte, msgLen)
		_, err = io.ReadFull(br, msgEncoded)
		if err != nil {
			return err
		}
	}
	f.Message = &message.MessageRaw{
		ID:      msgID,
		Payload: msgEncoded,
	}

	// checksum
	buf, err = peekAndDiscard(br, 2)
	if err != nil {
		return err
	}
	f.Checksum = binary.LittleEndian.Uint16(buf)

	// signature
	if f.IsSigned() {
		buf, err = peekAndDiscard(br, 13)
		if err != nil {
			return err
		}

		f.SignatureLinkID = buf[0]
		f.SignatureTimestamp = littleEndianUint48(buf[1:])
		f.Signature = new(V2Signature)
		copy(f.Signature[:], buf[7:])
	}

	return nil
}

func (f V2Frame) marshalTo(buf []byte, msgEncoded []byte) (int, error) {
	msgLen := len(msgEncoded)

	// header
	buf[0] = V2MagicByte
	buf[1] = byte(msgLen)
	buf[2] = f.IncompatibilityFlag
	buf[3] = f.CompatibilityFlag
	buf[4] = f.SequenceNumber
	buf[5] = f.SystemID
	buf[6] = f.ComponentID
	littleEndianPutUint24(buf[7:], f.Message.GetID())
	n := 10

	// message
	if msgLen > 0 {
		n += copy(buf[n:], msgEncoded)
	}

	// checksum
	binary.LittleEndian.PutUint16(buf[n:], f.Checksum)
	n += 2

	// signature
	if f.IsSigned() {
		buf[n] = f.SignatureLinkID
		n++
		littleEndianPutUint48(buf[n:], f.SignatureTimestamp)
		n += 6
		n += copy(buf[n:], f.Signature[:])
	}

	return n, nil
}
