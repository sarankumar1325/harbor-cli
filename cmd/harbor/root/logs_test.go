// Copyright Project Harbor Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
package root_test

import (
	"bytes"
	"io"
	"os"
	"testing"

	"github.com/goharbor/harbor-cli/cmd/harbor/root"
	helpers "github.com/goharbor/harbor-cli/test/helper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// captureStdStreams runs fn with os.Stdout and os.Stderr redirected to pipes and
// returns what was written to each.
func captureStdStreams(t *testing.T, fn func()) (string, string) {
	t.Helper()
	origOut, origErr := os.Stdout, os.Stderr
	outR, outW, err := os.Pipe()
	require.NoError(t, err)
	errR, errW, err := os.Pipe()
	require.NoError(t, err)
	os.Stdout, os.Stderr = outW, errW
	defer func() { os.Stdout, os.Stderr = origOut, origErr }()

	fn()

	require.NoError(t, outW.Close())
	require.NoError(t, errW.Close())
	var outBuf, errBuf bytes.Buffer
	_, err = io.Copy(&outBuf, outR)
	require.NoError(t, err)
	_, err = io.Copy(&errBuf, errR)
	require.NoError(t, err)
	return outBuf.String(), errBuf.String()
}

// --refresh-interval without --follow must warn on stderr, never on stdout,
// so that machine-readable output (e.g. -o json) stays parseable.
func Test_Logs_IgnoredRefreshIntervalWarningGoesToStderr(t *testing.T) {
	tempDir := t.TempDir()
	data := helpers.Initialize(t, tempDir)
	defer helpers.ConfigCleanup(t, data)

	t.Setenv("HARBOR_CLI_CONFIG", tempDir+"/.config/config.yaml")
	t.Setenv("HARBOR_ENCRYPTION_KEY", "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=")

	login := root.LoginCommand()
	login.SetArgs([]string{unreachable, "-u", "admin", "-p", "x", "--skip-verify-client"})
	login.SetOut(io.Discard)
	login.SetErr(io.Discard)
	require.NoError(t, login.Execute())

	cmd := root.Logs()
	cmd.SetArgs([]string{"--refresh-interval", "2s"})
	cmd.SetOut(io.Discard)

	var execErr error
	stdout, stderr := captureStdStreams(t, func() {
		execErr = cmd.Execute()
	})
	// The server is unreachable, so fetching the logs fails afterwards; the
	// warning is printed before that request.
	assert.Error(t, execErr)

	const warning = "The --refresh-interval flag is only applicable when using --follow."
	assert.NotContains(t, stdout, warning, "warning must not be written to stdout")
	assert.Contains(t, stderr, warning, "warning should be written to stderr")
}
