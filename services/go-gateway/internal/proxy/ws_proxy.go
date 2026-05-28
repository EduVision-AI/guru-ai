package proxy

import (
	"context"
	"net/http"
	"net/url"
	"time"

	gws "github.com/gorilla/websocket"
	"go.uber.org/zap"
)

type WSProxy struct {
	log    *zap.Logger
	dialer *gws.Dialer
}

func NewWSProxy(log *zap.Logger) *WSProxy {
	return &WSProxy{log: log, dialer: &gws.Dialer{HandshakeTimeout: 10 * time.Second}}
}

func (p *WSProxy) Proxy(ctx context.Context, clientConn *gws.Conn, target *url.URL, header http.Header) error {
	backendConn, resp, err := p.dialer.DialContext(ctx, target.String(), header)
	if err != nil {
		if resp != nil {
			p.log.Warn("ws proxy handshake failed", zap.Int("status", resp.StatusCode))
		}
		return err
	}
	defer backendConn.Close()
	defer clientConn.Close()

	errorsCh := make(chan error, 2)
	go func() {
		for {
			messageType, payload, err := clientConn.ReadMessage()
			if err != nil {
				errorsCh <- err
				return
			}
			if err := backendConn.WriteMessage(messageType, payload); err != nil {
				errorsCh <- err
				return
			}
		}
	}()
	go func() {
		for {
			messageType, payload, err := backendConn.ReadMessage()
			if err != nil {
				errorsCh <- err
				return
			}
			if err := clientConn.WriteMessage(messageType, payload); err != nil {
				errorsCh <- err
				return
			}
		}
	}()
	return <-errorsCh
}
