package api

import (
	"bufio"
	"context"
	"encoding/binary"
	"io"
	"log"
	"net/http"

	"github.com/coder/websocket"
	"github.com/go-chi/chi/v5"
)

// logsWS streams container stdout/stderr over a WebSocket. Each log line
// is sent as a separate text message so the frontend can append-by-line.
//
// Docker's stream format multiplexes stdout/stderr in 8-byte-header frames
// (stream id + 4-byte length). We demultiplex and emit clean lines.
func (s *Server) logsWS(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	cid, err := s.mgr.ContainerID(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	if cid == "" {
		http.Error(w, "instance has no container yet", http.StatusBadRequest)
		return
	}

	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		InsecureSkipVerify: true, // localhost-only tool
	})
	if err != nil {
		log.Printf("ws accept: %v", err)
		return
	}
	defer conn.Close(websocket.StatusInternalError, "internal")

	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()

	rc, err := s.docker.Logs(ctx, cid, true, "200")
	if err != nil {
		_ = conn.Write(ctx, websocket.MessageText, []byte("error: "+err.Error()))
		return
	}
	defer rc.Close()

	go func() {
		// Drain incoming so close frames are detected.
		for {
			if _, _, err := conn.Reader(ctx); err != nil {
				cancel()
				return
			}
		}
	}()

	br := bufio.NewReader(rc)
	for {
		// Docker multiplex header: [STREAM, 0, 0, 0, SIZE1, SIZE2, SIZE3, SIZE4]
		var hdr [8]byte
		if _, err := io.ReadFull(br, hdr[:]); err != nil {
			if err != io.EOF {
				log.Printf("logs read header: %v", err)
			}
			return
		}
		size := binary.BigEndian.Uint32(hdr[4:8])
		if size == 0 {
			continue
		}
		buf := make([]byte, size)
		if _, err := io.ReadFull(br, buf); err != nil {
			log.Printf("logs read frame: %v", err)
			return
		}
		if err := conn.Write(ctx, websocket.MessageText, buf); err != nil {
			return
		}
	}
}
