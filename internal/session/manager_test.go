package session_test

import (
	"sync"
	"testing"

	"github.com/LYH2263/go-session-registry/internal/session"
)

func TestConcurrentLogin(t *testing.T) {
	m := session.NewManager()
	var wg sync.WaitGroup
	const N = 200
	for i := 0; i < N; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = m.Login("u")
		}()
	}
	wg.Wait()
	if m.Online() != N {
		t.Fatalf("online=%d want %d", m.Online(), N)
	}
}
