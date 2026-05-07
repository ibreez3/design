package sms

import (
	"log"
	"sync"
)

const mockCode = "123456"

type Provider struct {
	mu    sync.RWMutex
	codes map[string]string
}

func New() *Provider {
	return &Provider{codes: make(map[string]string)}
}

func (p *Provider) SendCode(phone string) error {
	p.mu.Lock()
	p.codes[phone] = mockCode
	p.mu.Unlock()
	log.Printf("[SMS] phone=%s code=%s", phone, mockCode)
	return nil
}

func (p *Provider) VerifyCode(phone, code string) bool {
	p.mu.RLock()
	stored, ok := p.codes[phone]
	p.mu.RUnlock()
	if !ok || stored != code {
		return false
	}
	p.mu.Lock()
	delete(p.codes, phone)
	p.mu.Unlock()
	return true
}
