package httpserver_test

import (
	"context"
	"net"
	"net/http"
	"syscall"
	"testing"

	"github.com/stretchr/testify/require"

	"pracujta/internal/platform/httpserver"
)

func TestRun_ReturnsNilWhenTheContextIsCancelled(t *testing.T) {
	t.Parallel()

	// Given
	srv := httpserver.New("127.0.0.1:0", http.NotFoundHandler())
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	// When
	err := httpserver.Run(ctx, srv)

	// Then
	require.NoError(t, err)
}

func TestRun_ReturnsTheServeErrorWhenTheAddressIsTaken(t *testing.T) {
	t.Parallel()

	// Given
	taken, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = taken.Close() })
	srv := httpserver.New(taken.Addr().String(), http.NotFoundHandler())

	// When
	actual := httpserver.Run(t.Context(), srv)

	// Then
	require.ErrorIs(t, actual, syscall.EADDRINUSE)
}
