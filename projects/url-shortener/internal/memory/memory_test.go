package memory

import (
	"testing"

	"example.com/url-shortener/internal/storetest"
)

func TestStore(t *testing.T) {
	storetest.Run(t, New())
}
