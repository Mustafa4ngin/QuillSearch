package storage

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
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

// Size returns the current WAL file size in bytes.
func (w *WAL) Size() (int64, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if err := w.writer.Flush(); err != nil {
		return 0, fmt.Errorf("wal flush for size: %w", err)
	}
	info, err := w.file.Stat()
	if err != nil {
		return 0, fmt.Errorf("wal stat: %w", err)
	}
	return info.Size(), nil
}

// Path returns the WAL file path.
func (w *WAL) Path() string {
	return w.path
}

// WALRotator manages WAL rotation by creating new WAL files when the
// active WAL exceeds MaxSize bytes. Old WAL files are archived to a
// subdirectory for potential recovery.
type WALRotator struct {
	mu         sync.Mutex
	dir        string
	maxSize    int64
	wal        *WAL
	generation uint64
	archiveDir string
}

// WALRotatorConfig configures WAL rotation behavior.
type WALRotatorConfig struct {
	Dir     string
	MaxSize int64 // maximum WAL size in bytes before rotation
}

// DefaultWALRotatorConfig returns a config with sensible defaults.
func DefaultWALRotatorConfig(dir string) WALRotatorConfig {
	return WALRotatorConfig{
		Dir:     dir,
		MaxSize: 64 * 1024 * 1024, // 64 MB
	}
}

// NewWALRotator creates a WAL rotator that rotates WAL files at maxSize.
func NewWALRotator(config WALRotatorConfig) (*WALRotator, error) {
	if config.MaxSize <= 0 {
		config.MaxSize = 64 * 1024 * 1024
	}
	archiveDir := filepath.Join(config.Dir, "wal_archive")
	if err := os.MkdirAll(archiveDir, 0755); err != nil {
		return nil, fmt.Errorf("wal archive mkdir: %w", err)
	}

	walPath := filepath.Join(config.Dir, "wal.log")
	wal, err := OpenWAL(walPath)
	if err != nil {
		return nil, err
	}

	return &WALRotator{
		dir:        config.Dir,
		maxSize:    config.MaxSize,
		wal:        wal,
		archiveDir: archiveDir,
	}, nil
}

// WAL returns the current active WAL.
func (r *WALRotator) WAL() *WAL {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.wal
}

// Append writes an entry and rotates if the WAL exceeds maxSize.
func (r *WALRotator) Append(entry WALEntry) (uint64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	seq, err := r.wal.Append(entry)
	if err != nil {
		return 0, err
	}

	// Check if rotation is needed
	size, err := r.wal.Size()
	if err == nil && size >= r.maxSize {
		if rotErr := r.rotateLocked(); rotErr != nil {
			return seq, nil // don't fail the append, just skip rotation
		}
	}

	return seq, nil
}

// Rotate forces a WAL rotation, archiving the current WAL and opening a new one.
func (r *WALRotator) Rotate() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.rotateLocked()
}

func (r *WALRotator) rotateLocked() error {
	if err := r.wal.Sync(); err != nil {
		return fmt.Errorf("wal sync before rotate: %w", err)
	}

	// Archive current WAL
	r.generation++
	archiveName := fmt.Sprintf("wal_%06d.log", r.generation)
	archivePath := filepath.Join(r.archiveDir, archiveName)

	if err := r.wal.Close(); err != nil {
		return fmt.Errorf("wal close for rotate: %w", err)
	}

	currentPath := filepath.Join(r.dir, "wal.log")
	if err := os.Rename(currentPath, archivePath); err != nil {
		return fmt.Errorf("wal rename: %w", err)
	}

	// Open new WAL
	newWAL, err := OpenWAL(currentPath)
	if err != nil {
		return fmt.Errorf("wal open new: %w", err)
	}
	r.wal = newWAL
	return nil
}

// Generation returns the current rotation generation number.
func (r *WALRotator) Generation() uint64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.generation
}

// ArchivedCount returns the number of archived WAL files.
func (r *WALRotator) ArchivedCount() (int, error) {
	entries, err := os.ReadDir(r.archiveDir)
	if err != nil {
		return 0, err
	}
	count := 0
	for _, e := range entries {
		if filepath.Ext(e.Name()) == ".log" {
			count++
		}
	}
	return count, nil
}

// CleanArchive removes archived WAL files older than the specified count.
func (r *WALRotator) CleanArchive(keepCount int) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	entries, err := os.ReadDir(r.archiveDir)
	if err != nil {
		return err
	}

	var logFiles []string
	for _, e := range entries {
		if filepath.Ext(e.Name()) == ".log" {
			logFiles = append(logFiles, filepath.Join(r.archiveDir, e.Name()))
		}
	}

	if len(logFiles) <= keepCount {
		return nil
	}

	// Remove oldest files (sorted by name which includes generation)
	toRemove := logFiles[:len(logFiles)-keepCount]
	for _, path := range toRemove {
		if err := os.Remove(path); err != nil {
			return fmt.Errorf("clean archive: %w", err)
		}
	}
	return nil
}

// Close closes the current active WAL.
func (r *WALRotator) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.wal.Close()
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