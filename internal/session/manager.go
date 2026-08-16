package session

import (
	"fmt"

	"github.com/LYH2263/go-session-registry/internal/model"
	"github.com/LYH2263/go-session-registry/internal/registry"
)

type Manager struct {
	Reg *registry.Registry
}

func NewManager() *Manager {
	return &Manager{Reg: registry.New()}
}

func (m *Manager) Login(user string) model.Session {
	m.Reg.Register()
	return model.Session{ID: fmt.Sprintf("s-%d", m.Reg.Len()), UserID: user}
}

func (m *Manager) Online() int { return m.Reg.Len() }
