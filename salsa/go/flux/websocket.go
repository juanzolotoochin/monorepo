package flux

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"golang.org/x/net/websocket"
)

// ConfigSession sends and receives profile/context changes over Polymath's
// authenticated WebSocket endpoint. Close it when finished.
type ConfigSession struct {
	conn *websocket.Conn
}

func (c *Client) DialConfigChanges(ctx context.Context) (*ConfigSession, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if c.apiKey == "" {
		return nil, errors.New("Flux API key is required")
	}
	wsURL := strings.Replace(c.baseURL, "https://", "wss://", 1) + "/configChange"
	u, err := url.Parse(c.baseURL)
	if err != nil {
		return nil, err
	}
	config, err := websocket.NewConfig(wsURL, "https://"+u.Host)
	if err != nil {
		return nil, err
	}
	config.Header = http.Header{
		"Authorization": []string{"Bearer " + c.apiKey},
		"User-Agent":    []string{"monorepo-flux-go/1"},
	}
	config.TlsConfig = c.tls
	config.Dialer = &net.Dialer{Timeout: 10 * time.Second}
	if deadline, ok := ctx.Deadline(); ok {
		config.Dialer.Deadline = deadline
	}
	conn, err := websocket.DialConfig(config)
	if err != nil {
		return nil, err
	}
	return &ConfigSession{conn: conn}, nil
}

func (s *ConfigSession) Close() error { return s.conn.Close() }

func (s *ConfigSession) Send(ctx context.Context, message ConfigChangeMessage) error {
	if message.Route == "" {
		return errors.New("config change route is required")
	}
	if deadline, ok := ctx.Deadline(); ok {
		_ = s.conn.SetWriteDeadline(deadline)
		defer s.conn.SetWriteDeadline(time.Time{})
	}
	stop := context.AfterFunc(ctx, func() { _ = s.conn.SetWriteDeadline(time.Now()) })
	defer stop()
	return websocket.JSON.Send(s.conn, message)
}

func (s *ConfigSession) Receive(ctx context.Context) (ConfigChangeMessage, error) {
	if deadline, ok := ctx.Deadline(); ok {
		_ = s.conn.SetReadDeadline(deadline)
		defer s.conn.SetReadDeadline(time.Time{})
	}
	stop := context.AfterFunc(ctx, func() { _ = s.conn.SetReadDeadline(time.Now()) })
	defer stop()
	var message ConfigChangeMessage
	err := websocket.JSON.Receive(s.conn, &message)
	return message, err
}

func (s *ConfigSession) ChangeProfile(ctx context.Context, name string) error {
	return s.Send(ctx, ConfigChangeMessage{Route: "changeProfile", Message: name})
}

func (s *ConfigSession) CurrentProfile(ctx context.Context) error {
	return s.Send(ctx, ConfigChangeMessage{Route: "currentProfile"})
}

func (s *ConfigSession) ChangeContext(ctx context.Context, name string) error {
	return s.Send(ctx, ConfigChangeMessage{Route: "changeContext", Message: name})
}

func (s *ConfigSession) CurrentContext(ctx context.Context) error {
	return s.Send(ctx, ConfigChangeMessage{Route: "currentContext"})
}
