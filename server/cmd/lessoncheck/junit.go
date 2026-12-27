package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

// The same JUnit as in deploy/runner/Dockerfile. A test compares them.
const (
	junitURL    = "https://repo1.maven.org/maven2/org/junit/platform/junit-platform-console-standalone/6.1.3/junit-platform-console-standalone-6.1.3.jar"
	junitSHA256 = "e62b96ac475dbcde8599ea905d088f65d90778f86e259b856a49fa5c4ea256ec"
)

// junit returns the path of JUnit's jar in the cache folder. It downloads the
// jar the first time.
func junit(ctx context.Context, cache string) (string, error) {
	path := filepath.Join(cache, "junit-"+junitSHA256[:12]+".jar")
	if _, err := os.Stat(path); err == nil {
		return path, nil
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, junitURL, nil)
	if err != nil {
		return "", err
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	jar, err := io.ReadAll(response.Body)
	if err != nil {
		return "", err
	}
	if sum := sha256.Sum256(jar); hex.EncodeToString(sum[:]) != junitSHA256 {
		return "", fmt.Errorf("%s answered %s with an unexpected file", junitURL, response.Status)
	}
	if err := os.MkdirAll(cache, 0o755); err != nil {
		return "", err
	}
	// Renamed at the end, so that a half-written file is never used.
	if err := os.WriteFile(path+".new", jar, 0o644); err != nil {
		return "", err
	}
	return path, os.Rename(path+".new", path)
}
