package encoding

import (
	"encoding/binary"
	"errors"
	"io"
	"math"
)

// VByteEncoder encodes unsigned integers using variable-byte encoding.
// Small values use fewer bytes: values < 128 use 1 byte, < 16384 use 2, etc.
// The high bit of each byte signals whether more bytes follow (0 = last byte).
type VByteEncoder struct {
	buf []byte
}

func NewVByteEncoder() *VByteEncoder {
	return &VByteEncoder{buf: make([]byte, 0, 256)}
}

// Encode appends a variable-byte encoded uint64 to the internal buffer.
func (e *VByteEncoder) Encode(v uint64) {
	for v >= 0x80 {
		e.buf = append(e.buf, byte(v)|0x80)
		v >>= 7
	}
	e.buf = append(e.buf, byte(v))
}

// EncodeAll encodes a slice of uint64 values.
func (e *VByteEncoder) EncodeAll(values []uint64) {
	for _, v := range values {
		e.Encode(v)
	}
}

// Bytes returns the encoded bytes and resets the buffer.
func (e *VByteEncoder) Bytes() []byte {
	out := make([]byte, len(e.buf))
	copy(out, e.buf)
	e.buf = e.buf[:0]
	return out
}

// BytesCopy returns a copy of the encoded bytes without resetting.
func (e *VByteEncoder) BytesCopy() []byte {
	out := make([]byte, len(e.buf))
	copy(out, e.buf)
	return out
}

// Reset clears the encoder buffer.
func (e *VByteEncoder) Reset() {
	e.buf = e.buf[:0]
}

// Len returns the current encoded length.
func (e *VByteEncoder) Len() int {
	return len(e.buf)
}

// VByteDecoder decodes variable-byte encoded data.
type VByteDecoder struct {
	data []byte
	pos  int
}

func NewVByteDecoder(data []byte) *VByteDecoder {
	return &VByteDecoder{data: data}
}

// Decode reads and returns the next variable-byte encoded uint64.
func (d *VByteDecoder) Decode() (uint64, error) {
	if d.pos >= len(d.data) {
		return 0, io.EOF
	}

	var result uint64
	var shift uint

	for {
		if d.pos >= len(d.data) {
			return 0, errors.New("vbyte: unexpected end of data")
		}

		b := d.data[d.pos]
		d.pos++

		result |= uint64(b&0x7F) << shift
		if b&0x80 == 0 {
			return result, nil
		}

		shift += 7
		if shift > 63 {
			return 0, errors.New("vbyte: varint overflow")
		}
	}
}

// DecodeN reads n values from the buffer.
func (d *VByteDecoder) DecodeN(n int) ([]uint64, error) {
	result := make([]uint64, 0, n)
	for i := 0; i < n; i++ {
		v, err := d.Decode()
		if err != nil {
			return result, err
		}
		result = append(result, v)
	}
	return result, nil
}

// DecodeAll reads all remaining values from the buffer.
func (d *VByteDecoder) DecodeAll() ([]uint64, error) {
	var result []uint64
	for d.pos < len(d.data) {
		v, err := d.Decode()
		if err != nil {
			return result, err
		}
		result = append(result, v)
	}
	return result, nil
}

// Remaining returns the number of unread bytes.
func (d *VByteDecoder) Remaining() int {
	return len(d.data) - d.pos
}

// DeltaEncode converts an ascending sequence of doc IDs into deltas.
// [3, 7, 12, 20] -> [3, 4, 5, 8]
func DeltaEncode(ids []uint64) []uint64 {
	if len(ids) == 0 {
		return nil
	}
	deltas := make([]uint64, len(ids))
	deltas[0] = ids[0]
	for i := 1; i < len(ids); i++ {
		deltas[i] = ids[i] - ids[i-1]
	}
	return deltas
}

// DeltaDecode reverses delta encoding.
// [3, 4, 5, 8] -> [3, 7, 12, 20]
func DeltaDecode(deltas []uint64) []uint64 {
	if len(deltas) == 0 {
		return nil
	}
	ids := make([]uint64, len(deltas))
	ids[0] = deltas[0]
	for i := 1; i < len(deltas); i++ {
		ids[i] = ids[i-1] + deltas[i]
	}
	return ids
}

// EncodeUint32 encodes a uint32 in little-endian.
func EncodeUint32(v uint32) []byte {
	b := make([]byte, 4)
	binary.LittleEndian.PutUint32(b, v)
	return b
}

// DecodeUint32 decodes a little-endian uint32.
func DecodeUint32(b []byte) uint32 {
	return binary.LittleEndian.Uint32(b)
}

// EncodeFloat64 encodes a float64 for lexicographic sorting.
func EncodeFloat64(f float64) []byte {
	bits := math.Float64bits(f)
	b := make([]byte, 8)
	binary.BigEndian.PutUint64(b, bits)
	if f >= 0 {
		b[0] ^= 0x80
	} else {
		for i := range b {
			b[i] ^= 0xFF
		}
	}
	return b
}

// DecodeFloat64 reverses EncodeFloat64.
func DecodeFloat64(b []byte) float64 {
	buf := make([]byte, 8)
	copy(buf, b)
	if buf[0]&0x80 != 0 {
		buf[0] ^= 0x80
	} else {
		for i := range buf {
			buf[i] ^= 0xFF
		}
	}
	bits := binary.BigEndian.Uint64(buf)
	return math.Float64frombits(bits)
}