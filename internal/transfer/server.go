package transfer

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"sync"
)

type Server struct {
	secret  string
	staging *Staging
	listener net.Listener
	mu       sync.Mutex
	onRecv   func(*StagingTransfer)
}

func NewServer(secret string, staging *Staging) *Server {
	return &Server{
		secret:  secret,
		staging: staging,
	}
}

func (s *Server) OnReceived(fn func(*StagingTransfer)) {
	s.onRecv = fn
}

func (s *Server) Listen(addr string) error {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	s.listener = ln
	go s.acceptLoop()
	return nil
}

func (s *Server) Close() error {
	if s.listener != nil {
		return s.listener.Close()
	}
	return nil
}

func (s *Server) acceptLoop() {
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			return
		}
		go s.handleConn(conn)
	}
}

func (s *Server) handleConn(conn net.Conn) {
	defer conn.Close()

	if err := Authenticate(conn, s.secret, true); err != nil {
		log.Printf("auth failed: %v", err)
		return
	}

	reader := bufio.NewReader(conn)
	manifest, err := ReadManifest(reader)
	if err != nil {
		log.Printf("read manifest: %v", err)
		return
	}

	transfer, err := s.staging.CreateTransfer(manifest)
	if err != nil {
		log.Printf("create staging: %v", err)
		return
	}

	for _, entry := range manifest.Files {
		if _, err := transfer.ReceiveFile(entry, reader); err != nil {
			log.Printf("receive file %s: %v", entry.Name, err)
			_ = s.staging.ClearCurrent()
			return
		}
	}

	if err := WriteDone(conn, transfer.ID); err != nil {
		log.Printf("write done: %v", err)
		return
	}

	s.staging.SetCurrent(transfer)
	if s.onRecv != nil {
		s.onRecv(transfer)
	}
	log.Printf("received transfer %s (%d files)", transfer.ID, len(transfer.Files))
}

func (s *Server) Address() string {
	if s.listener == nil {
		return ""
	}
	return s.listener.Addr().String()
}

func ListenAddress(port int) string {
	return fmt.Sprintf(":%d", port)
}
