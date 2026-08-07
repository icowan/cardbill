package observability

import (
	"context"
	"testing"

	"github.com/icowan/cardbill/internal/platform/config"
	"github.com/stretchr/testify/require"
)

func TestOTLPTracingConfiguration(t *testing.T) {
	shutdown, err := SetupTracing(context.Background(), config.Tracing{Enabled: true, OTLPEndpoint: "http://127.0.0.1:4318", SampleRatio: 0})
	require.NoError(t, err)
	require.NoError(t, shutdown(context.Background()))
}
