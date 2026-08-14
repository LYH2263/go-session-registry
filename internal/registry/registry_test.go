package registry_test

import (
	"testing"

	"github.com/LYH2263/go-session-registry/internal/registry"
)

func TestRegisterOnce(t *testing.T) {
	r := registry.New()
	r.Register()
	if r.Len() != 1 {
		t.Fatal(r.Len())
	}
}
