package transfer

import (
	"bufio"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"io"
	"net"
	"strings"
)

const ChunkSize = 64 * 1024

type FileEntry struct {
	Name         string `json:"name"`
	Size         int64  `json:"size"`
	RelativePath string `json:"relative_path,omitempty"`
}

type Manifest struct {
	Files []FileEntry `json:"files"`
}

func Authenticate(conn net.Conn, secret string, asServer bool) error {
	reader := bufio.NewReader(conn)
	writer := bufio.NewWriter(conn)

	if asServer {
		line, err := reader.ReadString('\n')
		if err != nil {
			return fmt.Errorf("read auth: %w", err)
		}
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "AUTH ") {
			_, _ = writer.WriteString("ERR\n")
			_ = writer.Flush()
			return fmt.Errorf("invalid auth message")
		}
		got := strings.TrimPrefix(line, "AUTH ")
		if got != secret {
			_, _ = writer.WriteString("ERR\n")
			_ = writer.Flush()
			return fmt.Errorf("authentication failed")
		}
		if _, err := writer.WriteString("OK\n"); err != nil {
			return err
		}
		return writer.Flush()
	}

	if _, err := writer.WriteString("AUTH " + secret + "\n"); err != nil {
		return err
	}
	if err := writer.Flush(); err != nil {
		return err
	}
	line, err := reader.ReadString('\n')
	if err != nil {
		return fmt.Errorf("read auth response: %w", err)
	}
	if strings.TrimSpace(line) != "OK" {
		return fmt.Errorf("authentication rejected: shared_secret does not match on both PCs")
	}
	return nil
}

func WriteManifest(w io.Writer, manifest Manifest) error {
	data, err := json.Marshal(manifest)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "%s\n", data)
	return err
}

func ReadManifest(reader *bufio.Reader) (Manifest, error) {
	line, err := reader.ReadString('\n')
	if err != nil {
		return Manifest{}, fmt.Errorf("read manifest: %w", err)
	}
	var manifest Manifest
	if err := json.Unmarshal([]byte(strings.TrimSpace(line)), &manifest); err != nil {
		return Manifest{}, fmt.Errorf("parse manifest: %w", err)
	}
	return manifest, nil
}

func WriteFileStream(w io.Writer, r io.Reader, size int64) error {
	var written int64
	buf := make([]byte, ChunkSize)
	for written < size {
		n, err := r.Read(buf)
		if n > 0 {
			chunk := buf[:n]
			if _, err := w.Write(chunk); err != nil {
				return err
			}
			checksum := crc32.ChecksumIEEE(chunk)
			if err := binary.Write(w, binary.LittleEndian, checksum); err != nil {
				return err
			}
			written += int64(n)
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
	}
	if written != size {
		return fmt.Errorf("short write: sent %d of %d bytes", written, size)
	}
	return nil
}

func ReadFileStream(r io.Reader, w io.Writer, size int64) error {
	var read int64
	buf := make([]byte, ChunkSize)
	for read < size {
		toRead := int64(len(buf))
		if remaining := size - read; remaining < toRead {
			toRead = remaining
		}
		n, err := io.ReadFull(r, buf[:toRead])
		if err != nil {
			return err
		}
		if _, err := w.Write(buf[:n]); err != nil {
			return err
		}
		var checksum uint32
		if err := binary.Read(r, binary.LittleEndian, &checksum); err != nil {
			return fmt.Errorf("read checksum: %w", err)
		}
		if checksum != crc32.ChecksumIEEE(buf[:n]) {
			return fmt.Errorf("checksum mismatch at offset %d", read)
		}
		read += int64(n)
	}
	return nil
}

func WriteDone(conn net.Conn, transferID string) error {
	_, err := fmt.Fprintf(conn, "DONE %s\n", transferID)
	return err
}

func ReadDone(reader *bufio.Reader) (string, error) {
	line, err := reader.ReadString('\n')
	if err != nil {
		return "", fmt.Errorf("read done: %w", err)
	}
	line = strings.TrimSpace(line)
	if !strings.HasPrefix(line, "DONE ") {
		return "", fmt.Errorf("unexpected response: %s", line)
	}
	return strings.TrimPrefix(line, "DONE "), nil
}
