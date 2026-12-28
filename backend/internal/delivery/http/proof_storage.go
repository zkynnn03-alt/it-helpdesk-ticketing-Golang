package http

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"

	"it-helpdesk-ticketing-golang/backend/internal/repository"
)

var errInvalidProofImage = errors.New("invalid resolution proof image")

type ProofStorage interface {
	Store(int64, string, []byte) (repository.ResolutionProof, error)
	Delete(repository.ResolutionProof) error
	Open(repository.ResolutionProof) (*os.File, error)
	MaxBytes() int64
}

type localProofStorage struct {
	root     string
	maxBytes int64
}

func NewLocalProofStorage(root string, maxBytes int64) (ProofStorage, error) {
	if strings.TrimSpace(root) == "" {
		return nil, errors.New("ticket proof directory must not be empty")
	}
	if maxBytes < 1 {
		return nil, errors.New("ticket proof size limit must be greater than zero")
	}
	absoluteRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("resolve ticket proof directory: %w", err)
	}
	if err := os.MkdirAll(absoluteRoot, 0o700); err != nil {
		return nil, fmt.Errorf("create ticket proof directory: %w", err)
	}
	return &localProofStorage{root: absoluteRoot, maxBytes: maxBytes}, nil
}

func (s *localProofStorage) Store(ticketID int64, originalName string, content []byte) (repository.ResolutionProof, error) {
	if ticketID < 1 || len(content) == 0 || int64(len(content)) > s.maxBytes {
		return repository.ResolutionProof{}, errInvalidProofImage
	}
	if strings.TrimSpace(originalName) == "" || utf8.RuneCountInString(originalName) > 255 {
		return repository.ResolutionProof{}, errInvalidProofImage
	}

	mimeType, extension, width, height, err := inspectProofImage(content)
	if err != nil || width < 1 || height < 1 || width > 8000 || height > 8000 {
		return repository.ResolutionProof{}, errInvalidProofImage
	}

	filename, err := newProofFilename(extension)
	if err != nil {
		return repository.ResolutionProof{}, fmt.Errorf("generate ticket proof filename: %w", err)
	}
	relativePath := path.Join("ticket-proofs", strconv.FormatInt(ticketID, 10), filename)
	fullPath, err := s.resolvePath("local", relativePath)
	if err != nil {
		return repository.ResolutionProof{}, err
	}
	if err := os.MkdirAll(filepath.Dir(fullPath), 0o700); err != nil {
		return repository.ResolutionProof{}, fmt.Errorf("create ticket proof directory: %w", err)
	}

	file, err := os.OpenFile(fullPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return repository.ResolutionProof{}, fmt.Errorf("create ticket proof file: %w", err)
	}
	if _, err := io.Copy(file, bytes.NewReader(content)); err != nil {
		_ = file.Close()
		_ = os.Remove(fullPath)
		return repository.ResolutionProof{}, fmt.Errorf("write ticket proof file: %w", err)
	}
	if err := file.Sync(); err != nil {
		_ = file.Close()
		_ = os.Remove(fullPath)
		return repository.ResolutionProof{}, fmt.Errorf("sync ticket proof file: %w", err)
	}
	if err := file.Close(); err != nil {
		_ = os.Remove(fullPath)
		return repository.ResolutionProof{}, fmt.Errorf("close ticket proof file: %w", err)
	}

	checksum := sha256.Sum256(content)
	return repository.ResolutionProof{
		Disk:         "local",
		Path:         relativePath,
		OriginalName: originalName,
		MIMEType:     mimeType,
		SizeBytes:    int64(len(content)),
		Checksum:     hex.EncodeToString(checksum[:]),
	}, nil
}

func (s *localProofStorage) Delete(proof repository.ResolutionProof) error {
	fullPath, err := s.resolvePath(proof.Disk, proof.Path)
	if err != nil {
		return err
	}
	if err := os.Remove(fullPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("delete ticket proof file: %w", err)
	}
	return nil
}

func (s *localProofStorage) Open(proof repository.ResolutionProof) (*os.File, error) {
	fullPath, err := s.resolvePath(proof.Disk, proof.Path)
	if err != nil {
		return nil, err
	}
	file, err := os.Open(fullPath)
	if err != nil {
		return nil, fmt.Errorf("open ticket proof file: %w", err)
	}
	return file, nil
}

func (s *localProofStorage) MaxBytes() int64 {
	return s.maxBytes
}

func (s *localProofStorage) resolvePath(disk, relativePath string) (string, error) {
	if disk != "local" || relativePath == "" || strings.Contains(relativePath, `\`) {
		return "", errors.New("invalid ticket proof location")
	}
	cleanPath := path.Clean(relativePath)
	if cleanPath != relativePath || !strings.HasPrefix(cleanPath, "ticket-proofs/") {
		return "", errors.New("invalid ticket proof location")
	}
	fullPath := filepath.Join(s.root, filepath.FromSlash(cleanPath))
	relativeToRoot, err := filepath.Rel(s.root, fullPath)
	if err != nil || relativeToRoot == "." || relativeToRoot == ".." ||
		strings.HasPrefix(relativeToRoot, ".."+string(filepath.Separator)) {
		return "", errors.New("invalid ticket proof location")
	}
	return fullPath, nil
}

func inspectProofImage(content []byte) (mimeType, extension string, width, height int, err error) {
	if len(content) >= 12 && string(content[0:4]) == "RIFF" && string(content[8:12]) == "WEBP" {
		width, height, err = webPDimensions(content)
		return "image/webp", ".webp", width, height, err
	}
	config, format, err := image.DecodeConfig(bytes.NewReader(content))
	if err != nil {
		return "", "", 0, 0, err
	}
	switch format {
	case "jpeg":
		return "image/jpeg", ".jpg", config.Width, config.Height, nil
	case "png":
		return "image/png", ".png", config.Width, config.Height, nil
	default:
		return "", "", 0, 0, errInvalidProofImage
	}
}

func webPDimensions(content []byte) (int, int, error) {
	riffSize := uint64(binary.LittleEndian.Uint32(content[4:8]))
	if riffSize+8 > uint64(len(content)) {
		return 0, 0, errInvalidProofImage
	}
	end := int(riffSize + 8)
	for offset := 12; offset+8 <= end; {
		chunkType := string(content[offset : offset+4])
		chunkSize := uint64(binary.LittleEndian.Uint32(content[offset+4 : offset+8]))
		chunkStart := offset + 8
		chunkEnd := uint64(chunkStart) + chunkSize
		if chunkEnd > uint64(end) {
			return 0, 0, errInvalidProofImage
		}
		chunk := content[chunkStart:int(chunkEnd)]
		switch chunkType {
		case "VP8X":
			if len(chunk) < 10 {
				return 0, 0, errInvalidProofImage
			}
			width := 1 + int(chunk[4]) + int(chunk[5])<<8 + int(chunk[6])<<16
			height := 1 + int(chunk[7]) + int(chunk[8])<<8 + int(chunk[9])<<16
			return width, height, nil
		case "VP8 ":
			if len(chunk) < 10 || chunk[3] != 0x9d || chunk[4] != 0x01 || chunk[5] != 0x2a {
				return 0, 0, errInvalidProofImage
			}
			width := int(binary.LittleEndian.Uint16(chunk[6:8]) & 0x3fff)
			height := int(binary.LittleEndian.Uint16(chunk[8:10]) & 0x3fff)
			return width, height, nil
		case "VP8L":
			if len(chunk) < 5 || chunk[0] != 0x2f {
				return 0, 0, errInvalidProofImage
			}
			width := 1 + int(chunk[1]) + int(chunk[2]&0x3f)<<8
			height := 1 + int(chunk[2]>>6) + int(chunk[3])<<2 + int(chunk[4]&0x0f)<<10
			return width, height, nil
		}
		offset = int(chunkEnd) + int(chunkSize&1)
	}
	return 0, 0, errInvalidProofImage
}

func newProofFilename(extension string) (string, error) {
	var random [16]byte
	if _, err := rand.Read(random[:]); err != nil {
		return "", err
	}
	random[6] = (random[6] & 0x0f) | 0x40
	random[8] = (random[8] & 0x3f) | 0x80
	encoded := hex.EncodeToString(random[:])
	uuid := encoded[:8] + "-" + encoded[8:12] + "-" + encoded[12:16] + "-" + encoded[16:20] + "-" + encoded[20:]
	return uuid + extension, nil
}
