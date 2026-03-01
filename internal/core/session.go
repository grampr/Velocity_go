package core

import "sync"

// PlayerSession represents one logical player session at the proxy layer.
// This is the foundation for future features like /server switching.
type PlayerSession struct {
	ID             string
	RemoteAddr     string
	Username       string
	ServerAddress  string
	CurrentBackend string
}

type SessionManager struct {
	mu       sync.RWMutex
	byID     map[string]PlayerSession
	byUser   map[string]string
	byRemote map[string]string
}

func NewSessionManager() *SessionManager {
	return &SessionManager{
		byID:     make(map[string]PlayerSession),
		byUser:   make(map[string]string),
		byRemote: make(map[string]string),
	}
}

func (m *SessionManager) Upsert(s PlayerSession) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.byID[s.ID] = s
	if s.Username != "" {
		m.byUser[s.Username] = s.ID
	}
	if s.RemoteAddr != "" {
		m.byRemote[s.RemoteAddr] = s.ID
	}
}

func (m *SessionManager) Remove(id string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	existing, ok := m.byID[id]
	if !ok {
		return
	}
	delete(m.byID, id)
	if existing.Username != "" {
		delete(m.byUser, existing.Username)
	}
	if existing.RemoteAddr != "" {
		delete(m.byRemote, existing.RemoteAddr)
	}
}

func (m *SessionManager) Snapshot() []PlayerSession {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]PlayerSession, 0, len(m.byID))
	for _, s := range m.byID {
		out = append(out, s)
	}
	return out
}
