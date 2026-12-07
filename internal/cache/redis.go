package cache

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Redis is a small RESP client for GET/SETEX, avoiding a runtime dependency.
type Redis struct {
	address string
	db      string
	ttl     time.Duration
	retries int
	dial    func(context.Context) (net.Conn, error)
}

func NewRedis(raw string, ttl time.Duration) (*Redis, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return nil, fmt.Errorf("invalid redis URL")
	}
	return &Redis{address: u.Host, db: strings.TrimPrefix(u.Path, "/"), ttl: ttl, retries: 3, dial: func(ctx context.Context) (net.Conn, error) {
		return (&net.Dialer{Timeout: time.Second}).DialContext(ctx, "tcp", u.Host)
	}}, nil
}
func (r *Redis) command(ctx context.Context, args ...string) (string, error) {
	var last error
	for i := 0; i < r.retries; i++ {
		d, err := r.dial(ctx)
		if err != nil {
			last = err
			continue
		}
		_ = d.SetDeadline(time.Now().Add(time.Second))
		var b strings.Builder
		b.WriteString("*" + strconv.Itoa(len(args)) + "\r\n")
		for _, a := range args {
			b.WriteString("$" + strconv.Itoa(len(a)) + "\r\n" + a + "\r\n")
		}
		if _, err = d.Write([]byte(b.String())); err == nil {
			reader := bufio.NewReader(d)
			line, readErr := reader.ReadString('\n')
			if readErr == nil {
				if strings.HasPrefix(line, "$") {
					n, parseErr := strconv.Atoi(strings.TrimSpace(line[1:]))
					if parseErr != nil || n < 0 {
						return "", fmt.Errorf("invalid redis bulk length")
					}
					value := make([]byte, n+2)
					if _, readErr = io.ReadFull(reader, value); readErr != nil {
						last = readErr
					} else {
						return string(value[:n]), nil
					}
				}
				if strings.HasPrefix(line, "+") {
					return strings.TrimSpace(line[1:]), nil
				}
				last = fmt.Errorf("redis response %s", strings.TrimSpace(line))
			}
		} else {
			last = err
		}
		d.Close()
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(time.Duration(i+1) * 100 * time.Millisecond):
		}
	}
	return "", last
}
func (r *Redis) Get(ctx context.Context, key string) (string, bool, error) {
	v, err := r.command(ctx, "GET", key)
	if err != nil {
		return "", false, err
	}
	if v == "-1" || v == "nil" {
		return "", false, nil
	}
	return v, true, nil
}
func (r *Redis) Set(ctx context.Context, key, value string) error {
	_, err := r.command(ctx, "SETEX", key, strconv.Itoa(int(r.ttl.Seconds())), value)
	return err
}
func (r *Redis) Close(context.Context) error { return nil }
