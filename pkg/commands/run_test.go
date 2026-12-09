package commands

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/golangci/golangci-lint/v2/pkg/config"
	"github.com/golangci/golangci-lint/v2/pkg/logutils"
)

func Test_runCommand_fileLock(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("TMPDIR", tmpDir)
	t.Setenv("TMP", tmpDir)
	t.Setenv("TEMP", tmpDir)

	newCommand := func() *runCommand {
		return &runCommand{
			cfg:    config.NewDefault(),
			debugf: logutils.Debug(logutils.DebugKeyExec),
		}
	}

	first := newCommand()
	require.True(t, first.acquireFileLock())

	first.releaseFileLock()

	assert.FileExists(t, filepath.Join(tmpDir, "golangci-lint.lock"))

	second := newCommand()
	require.True(t, second.acquireFileLock())

	second.releaseFileLock()
}
