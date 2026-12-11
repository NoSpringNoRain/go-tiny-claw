// internal/engine/session.go
package engine

import (
	"sync"
	"time"

	"github.com/NoSpringNoRain/go-tiny-claw/internal/schema"
)

// Session is one ongoing conversation between a user and the agent. It keeps the full history.
type Session struct {
	ID        string
	WorkDir   string // the workspace directory this session is bound to
	CreatedAt time.Time
	UpdatedAt time.Time

	// All user messages, model replies and tool results in this session
	history []schema.Message
	mu      sync.RWMutex // read-write lock to prevent data races on the history
}

func NewSession(id string, workDir string) *Session {
	return &Session{
		ID:        id,
		WorkDir:   workDir,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		history:   make([]schema.Message, 0),
	}
}

// Append adds messages to the session; safe for concurrent use
func (s *Session) Append(msgs ...schema.Message) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.history = append(s.history, msgs...)
	s.UpdatedAt = time.Now()

	// [Persistence hook]: a production implementation (such as Claude Code)
	// would append s.history here as JSONL to workDir/.claw/sessions/xxx.jsonl.
	// s.SaveToDisk()
}

// GetWorkingMemory is the core of the harness.
// Instead of the full history, it returns the most recent N messages as the agent's short-term working memory.
func (s *Session) GetWorkingMemory(limit int) []schema.Message {
	s.mu.RLock()
	defer s.mu.RUnlock()

	total := len(s.history)
	if total <= limit || limit <= 0 {
		// If the history is within the limit, or there is no limit, return all of it (copied so callers can't modify it)
		res := make([]schema.Message, total)
		copy(res, s.history)
		return res
	}

	// Take the most recent limit messages
	res := make([]schema.Message, limit)
	copy(res, s.history[total-limit:])

	// [Guardrail]: LLM APIs require the message history to be consistent.
	// If the first message after truncation is a tool result (RoleUser with a ToolCallID)
	// whose tool call was cut off, the API rejects the request with 400 Bad Request.
	// So drop leading orphaned tool results until the next normal user/assistant message.
	for len(res) > 0 {
		if res[0].Role == schema.RoleUser && res[0].ToolCallID != "" {
			res = res[1:]
		} else {
			break
		}
	}

	return res
}

// ==========================================
// Global session manager: keeps users and clients isolated
// ==========================================

type SessionManager struct {
	sessions map[string]*Session
	mu       sync.RWMutex
}

var GlobalSessionMgr = &SessionManager{
	sessions: make(map[string]*Session),
}

// GetOrCreate returns the session with this id, creating it if needed
func (sm *SessionManager) GetOrCreate(id string, workDir string) *Session {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	if sess, exists := sm.sessions[id]; exists {
		return sess
	}
	sess := NewSession(id, workDir)
	sm.sessions[id] = sess
	return sess
}
