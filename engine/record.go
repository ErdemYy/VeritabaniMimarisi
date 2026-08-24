package engine

import (
	"encoding/binary"
	"hash/crc32"
)

// HeaderSize is the fixed size of the record header in bytes.
const HeaderSize = 16

// Record represents a key-value data entry on disk.
type Record struct {
	CRC       uint32
	Timestamp uint32
	KeySize   uint32
	ValueSize uint32
	Key       []byte
	Value     []byte
}

// Encode serializes the Record into a byte slice according to the binary format.
// Layout (LittleEndian): CRC32 (4) | Timestamp (4) | KeySize (4) | ValueSize (4) | Key | Value
func (r *Record) Encode() []byte {
	r.KeySize = uint32(len(r.Key))
	r.ValueSize = uint32(len(r.Value))
	r.CRC = CalculateCRC(r.Key, r.Value)

	buf := make([]byte, HeaderSize+r.KeySize+r.ValueSize)

	// Write Header (LittleEndian)
	binary.LittleEndian.PutUint32(buf[0:4], r.CRC)
	binary.LittleEndian.PutUint32(buf[4:8], r.Timestamp)
	binary.LittleEndian.PutUint32(buf[8:12], r.KeySize)
	binary.LittleEndian.PutUint32(buf[12:16], r.ValueSize)

	// Write Key and Value immediately following the header
	copy(buf[HeaderSize:HeaderSize+r.KeySize], r.Key)
	copy(buf[HeaderSize+r.KeySize:], r.Value)

	return buf
}

// DecodeHeader deserializes only the header portion from a byte slice.
func DecodeHeader(buf []byte) *Record {
	if len(buf) < HeaderSize {
		return nil
	}
	return &Record{
		CRC:       binary.LittleEndian.Uint32(buf[0:4]),
		Timestamp: binary.LittleEndian.Uint32(buf[4:8]),
		KeySize:   binary.LittleEndian.Uint32(buf[8:12]),
		ValueSize: binary.LittleEndian.Uint32(buf[12:16]),
	}
}

// CalculateCRC computes the IEEE CRC32 checksum for the given Key and Value.
func CalculateCRC(key, value []byte) uint32 {
	crc := crc32.ChecksumIEEE(key)
	crc = crc32.Update(crc, crc32.IEEETable, value)
	return crc
}

// IsTombstone returns true if the record is a deletion marker.
func (r *Record) IsTombstone() bool {
	return r.ValueSize == 0
}
