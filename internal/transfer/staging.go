package transfer

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Staging struct {
	baseDir string
	mu      sync.RWMutex
	current *StagingTransfer
}

type StagingTransfer struct {
	ID        string
	Dir       string
	Files     []string
	CreatedAt time.Time
}

func NewStaging(baseDir string) (*Staging, error) {
	if err := os.MkdirAll(baseDir, 0o755); err != nil {
		return nil, fmt.Errorf("create staging base: %w", err)
	}
	return &Staging{baseDir: baseDir}, nil
}

func (s *Staging) CreateTransfer(manifest Manifest) (*StagingTransfer, error) {
	id := fmt.Sprintf("transfer-%d", time.Now().UnixNano())
	dir := filepath.Join(s.baseDir, id)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	t := &StagingTransfer{
		ID:        id,
		Dir:       dir,
		CreatedAt: time.Now(),
	}
	s.mu.Lock()
	s.current = t
	s.mu.Unlock()
	return t, nil
}

func (s *Staging) Current() *StagingTransfer {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.current == nil {
		return nil
	}
	cp := *s.current
	return &cp
}

func (s *Staging) SetCurrent(t *StagingTransfer) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.current = t
}

func (t *StagingTransfer) ReceiveFile(entry FileEntry, r io.Reader) (string, error) {
	destName := entry.Name
	if entry.RelativePath != "" {
		destName = entry.RelativePath
	}
	destPath := filepath.Join(t.Dir, filepath.FromSlash(destName))
	if err := os.MkdirAll(filepath.Dir(destPath), 0o755); err != nil {
		return "", err
	}
	f, err := os.Create(destPath)
	if err != nil {
		return "", err
	}
	defer f.Close()

	if err := ReadFileStream(r, f, entry.Size); err != nil {
		return "", err
	}
	t.Files = append(t.Files, destPath)
	return destPath, nil
}

func uniqueDestPath(destDir, name string) string {
	dest := filepath.Join(destDir, name)
	if _, err := os.Stat(dest); os.IsNotExist(err) {
		return dest
	}
	ext := filepath.Ext(name)
	base := name[:len(name)-len(ext)]
	for i := 1; i < 1000; i++ {
		candidate := filepath.Join(destDir, fmt.Sprintf("%s (%d)%s", base, i, ext))
		if _, err := os.Stat(candidate); os.IsNotExist(err) {
			return candidate
		}
	}
	return filepath.Join(destDir, fmt.Sprintf("%s-%d%s", base, time.Now().UnixNano(), ext))
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Close()
}

func (t *StagingTransfer) PasteTo(destDir string) ([]string, error) {
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return nil, err
	}
	var pasted []string
	for _, src := range t.Files {
		name := filepath.Base(src)
		dest := uniqueDestPath(destDir, name)
		if err := copyFile(src, dest); err != nil {
			return pasted, fmt.Errorf("paste %s: %w", name, err)
		}
		pasted = append(pasted, dest)
	}
	return pasted, nil
}

func (s *Staging) ClearCurrent() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.current == nil {
		return nil
	}
	err := os.RemoveAll(s.current.Dir)
	s.current = nil
	return err
}
