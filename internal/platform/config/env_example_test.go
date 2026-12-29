package config

import (
	"bufio"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEnvironmentExampleMatchesContract(t *testing.T) {
	expected := mingzhangEnvironmentKeys
	_, current, _, ok := runtime.Caller(0)
	require.True(t, ok)
	file, err := os.Open(filepath.Join(filepath.Dir(current), "../../../.env.example"))
	require.NoError(t, err)
	defer file.Close()
	actual := make([]string, 0, len(expected))
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, _, found := strings.Cut(line, "=")
		require.True(t, found)
		actual = append(actual, key)
	}
	require.NoError(t, scanner.Err())
	require.ElementsMatch(t, expected, actual)
	require.Len(t, actual, len(expected))
}
