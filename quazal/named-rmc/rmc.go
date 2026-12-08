// Package namedrmc handles the RMC framing of Ubisoft's RendezVous 2 titles, which call methods
// by name ("PlaylistProtocol::SendStars_V2") instead of by numeric ID. nex.RMCMessage cannot
// parse it, so these protocols work on the decrypted, reassembled DATA payload. Little endian.
package namedrmc

import (
	"encoding/binary"
	"errors"
	"strings"
)

// ErrShort is returned when a payload ends before a field
var ErrShort = errors.New("namedrmc: short payload")

// Reader decodes request parameters. The first failure sticks in Err.
type Reader struct {
	Data []byte
	Err  error
}

func (r *Reader) next(n int) []byte {
	if r.Err != nil || n > len(r.Data) {
		r.Err = ErrShort
		return make([]byte, n)
	}
	b := r.Data[:n]
	r.Data = r.Data[n:]
	return b
}

// U8 reads a uint8
func (r *Reader) U8() uint8 { return r.next(1)[0] }

// Bool reads a boolean
func (r *Reader) Bool() bool { return r.U8() != 0 }

// U16 reads a uint16
func (r *Reader) U16() uint16 { return binary.LittleEndian.Uint16(r.next(2)) }

// U32 reads a uint32
func (r *Reader) U32() uint32 { return binary.LittleEndian.Uint32(r.next(4)) }

// PID reads a 16 byte profile ID, kept in wire order
func (r *Reader) PID() (p [16]byte) { copy(p[:], r.next(16)); return }

// String reads a u16 length (including the NUL) prefixed string
func (r *Reader) String() string { return strings.TrimSuffix(string(r.next(int(r.U16()))), "\x00") }

// Count reads a list length, bounded by what is left in the payload
func (r *Reader) Count(itemSize int) int {
	n := int(r.U32())
	if n < 0 || n > len(r.Data)/itemSize {
		r.Err = ErrShort
		return 0
	}
	return n
}

// Writer encodes response outputs
type Writer struct{ Data []byte }

// U8 writes a uint8
func (w *Writer) U8(v uint8) { w.Data = append(w.Data, v) }

// Bool writes a boolean
func (w *Writer) Bool(v bool) {
	if v {
		w.U8(1)
	} else {
		w.U8(0)
	}
}

// U16 writes a uint16
func (w *Writer) U16(v uint16) { w.Data = binary.LittleEndian.AppendUint16(w.Data, v) }

// U32 writes a uint32
func (w *Writer) U32(v uint32) { w.Data = binary.LittleEndian.AppendUint32(w.Data, v) }

// U64 writes a uint64
func (w *Writer) U64(v uint64) { w.Data = binary.LittleEndian.AppendUint64(w.Data, v) }

// PID writes a 16 byte profile ID
func (w *Writer) PID(p [16]byte) { w.Data = append(w.Data, p[:]...) }

// String writes a u16 length (including the NUL) prefixed string
func (w *Writer) String(s string) {
	w.U16(uint16(len(s) + 1))
	w.Data = append(append(w.Data, s...), 0)
}

// Request is a decoded RMC request
type Request struct {
	Protocol string
	Method   string // full name, e.g. "PlaylistProtocol::SendStars_V2"
	CallID   uint32
	Params   *Reader
}

// Parse decodes the request header and leaves Params on the first parameter
func Parse(payload []byte) (*Request, error) {
	r := &Reader{Data: payload}
	req := &Request{Protocol: r.String()}
	if r.U8() != 1 && r.Err == nil {
		return nil, errors.New("namedrmc: not a request")
	}
	req.CallID = r.U32()
	req.Method = r.String()
	for i := r.Count(4); i > 0; i-- { // class version container
		_ = r.String()
		r.U16()
	}
	req.Params = r
	return req, r.Err
}

// Success builds a response. The client only reads it if the method name ends in "*".
func (req *Request) Success(outputs []byte) []byte {
	w := &Writer{}
	w.String(req.Protocol)
	w.U8(0)
	w.U8(1)
	w.U32(req.CallID)
	w.String(req.Method + "*")
	return append(w.Data, outputs...)
}

// Error builds an error response
func (req *Request) Error(code uint32) []byte {
	w := &Writer{}
	w.String(req.Protocol)
	w.U8(0)
	w.U8(0)
	w.U32(code)
	w.U32(req.CallID)
	return w.Data
}
