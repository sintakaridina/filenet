package transfer

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"path/filepath"
)

type SendItem struct {
	Path         string
	RelativePath string
}

func Send(peerAddr, secret string, items []SendItem) (*StagingTransfer, error) {
	if len(items) == 0 {
		return nil, fmt.Errorf("no files to send")
	}

	conn, err := net.Dial("tcp", peerAddr)
	if err != nil {
		return nil, fmt.Errorf("connect to peer: %w", err)
	}
	defer conn.Close()

	if err := Authenticate(conn, secret, false); err != nil {
		return nil, err
	}

	manifest := Manifest{Files: make([]FileEntry, 0, len(items))}
	for _, item := range items {
		info, err := os.Stat(item.Path)
		if err != nil {
			return nil, fmt.Errorf("stat %s: %w", item.Path, err)
		}
		if info.IsDir() {
			return nil, fmt.Errorf("%s is a directory (not supported in MVP)", item.Path)
		}
		name := filepath.Base(item.Path)
		manifest.Files = append(manifest.Files, FileEntry{
			Name:         name,
			Size:         info.Size(),
			RelativePath: item.RelativePath,
		})
	}

	if err := WriteManifest(conn, manifest); err != nil {
		return nil, err
	}

	for i, item := range items {
		f, err := os.Open(item.Path)
		if err != nil {
			return nil, err
		}
		entry := manifest.Files[i]
		if err := WriteFileStream(conn, f, entry.Size); err != nil {
			f.Close()
			return nil, fmt.Errorf("send %s: %w", item.Path, err)
		}
		f.Close()
	}

	reader := bufio.NewReader(conn)
	transferID, err := ReadDone(reader)
	if err != nil {
		return nil, err
	}

	return &StagingTransfer{ID: transferID}, nil
}

func ItemsFromPaths(paths []string) []SendItem {
	items := make([]SendItem, 0, len(paths))
	for _, p := range paths {
		items = append(items, SendItem{Path: p})
	}
	return items
}
