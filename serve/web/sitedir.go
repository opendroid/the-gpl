package web

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// GPLPathEnv names the environment variable that tells the server where the
// site's files are: the root of a clone of the repo, the directory that holds
// public/. When it is unset the server uses the directory it was started in,
// which is how Cloud Run runs it.
const GPLPathEnv = "GPL_PATH"

// errNoSiteFiles reports that the server found no page templates where it
// looked. cli.go answers it with help on where to run the server.
var errNoSiteFiles = errors.New("no site files")

// enterSiteDir makes the site's directory the working directory, so every
// relative path the server reads (templates, CSS, images, robots.txt and the
// rest) resolves inside it, and then loads the templates. The site's directory
// is $GPL_PATH when set, otherwise the working directory. An error that wraps
// errNoSiteFiles means the directory holds no public/templates.
func enterSiteDir() error {
	if dir := os.Getenv(GPLPathEnv); dir != "" {
		if err := os.Chdir(dir); err != nil {
			return fmt.Errorf("%w: %s=%s: %w", errNoSiteFiles, GPLPathEnv, dir, err)
		}
	}
	if files, _ := filepath.Glob(templatesGlob); len(files) == 0 {
		wd, err := os.Getwd()
		if err != nil {
			wd = "the working directory"
		}
		return fmt.Errorf("%w: %s matches no files in %s", errNoSiteFiles, templatesGlob, wd)
	}
	return loadTemplates(templatesGlob)
}

// IsNoSiteFiles reports whether err means the server could not find the
// site's files, so the caller can explain where to run it.
func IsNoSiteFiles(err error) bool { return errors.Is(err, errNoSiteFiles) }
