package cache

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"strings"
	"testing"
	"time"
)

func TestRedisReadsBulkStringValue(t *testing.T) {
	client, server := net.Pipe()
	defer client.Close()
	defer server.Close()
	go func() {
		r := bufio.NewReader(server)
		line, _ := r.ReadString('\n')
		if !strings.Contains(line, "*2") {
			return
		}
		_, _ = r.ReadString('\n')
		_, _ = r.ReadString('\n')
		fmt.Fprint(server, "$5\r\nvalue\r\n")
	}()
	redis := &Redis{ttl: time.Hour, retries: 1, dial: func(context.Context) (net.Conn, error) { return client, nil }}
	got, ok, err := redis.Get(context.Background(), "key")
	if err != nil || !ok || got != "value" {
		t.Fatalf("redis.Get() = %q,%v,%v", got, ok, err)
	}
}
