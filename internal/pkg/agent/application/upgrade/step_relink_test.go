// Copyright Elasticsearch B.V. and/or licensed to Elasticsearch B.V. under one
// or more contributor license agreements. Licensed under the Elastic License 2.0;
// you may not use this file except in compliance with the Elastic License 2.0.

package upgrade

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/elastic/elastic-agent/internal/pkg/agent/application/paths"
	"github.com/elastic/elastic-agent/pkg/core/logger/loggertest"
)

// TestChangeSymlink_RotatesOverStalePrev is a regression test for the
// !os.IsNotExist(err) antipattern in changeSymlink. Before the fix, when the
// staging symlink left over from a prior interrupted rotation existed, the
// successful os.Remove call returned nil, but os.IsNotExist(nil) returns
// false, so the function returned nil without performing the symlink
// rotation. The live symlink would then not point at the new target.
func TestChangeSymlink_RotatesOverStalePrev(t *testing.T) {
	topDir := t.TempDir()

	symlinkPath := filepath.Join(topDir, AgentName)
	newTargetDir := filepath.Join(topDir, "data", "elastic-agent-newhash")
	require.NoError(t, os.MkdirAll(paths.BinaryPath(newTargetDir, ""), 0o755))
	newTarget := paths.BinaryPath(newTargetDir, AgentName)
	require.NoError(t, os.WriteFile(newTarget, []byte("new-agent-binary"), 0o755))

	// Pre-create the stale staging symlink — the artifact a prior crashed
	// changeSymlink call would have left behind.
	prevPath := prevSymlinkPath(topDir)
	require.NoError(t, os.Symlink("does-not-matter-target", prevPath))

	log, _ := loggertest.New(t.Name())
	require.NoError(t, changeSymlink(log, topDir, symlinkPath, newTarget))

	livePath := symlinkPath
	if runtime.GOOS == windowsOSName {
		livePath += exe
	}

	// The live symlink must exist and resolve to the new target.
	resolved, err := os.Readlink(livePath)
	require.NoError(t, err, "live symlink must exist after changeSymlink")

	expectedTarget := newTarget
	if runtime.GOOS == windowsOSName {
		expectedTarget += exe
	}
	require.Equal(t, expectedTarget, resolved, "live symlink must point to new target")

	// The staging symlink must have been rotated away.
	_, err = os.Lstat(prevPath)
	require.True(t, errors.Is(err, fs.ErrNotExist), "stale staging symlink must be gone after rotation, got err=%v", err)
}
