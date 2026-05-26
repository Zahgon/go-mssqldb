package mssql

import (
	"encoding/binary"
	"io"
)

type packetType uint8

type header struct {
	PacketType packetType
	Status     uint8
	Size       uint16
	Spid       uint16
	PacketNo   uint8
	Pad        uint8
}

// tdsBuffer reads and writes TDS packets of data to the transport.
// The write and read buffers are separate to make sending attn signals
// possible without locks. Currently attn signals are only sent during
// reads, not writes.
type tdsBuffer struct {
	transport io.ReadWriteCloser

	packetSize int

	// Write fields.
	wbuf        []byte
	wpos        int
	wPacketSeq  byte
	wPacketType packetType

	// Read fields.
	rbuf        []byte
	rpos        int
	rsize       int
	final       bool
	rPacketType packetType

	// afterFirst is assigned to right after tdsBuffer is created and
	// before the first use. It is executed after the first packet is
	// written and then removed.
	afterFirst func()
}

func newTdsBuffer(bufsize uint16, transport io.ReadWriteCloser) *tdsBuffer {
	_ = "STUB: not implemented"
	return nil
}

func (rw *tdsBuffer) ResizeBuffer(packetSize int) { _ = "STUB: not implemented"; return }

func (w *tdsBuffer) PackageSize() int { _ = "STUB: not implemented"; return 0 }

func (w *tdsBuffer) flush() (err error) {
	_ = "STUB: not implemented"
	// Write packet size.
	return nil
}

// Write packet into underlying transport.

// It is possible to create a whole new buffer after a flush.
// Useful for debugging. Normally reuse the buffer.
// w.wbuf = make([]byte, 1<<16)

// Execute afterFirst hook if it is set.

func (w *tdsBuffer) Write(p []byte) (total int, err error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (w *tdsBuffer) WriteByte(b byte) error { _ = "STUB: not implemented"; return nil }

func (w *tdsBuffer) BeginPacket(packetType packetType, resetSession bool) {
	_ = "STUB: not implemented"
	return
}

// Reset session can only be set on the following packet types.

// Packet is incomplete. This byte is set again in FinishPacket.

func (w *tdsBuffer) FinishPacket() error {
	_ = "STUB: not implemented"
	// Mark this as the last packet in the message.
	return nil
}

var headerSize = binary.Size(header{})

func (r *tdsBuffer) readNextPacket() error { _ = "STUB: not implemented"; return nil }

//s := base64.StdEncoding.EncodeToString(r.rbuf[headerSize:h.Size])
//fmt.Print(s)

func (r *tdsBuffer) BeginRead() (packetType, error) {
	_ = "STUB: not implemented"
	return *new(packetType), nil
}

func (r *tdsBuffer) ReadByte() (res byte, err error) { _ = "STUB: not implemented"; return 0, nil }

func (r *tdsBuffer) byte() byte { _ = "STUB: not implemented"; return 0 }

func (r *tdsBuffer) ReadFull(buf []byte) { _ = "STUB: not implemented"; return }

func (r *tdsBuffer) uint64() uint64 { _ = "STUB: not implemented"; return 0 }

func (r *tdsBuffer) int32() int32 { _ = "STUB: not implemented"; return 0 }

func (r *tdsBuffer) uint32() uint32 { _ = "STUB: not implemented"; return 0 }

func (r *tdsBuffer) uint16() uint16 { _ = "STUB: not implemented"; return 0 }

func (r *tdsBuffer) BVarChar() string { _ = "STUB: not implemented"; return "" }

func readBVarCharOrPanic(r io.Reader) string { _ = "STUB: not implemented"; return "" }

func readUsVarCharOrPanic(r io.Reader) string { _ = "STUB: not implemented"; return "" }

func (r *tdsBuffer) UsVarChar() string { _ = "STUB: not implemented"; return "" }

func (r *tdsBuffer) Read(buf []byte) (copied int, err error) {
	_ = "STUB: not implemented"
	return 0, nil
}
