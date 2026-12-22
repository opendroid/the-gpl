package web

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// repoRoot returns the root of the repo, resolved through symlinks so that it
// compares equal to what os.Getwd reports after a Chdir.
func repoRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs("../..")
	require.NoError(t, err)
	root, err = filepath.EvalSymlinks(root)
	require.NoError(t, err)
	return root
}

// keepTemplates restores the package's templates after a test loads others.
func keepTemplates(t *testing.T) {
	orig := templates
	t.Cleanup(func() { templates = orig })
}

func wd(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	require.NoError(t, err)
	dir, err = filepath.EvalSymlinks(dir)
	require.NoError(t, err)
	return dir
}

// Test_enterSiteDir_gplPath checks that GPL_PATH lets the server start from any
// directory: it moves into the clone and loads the templates from there.
func Test_enterSiteDir_gplPath(t *testing.T) {
	keepTemplates(t)
	root := repoRoot(t)
	t.Chdir(t.TempDir())
	t.Setenv(GPLPathEnv, root)

	require.NoError(t, enterSiteDir())
	assert.Equal(t, root, wd(t), "the server runs in GPL_PATH")
	assert.NotNil(t, templates.Lookup(AboutPage), "templates loaded")
}

// Test_enterSiteDir_workingDir checks that without GPL_PATH the server uses the
// directory it starts in, as on Cloud Run.
func Test_enterSiteDir_workingDir(t *testing.T) {
	keepTemplates(t)
	root := repoRoot(t)
	t.Chdir(root)
	t.Setenv(GPLPathEnv, "")

	require.NoError(t, enterSiteDir())
	assert.Equal(t, root, wd(t))
	assert.NotNil(t, templates.Lookup(AboutPage))
}

// Test_enterSiteDir_notFound checks that each way of starting in the wrong
// place is an error that IsNoSiteFiles recognises, naming where it looked.
func Test_enterSiteDir_notFound(t *testing.T) {
	empty := t.TempDir()
	missing := filepath.Join(empty, "no-such-dir")
	for _, tc := range []struct {
		name, chdir, gplPath, want string
	}{
		{"no GPL_PATH, outside a clone", empty, "", "matches no files in"},
		{"GPL_PATH without public/", repoRoot(t), empty, "matches no files in"},
		{"GPL_PATH that does not exist", repoRoot(t), missing, GPLPathEnv + "=" + missing},
	} {
		t.Run(tc.name, func(t *testing.T) {
			keepTemplates(t)
			t.Chdir(tc.chdir)
			t.Setenv(GPLPathEnv, tc.gplPath)
			err := enterSiteDir()
			require.Error(t, err)
			assert.True(t, IsNoSiteFiles(err), "%v", err)
			assert.Contains(t, err.Error(), tc.want)
		})
	}
}
