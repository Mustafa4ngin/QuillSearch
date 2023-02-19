package encoding

import (
	"math"
	"testing"
)

func TestVByte_SmallValues(t *testing.T) {
	enc := NewVByteEncoder()
	for v := uint64(0); v < 128; v++ {
		enc.Encode(v)
	}
	data := enc.Bytes()
	if len(data) != 128 {
		t.Fatalf("expected 128 bytes for values 0-127, got %d", len(data))
	}

	dec := NewVByteDecoder(data)
	for expected := uint64(0); expected < 128; expected++ {
		got, err := dec.Decode()
		if err != nil {
			t.Fatalf("decode error: %v", err)
		}
		if got != expected {
			t.Errorf("expected %d, got %d", expected, got)
		}
	}
}

func TestVByte_LargeValues(t *testing.T) {
	values := []uint64{128, 255, 256, 1000, 65535, 100000, 1<<32 - 1, 1 << 40}
	enc := NewVByteEncoder()
	enc.EncodeAll(values)

	dec := NewVByteDecoder(enc.Bytes())
	for _, expected := range values {
		got, err := dec.Decode()
		if err != nil {
			t.Fatalf("decode error: %v", err)
		}
		if got != expected {
			t.Errorf("expected %d, got %d", expected, got)
		}
	}
}

func TestVByte_MaxUint64(t *testing.T) {
	enc := NewVByteEncoder()
	enc.Encode(math.MaxUint64)

	dec := NewVByteDecoder(enc.Bytes())
	got, err := dec.Decode()
	if err != nil {
		t.Fatalf("decode error: %v", err)
	}
	if got != math.MaxUint64 {
		t.Errorf("expected MaxUint64, got %d", got)
	}
}

func TestVByte_Empty(t *testing.T) {
	dec := NewVByteDecoder(nil)
	_, err := dec.Decode()
	if err == nil {
		t.Fatal("expected error for empty data")
	}
}

func TestVByte_Remaining(t *testing.T) {
	enc := NewVByteEncoder()
	enc.Encode(42)
	data := enc.Bytes()

	dec := NewVByteDecoder(data)
	before := dec.Remaining()
	_, _ = dec.Decode()
	after := dec.Remaining()

	if before != len(data) {
		t.Errorf("expected remaining %d before decode, got %d", len(data), before)
	}
	if after != 0 {
		t.Errorf("expected 0 remaining after decode, got %d", after)
	}
}

func TestVByte_DecodeAll(t *testing.T) {
	values := []uint64{1, 2, 3, 100, 200, 300}
	enc := NewVByteEncoder()
	enc.EncodeAll(values)

	dec := NewVByteDecoder(enc.Bytes())
	got, err := dec.DecodeAll()
	if err != nil {
		t.Fatalf("decode error: %v", err)
	}
	if len(got) != len(values) {
		t.Fatalf("expected %d values, got %d", len(values), len(got))
	}
	for i, v := range got {
		if v != values[i] {
			t.Errorf("value[%d]: expected %d, got %d", i, values[i], v)
		}
	}
}

func TestVByte_DecodeN(t *testing.T) {
	values := []uint64{10, 20, 30, 40, 50}
	enc := NewVByteEncoder()
	enc.EncodeAll(values)

	dec := NewVByteDecoder(enc.Bytes())
	got, err := dec.DecodeN(3)
	if err != nil {
		t.Fatalf("decode error: %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("expected 3 values, got %d", len(got))
	}
	for i, v := range got {
		if v != values[i] {
			t.Errorf("value[%d]: expected %d, got %d", i, values[i], v)
		}
	}
}

func TestVByte_Reset(t *testing.T) {
	enc := NewVByteEncoder()
	enc.Encode(42)
	if enc.Len() == 0 {
		t.Fatal("expected non-zero length after encode")
	}
	enc.Reset()
	if enc.Len() != 0 {
		t.Fatalf("expected 0 length after reset, got %d", enc.Len())
	}
}

func TestDeltaEncode_Ascending(t *testing.T) {
	ids := []uint64{3, 7, 12, 20}
	deltas := DeltaEncode(ids)
	expected := []uint64{3, 4, 5, 8}
	for i, d := range deltas {
		if d != expected[i] {
			t.Errorf("delta[%d]: expected %d, got %d", i, expected[i], d)
		}
	}
}

func TestDeltaEncode_Empty(t *testing.T) {
	result := DeltaEncode(nil)
	if result != nil {
		t.Fatal("expected nil for empty input")
	}
}

func TestDeltaDecode_Roundtrip(t *testing.T) {
	ids := []uint64{1, 5, 10, 100, 1000}
	decoded := DeltaDecode(DeltaEncode(ids))
	for i, id := range decoded {
		if id != ids[i] {
			t.Errorf("roundtrip[%d]: expected %d, got %d", i, ids[i], id)
		}
	}
}

func TestFloat64Encoding_Positive(t *testing.T) {
	values := []float64{0.0, 0.5, 1.0, 100.5, math.MaxFloat64}
	for _, v := range values {
		encoded := EncodeFloat64(v)
		decoded := DecodeFloat64(encoded)
		if decoded != v {
			t.Errorf("roundtrip failed for %f: got %f", v, decoded)
		}
	}
}

func TestFloat64Encoding_Negative(t *testing.T) {
	values := []float64{-0.5, -1.0, -100.5}
	for _, v := range values {
		encoded := EncodeFloat64(v)
		decoded := DecodeFloat64(encoded)
		if decoded != v {
			t.Errorf("roundtrip failed for %f: got %f", v, decoded)
		}
	}
}

func TestFloat64Encoding_SortOrder(t *testing.T) {
	a := EncodeFloat64(1.0)
	b := EncodeFloat64(2.0)
	if compareBytes(a, b) >= 0 {
		t.Error("encoded 1.0 should sort before 2.0")
	}

	c := EncodeFloat64(-1.0)
	d := EncodeFloat64(0.0)
	if compareBytes(c, d) >= 0 {
		t.Error("encoded -1.0 should sort before 0.0")
	}
}

func TestUint32Encoding(t *testing.T) {
	values := []uint32{0, 1, 255, 65535, math.MaxUint32}
	for _, v := range values {
		encoded := EncodeUint32(v)
		decoded := DecodeUint32(encoded)
		if decoded != v {
			t.Errorf("roundtrip failed for %d: got %d", v, decoded)
		}
	}
}

func compareBytes(a, b []byte) int {
	for i := 0; i < len(a) && i < len(b); i++ {
		if a[i] < b[i] {
			return -1
		}
		if a[i] > b[i] {
			return 1
		}
	}
	return len(a) - len(b)
}