package io

import (
	"crypto/rand"
	"maps"
	"time"

	"app/source/dependencies/service"
)

const TicketLifetime = 30 * time.Second

type ticket struct {
	session service.Session
	expires time.Time
}

func (h *Hub) IssueTicket(session service.Session) string {
	h.mu.Lock()
	defer h.mu.Unlock()

	now := time.Now()
	maps.DeleteFunc(h.tickets, func(_ string, t ticket) bool { return now.After(t.expires) })

	code := rand.Text()
	h.tickets[code] = ticket{session, now.Add(TicketLifetime)}
	return code
}

func (h *Hub) RedeemTicket(code string) (session service.Session, valid bool) {
	h.mu.Lock()
	defer h.mu.Unlock()

	found, exists := h.tickets[code]
	delete(h.tickets, code)
	return found.session, exists && time.Now().Before(found.expires)
}
