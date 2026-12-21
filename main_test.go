package main

import (
	"context"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func lookupFrom(env map[string]string) func(string) (string, bool) {
	return func(key string) (string, bool) {
		v, ok := env[key]
		return v, ok
	}
}

func TestLoadConfig(t *testing.T) {
	t.Parallel()
	valid := func() map[string]string {
		return map[string]string{"ENV": "production", "PORT": ":1323", "TRAQ_BOT_TOKEN": "token"}
	}

	t.Run("required variables", func(t *testing.T) {
		t.Parallel()
		for _, tc := range []struct {
			name   string
			modify func(map[string]string)
			want   string
		}{
			{"ENV missing", func(m map[string]string) { delete(m, "ENV") }, "no ENV"},
			{"PORT missing", func(m map[string]string) { delete(m, "PORT") }, "no PORT"},
			{"token missing", func(m map[string]string) { delete(m, "TRAQ_BOT_TOKEN") }, "no TRAQ_BOT_TOKEN"},
			{"token blank", func(m map[string]string) { m["TRAQ_BOT_TOKEN"] = " \t" }, "no TRAQ_BOT_TOKEN"},
		} {
			env := valid()
			tc.modify(env)
			_, err := loadConfig(lookupFrom(env))
			assert.EqualError(t, err, tc.want, tc.name)
		}
	})

	t.Run("optional ports are trimmed and default to disabled", func(t *testing.T) {
		t.Parallel()
		cfg, err := loadConfig(lookupFrom(valid()))
		require.NoError(t, err)
		assert.Equal(t, config{env: "production", port: ":1323"}, cfg)

		env := valid()
		env["METRICS_PORT"] = " :9090 "
		env["PPROF_PORT"] = "   "
		cfg, err = loadConfig(lookupFrom(env))
		require.NoError(t, err)
		assert.Equal(t, ":9090", cfg.metricsPort)
		assert.Empty(t, cfg.pprofPort)
	})
}

func freeAddr(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	addr := ln.Addr().String()
	require.NoError(t, ln.Close())
	return addr
}

func get(t *testing.T, url string, header http.Header) (int, string) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, url, nil)
	require.NoError(t, err)
	req.Header = header
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return resp.StatusCode, string(body)
}

func waitUntilServing(t *testing.T, addr string) {
	t.Helper()
	require.Eventually(t, func() bool {
		conn, err := net.Dial("tcp", addr)
		if err != nil {
			return false
		}
		_ = conn.Close()
		return true
	}, 30*time.Second, 20*time.Millisecond)
}

func requireDB(t *testing.T) {
	t.Helper()
	if strings.TrimSpace(os.Getenv("MARIADB_HOSTNAME")) == "" {
		t.Skip("MARIADB_HOSTNAME is not set")
	}
}

func TestRunServesAPIAndMetricsUntilCancelled(t *testing.T) {
	requireDB(t)
	cfg := config{env: "test", port: freeAddr(t), metricsPort: freeAddr(t), pprofPort: freeAddr(t)}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- run(ctx, cfg) }()
	defer func() {
		cancel()
		assert.NoError(t, <-done)
	}()
	waitUntilServing(t, cfg.port)
	waitUntilServing(t, cfg.metricsPort)
	waitUntilServing(t, cfg.pprofPort)

	status, _ := get(t, "http://"+cfg.port+"/api/questionnaires", http.Header{})
	assert.Equal(t, http.StatusUnauthorized, status, "requests without a forwarded identity are rejected")

	status, body := get(t, "http://"+cfg.port+"/api/questionnaires", http.Header{"X-Forwarded-User": {"alice"}})
	assert.Equal(t, http.StatusOK, status)
	assert.Contains(t, body, `"questionnaires"`)

	status, body = get(t, "http://"+cfg.metricsPort+"/metrics", http.Header{})
	assert.Equal(t, http.StatusOK, status)
	assert.Contains(t, body, `echo_requests_total{method="GET",path="/api/questionnaires",status="200"}`)

	status, _ = get(t, "http://"+cfg.pprofPort+"/debug/pprof/", http.Header{})
	assert.Equal(t, http.StatusOK, status)

	cancel()
	select {
	case err := <-done:
		require.NoError(t, err, "cancellation is a graceful shutdown, not a failure")
		done <- nil
	case <-time.After(15 * time.Second):
		t.Fatal("run did not return after cancellation")
	}
	for _, addr := range []string{cfg.port, cfg.metricsPort, cfg.pprofPort} {
		_, err := net.DialTimeout("tcp", addr, time.Second)
		assert.Error(t, err, "%s still accepts connections after shutdown", addr)
	}
}

func TestRunFailsWhenAPIPortIsTaken(t *testing.T) {
	requireDB(t)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer ln.Close()

	done := make(chan error, 1)
	go func() { done <- run(context.Background(), config{env: "test", port: ln.Addr().String()}) }()
	select {
	case err := <-done:
		assert.ErrorContains(t, err, "api server stopped")
	case <-time.After(30 * time.Second):
		t.Fatal("run kept running although the API port could not be bound")
	}
}

func TestServeHTTP(t *testing.T) {
	t.Parallel()

	t.Run("reports listen failure", func(t *testing.T) {
		t.Parallel()
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		require.NoError(t, err)
		defer ln.Close()
		err = serveHTTP(context.Background(), ln.Addr().String(), http.NotFoundHandler())
		assert.ErrorContains(t, err, "address already in use")
	})

	t.Run("waits for in-flight request on cancellation", func(t *testing.T) {
		t.Parallel()
		addr := freeAddr(t)
		entered, release := make(chan struct{}), make(chan struct{})
		handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			close(entered)
			<-release
			_, _ = w.Write([]byte("finished"))
		})
		ctx, cancel := context.WithCancel(context.Background())
		done := make(chan error, 1)
		go func() { done <- serveHTTP(ctx, addr, handler) }()
		waitUntilServing(t, addr)

		type result struct {
			status int
			body   string
		}
		resCh := make(chan result, 1)
		go func() {
			resp, err := http.Get("http://" + addr + "/")
			if !assert.NoError(t, err) {
				resCh <- result{}
				return
			}
			defer resp.Body.Close()
			b, _ := io.ReadAll(resp.Body)
			resCh <- result{resp.StatusCode, string(b)}
		}()
		<-entered
		cancel()
		select {
		case err := <-done:
			t.Fatalf("server stopped before the in-flight request finished: %v", err)
		case <-time.After(50 * time.Millisecond):
		}
		close(release)
		assert.Equal(t, result{http.StatusOK, "finished"}, <-resCh)
		assert.NoError(t, <-done)
	})
}

func TestValidationSpecIgnoresHost(t *testing.T) {
	t.Parallel()

	swagger, err := validationSpec()
	require.NoError(t, err)
	require.Len(t, swagger.Servers, 1)
	assert.Equal(t, "/api", swagger.Servers[0].URL)
}
