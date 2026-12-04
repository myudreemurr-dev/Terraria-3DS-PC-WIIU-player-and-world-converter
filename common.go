package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"math"
)

var errFormat = errors.New("unrecognised file format")

type bw struct{ bytes.Buffer }

func (w *bw) u8(v int) { w.WriteByte(byte(v)) }
func (w *bw) bool(v bool) {
	if v {
		w.WriteByte(1)
	} else {
		w.WriteByte(0)
	}
}
func (w *bw) i16(v int) {
	var b [2]byte
	binary.LittleEndian.PutUint16(b[:], uint16(int16(v)))
	w.Write(b[:])
}
func (w *bw) u16(v int) { var b [2]byte; binary.LittleEndian.PutUint16(b[:], uint16(v)); w.Write(b[:]) }
func (w *bw) i32(v int) {
	var b [4]byte
	binary.LittleEndian.PutUint32(b[:], uint32(int32(v)))
	w.Write(b[:])
}
func (w *bw) i64(v int64) {
	var b [8]byte
	binary.LittleEndian.PutUint64(b[:], uint64(v))
	w.Write(b[:])
}
func (w *bw) f32(v float32) { w.i32(int(int32(math.Float32bits(v)))) }
func (w *bw) f64(v float64) {
	var b [8]byte
	binary.LittleEndian.PutUint64(b[:], math.Float64bits(v))
	w.Write(b[:])
}
func (w *bw) str(s string) {
	n := len(s)
	for {
		b := n & 127
		n >>= 7
		if n != 0 {
			b |= 128
		}
		w.WriteByte(byte(b))
		if n == 0 {
			break
		}
	}
	w.WriteString(s)
}

// lecture big-endian (Wii U)
type br struct {
	b []byte
	p int
}

func (r *br) u8() int  { v := r.b[r.p]; r.p++; return int(v) }
func (r *br) i16() int { v := int16(binary.BigEndian.Uint16(r.b[r.p:])); r.p += 2; return int(v) }
func (r *br) u16() int { v := binary.BigEndian.Uint16(r.b[r.p:]); r.p += 2; return int(v) }
func (r *br) i32() int { v := int32(binary.BigEndian.Uint32(r.b[r.p:])); r.p += 4; return int(v) }
func (r *br) f32() float32 {
	v := math.Float32frombits(binary.BigEndian.Uint32(r.b[r.p:]))
	r.p += 4
	return v
}
func (r *br) str() string {
	n := 0
	sh := 0
	for {
		c := r.u8()
		n |= (c & 0x7f) << sh
		sh += 7
		if c&0x80 == 0 {
			break
		}
	}
	s := string(r.b[r.p : r.p+n])
	r.p += n
	return s
}

func le32(b []byte) int { return int(int32(binary.LittleEndian.Uint32(b))) }

func f32le(b []byte) float32 { return math.Float32frombits(binary.LittleEndian.Uint32(b)) }
