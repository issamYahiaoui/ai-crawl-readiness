package chrome

import (
	"errors"
	"os"
	"os/exec"
)

// ErrNotFound is returned when no Chrome or Chromium executable can be found.
var ErrNotFound = errors.New("no Chrome or Chromium found: install one, or pass --chrome or set CHROME_PATH")

var executableNames = []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser", "chrome"}

var wellKnownPaths = []string{
	"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
	"/Applications/Chromium.app/Contents/MacOS/Chromium",
	`C:\Program Files\Google\Chrome\Application\chrome.exe`,
	`C:\Program Files (x86)\Google\Chrome\Application\chrome.exe`,
}

// Find returns the browser to use: explicit if set, else $CHROME_PATH, else the
// first known executable on PATH or in its usual install location.
func Find(explicit string) (string, error) {
	if explicit == "" {
		explicit = os.Getenv("CHROME_PATH")
	}
	if explicit != "" {
		p, err := exec.LookPath(explicit)
		if err != nil {
			return "", errors.Join(ErrNotFound, err)
		}
		return p, nil
	}
	for _, name := range executableNames {
		if p, err := exec.LookPath(name); err == nil {
			return p, nil
		}
	}
	for _, p := range wellKnownPaths {
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			return p, nil
		}
	}
	return "", ErrNotFound
}
