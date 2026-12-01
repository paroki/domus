package service

import (
	"crypto/rand"
	"encoding/base64"
	"strings"
	"sync"
	"time"

	"github.com/paroki/domus/internal/user/domain"
)

const exchangeCodeTTL = 60 * time.Second

type exchangeEntry struct {
	rawToken  string
	session   domain.AuthSessionResponse
	expiresAt time.Time
}

// ponytail: in-memory mutex-guarded map for 60s single-use OAuth codes; move to Redis if horizontally scaled.
type exchangeStore struct {
	mu      sync.Mutex
	entries map[string]exchangeEntry
	ttl     time.Duration
	now     func() time.Time
}

func newExchangeStore() exchangeStore {
	return exchangeStore{
		entries: make(map[string]exchangeEntry),
		ttl:     exchangeCodeTTL,
		now:     time.Now,
	}
}

func (s *exchangeStore) create(rawToken string, session *domain.AuthSessionResponse) (string, error) {
	if rawToken == "" || session == nil {
		return "", domain.ErrOAuthExchangeInvalid
	}
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	code := base64.RawURLEncoding.EncodeToString(buf)

	now := s.now()
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.entries == nil {
		s.entries = make(map[string]exchangeEntry)
	}
	s.pruneLocked(now)
	s.entries[code] = exchangeEntry{
		rawToken:  rawToken,
		session:   *session,
		expiresAt: now.Add(s.ttl),
	}
	return code, nil
}

func (s *exchangeStore) redeem(code string) (*domain.AuthSessionResponse, error) {
	code = strings.TrimSpace(code)
	if code == "" {
		return nil, domain.ErrOAuthExchangeInvalid
	}

	now := s.now()
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.entries == nil {
		return nil, domain.ErrOAuthExchangeInvalid
	}
	entry, ok := s.entries[code]
	delete(s.entries, code)
	s.pruneLocked(now)
	if !ok || now.After(entry.expiresAt) {
		return nil, domain.ErrOAuthExchangeInvalid
	}
	res := entry.session
	res.Token = entry.rawToken
	return &res, nil
}

func (s *exchangeStore) pruneLocked(now time.Time) {
	for k, v := range s.entries {
		if now.After(v.expiresAt) {
			delete(s.entries, k)
		}
	}
}

// CreateExchangeCode mints a single-use 60s code mapped to rawToken and session for native OAuth callbacks.
func (s *Service) CreateExchangeCode(rawToken string, session *domain.AuthSessionResponse) (string, error) {
	return s.exchangeStore.create(rawToken, session)
}

// RedeemExchangeCode atomically consumes a one-time OAuth exchange code and returns the session with Token populated.
func (s *Service) RedeemExchangeCode(code string) (*domain.AuthSessionResponse, error) {
	return s.exchangeStore.redeem(code)
}
