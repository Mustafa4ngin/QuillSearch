package storage

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"sync"
)

// WALEntryType identifies the type of a WAL entry.
type WALEntryType byte

const (
	WALEntryIndex  WALEntryType = 1
	WALEntryDelete WALEntryType = 2
	WALEntryCommit WALEntryType = 3
)

const walMagic = uint32(0x514C5347) // "QLSG"

// WALEntry represents a single write-ahead log entry.
type WALEntry struct {
	Type    WALEntryType
	DocID   string
	Field   string
	Payload []byte
	SeqNum  uint64
}

// WAL provides crash-safe write-ahead logging. Operations are first written
// to the WAL, then applied to the in-memory index. On recovery, the WAL
// is replayed to restore state.
type WAL struct {
	mu      sync.Mutex
	file    *os.File
	writer  *bufio.Writer
	path    string
	seqNum  uint64
	synced  bool
}

// OpenWAL opens or creates a write-ahead log at the given path.
func OpenWAL(path string) (*WAL, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0644)
	if err != nil {
		return nil, fmt.Errorf("wal open: %w", err)
	}

	return &WAL{
		file:   f,
		writer: bufio.NewWriterSize(f, 64*1024),
		path:   path,
	}, nil
}

// Append writes a new entry to the WAL. Returns the sequence number assigned.
func (w *WAL) Append(entry WALEntry) (uint64, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	w.seqNum++
	entry.SeqNum = w.seqNum

	data := encodeWALEntry(entry)
	checksum := crc32.ChecksumIEEE(data)

	// Write: [magic(4)] [length(4)] [checksum(4)] [data(N)]
	header := make([]byte, 12)
	binary.LittleEndian.PutUint32(header[0:4], walMagic)
	binary.LittleEndian.PutUint32(header[4:8], uint32(len(data)))
	binary.LittleEndian.PutUint32(header[8:12], checksum)

	if _, err := w.writer.Write(header); err != nil {
		return 0, fmt.Errorf("wal write header: %w", err)
	}
	if _, err := w.writer.Write(data); err != nil {
		return 0, fmt.Errorf("wal write data: %w", err)
	}

	w.synced = false
	return w.seqNum, nil
}

// Sync flushes the WAL to disk.
func (w *WAL) Sync() error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.synced {
		return nil
	}

	if err := w.writer.Flush(); err != nil {
		return fmt.Errorf("wal flush: %w", err)
	}
	if err := w.file.Sync(); err != nil {
		return fmt.Errorf("wal sync: %w", err)
	}
	w.synced = true
	return nil
}

// Replay reads all entries from the WAL and calls fn for each.
func (w *WAL) Replay(fn func(WALEntry) error) error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if _, err := w.file.Seek(0, io.SeekStart); err != nil {
		return fmt.Errorf("wal seek: %w", err)
	}

	reader := bufio.NewReader(w.file)
	header := make([]byte, 12)

	for {
		_, err := io.ReadFull(reader, header)
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("wal read header: %w", err)
		}

		magic := binary.LittleEndian.Uint32(header[0:4])
		if magic != walMagic {
			return fmt.Errorf("wal: bad magic %x", magic)
		}

		length := binary.LittleEndian.Uint32(header[4:8])
		checksum := binary.LittleEndian.Uint32(header[8:12])

		data := make([]byte, length)
		if _, err := io.ReadFull(reader, data); err != nil {
			return fmt.Errorf("wal read data: %w", err)
		}

		if crc32.ChecksumIEEE(data) != checksum {
			return fmt.Errorf("wal: checksum mismatch at seq %d", w.seqNum)
		}

		entry, err := decodeWALEntry(data)
		if err != nil {
			return fmt.Errorf("wal decode: %w", err)
		}

		w.seqNum = entry.SeqNum
		if err := fn(entry); err != nil {
			return err
		}
	}

	return nil
}

// Truncate clears the WAL after a successful checkpoint.
func (w *WAL) Truncate() error {
	w.mu.Lock()
	defer w.mu.Unlock()

	w.writer.Reset(w.file)
	if err := w.file.Truncate(0); err != nil {
		return fmt.Errorf("wal truncate: %w", err)
	}
	if _, err := w.file.Seek(0, io.SeekStart); err != nil {
		return fmt.Errorf("wal seek: %w", err)
	}
	w.writer = bufio.NewWriterSize(w.file, 64*1024)
	return nil
}

// Close flushes and closes the WAL.
func (w *WAL) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if err := w.writer.Flush(); err != nil {
		return err
	}
	return w.file.Close()
}

// SeqNum returns the current sequence number.
func (w *WAL) SeqNum() uint64 {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.seqNum
}

func encodeWALEntry(e WALEntry) []byte {
	docIDBytes := []byte(e.DocID)
	fieldBytes := []byte(e.Field)

	// [seqNum(8)] [type(1)] [docIDLen(2)] [docID] [fieldLen(2)] [field] [payloadLen(4)] [payload]
	size := 8 + 1 + 2 + len(docIDBytes) + 2 + len(fieldBytes) + 4 + len(e.Payload)
	buf := make([]byte, size)
	offset := 0

	binary.LittleEndian.PutUint64(buf[offset:], e.SeqNum)
	offset += 8

	buf[offset] = byte(e.Type)
	offset++

	binary.LittleEndian.PutUint16(buf[offset:], uint16(len(docIDBytes)))
	offset += 2
	copy(buf[offset:], docIDBytes)
	offset += len(docIDBytes)

	binary.LittleEndian.PutUint16(buf[offset:], uint16(len(fieldBytes)))
	offset += 2
	copy(buf[offset:], fieldBytes)
	offset += len(fieldBytes)

	binary.LittleEndian.PutUint32(buf[offset:], uint32(len(e.Payload)))
	offset += 4
	copy(buf[offset:], e.Payload)

	return buf
}

func decodeWALEntry(data []byte) (WALEntry, error) {
	if len(data) < 13 {
		return WALEntry{}, fmt.Errorf("wal entry too short: %d bytes", len(data))
	}

	var e WALEntry
	offset := 0

	e.SeqNum = binary.LittleEndian.Uint64(data[offset:])
	offset += 8

	e.Type = WALEntryType(data[offset])
	offset++

	docIDLen := int(binary.LittleEndian.Uint16(data[offset:]))
	offset += 2
	if offset+docIDLen > len(data) {
		return WALEntry{}, fmt.Errorf("wal: docID extends past data")
	}
	e.DocID = string(data[offset : offset+docIDLen])
	offset += docIDLen

	fieldLen := int(binary.LittleEndian.Uint16(data[offset:]))
	offset += 2
	if offset+fieldLen > len(data) {
		return WALEntry{}, fmt.Errorf("wal: field extends past data")
	}
	e.Field = string(data[offset : offset+fieldLen])
	offset += fieldLen

	payloadLen := int(binary.LittleEndian.Uint32(data[offset:]))
	offset += 4
	if offset+payloadLen > len(data) {
		return WALEntry{}, fmt.Errorf("wal: payload extends past data")
	}
	e.Payload = data[offset : offset+payloadLen]

	return e, nil
}