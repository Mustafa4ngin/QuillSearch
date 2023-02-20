package storage

import (
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"os"
	"path/filepath"
	"sort"
	"time"
)

const segmentMagic = uint32(0x51534547) // "QSEG"

// SegmentMeta contains metadata about a segment file.
type SegmentMeta struct {
	ID        uint64
	DocCount  int
	TermCount int
	ByteSize  int64
	CreatedAt time.Time
	MinDocID  uint64
	MaxDocID  uint64
	Level     int
}

// SegmentWriter writes term-posting pairs to a segment file on disk.
// Segment format:
//   [magic(4)] [version(2)] [termCount(4)]
//   for each term:
//     [termLen(2)] [term] [dataLen(4)] [postingData]
//   [footer: checksum(4)]
type SegmentWriter struct {
	file     *os.File
	path     string
	terms    []segEntry
	docCount int
	minDoc   uint64
	maxDoc   uint64
}

type segEntry struct {
	term string
	data []byte
}

// NewSegmentWriter creates a new segment writer for the given path.
func NewSegmentWriter(path string) (*SegmentWriter, error) {
	f, err := os.Create(path)
	if err != nil {
		return nil, fmt.Errorf("segment create: %w", err)
	}
	return &SegmentWriter{
		file:   f,
		path:   path,
		minDoc: ^uint64(0),
	}, nil
}

// AddTerm adds a term and its encoded posting list data to the segment.
func (sw *SegmentWriter) AddTerm(term string, postingData []byte, minDocID, maxDocID uint64) {
	sw.terms = append(sw.terms, segEntry{term: term, data: postingData})
	if minDocID < sw.minDoc {
		sw.minDoc = minDocID
	}
	if maxDocID > sw.maxDoc {
		sw.maxDoc = maxDocID
	}
}

// SetDocCount sets the number of documents in this segment.
func (sw *SegmentWriter) SetDocCount(n int) {
	sw.docCount = n
}

// Finalize writes all data to disk and closes the file.
func (sw *SegmentWriter) Finalize() (*SegmentMeta, error) {
	sort.Slice(sw.terms, func(i, j int) bool {
		return sw.terms[i].term < sw.terms[j].term
	})

	hasher := crc32.NewIEEE()
	write := func(data []byte) error {
		hasher.Write(data)
		_, err := sw.file.Write(data)
		return err
	}

	// Header
	header := make([]byte, 10)
	binary.LittleEndian.PutUint32(header[0:4], segmentMagic)
	binary.LittleEndian.PutUint16(header[4:6], 1) // version
	binary.LittleEndian.PutUint32(header[6:10], uint32(len(sw.terms)))
	if err := write(header); err != nil {
		sw.file.Close()
		return nil, fmt.Errorf("segment write header: %w", err)
	}

	// Terms
	totalBytes := int64(10)
	for _, entry := range sw.terms {
		termBytes := []byte(entry.term)
		termHeader := make([]byte, 6)
		binary.LittleEndian.PutUint16(termHeader[0:2], uint16(len(termBytes)))
		binary.LittleEndian.PutUint32(termHeader[2:6], uint32(len(entry.data)))

		if err := write(termHeader); err != nil {
			sw.file.Close()
			return nil, err
		}
		if err := write(termBytes); err != nil {
			sw.file.Close()
			return nil, err
		}
		if err := write(entry.data); err != nil {
			sw.file.Close()
			return nil, err
		}
		totalBytes += int64(6 + len(termBytes) + len(entry.data))
	}

	// Footer checksum
	checksum := make([]byte, 4)
	binary.LittleEndian.PutUint32(checksum, hasher.Sum32())
	if _, err := sw.file.Write(checksum); err != nil {
		sw.file.Close()
		return nil, err
	}
	totalBytes += 4

	if err := sw.file.Close(); err != nil {
		return nil, err
	}

	return &SegmentMeta{
		DocCount:  sw.docCount,
		TermCount: len(sw.terms),
		ByteSize:  totalBytes,
		CreatedAt: time.Now(),
		MinDocID:  sw.minDoc,
		MaxDocID:  sw.maxDoc,
	}, nil
}

// SegmentReader reads term-posting pairs from a segment file.
type SegmentReader struct {
	path  string
	terms map[string][]byte
}

// OpenSegmentReader opens an existing segment for reading.
func OpenSegmentReader(path string) (*SegmentReader, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("segment read: %w", err)
	}

	if len(data) < 14 {
		return nil, fmt.Errorf("segment too short: %d bytes", len(data))
	}

	magic := binary.LittleEndian.Uint32(data[0:4])
	if magic != segmentMagic {
		return nil, fmt.Errorf("segment: bad magic %x", magic)
	}

	// Verify checksum
	storedChecksum := binary.LittleEndian.Uint32(data[len(data)-4:])
	computedChecksum := crc32.ChecksumIEEE(data[:len(data)-4])
	if storedChecksum != computedChecksum {
		return nil, fmt.Errorf("segment: checksum mismatch")
	}

	termCount := binary.LittleEndian.Uint32(data[6:10])
	terms := make(map[string][]byte, termCount)

	offset := 10
	for i := uint32(0); i < termCount; i++ {
		if offset+6 > len(data)-4 {
			return nil, fmt.Errorf("segment: truncated at term %d", i)
		}

		termLen := int(binary.LittleEndian.Uint16(data[offset:]))
		dataLen := int(binary.LittleEndian.Uint32(data[offset+2:]))
		offset += 6

		if offset+termLen+dataLen > len(data)-4 {
			return nil, fmt.Errorf("segment: data extends past end")
		}

		term := string(data[offset : offset+termLen])
		offset += termLen

		postingData := make([]byte, dataLen)
		copy(postingData, data[offset:offset+dataLen])
		offset += dataLen

		terms[term] = postingData
	}

	return &SegmentReader{path: path, terms: terms}, nil
}

// GetTerm returns the posting data for a term, or nil if not found.
func (sr *SegmentReader) GetTerm(term string) []byte {
	return sr.terms[term]
}

// Terms returns all terms in the segment.
func (sr *SegmentReader) Terms() []string {
	result := make([]string, 0, len(sr.terms))
	for t := range sr.terms {
		result = append(result, t)
	}
	sort.Strings(result)
	return result
}

// TermCount returns the number of terms in the segment.
func (sr *SegmentReader) TermCount() int {
	return len(sr.terms)
}

// SegmentPath returns a standardized segment file path.
func SegmentPath(dir string, id uint64) string {
	return filepath.Join(dir, fmt.Sprintf("segment_%06d.seg", id))
}