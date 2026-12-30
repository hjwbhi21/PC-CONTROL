package main

import (
	"fmt"
	"time"
)

// All power state operations hold s.mu. The Windows command is never started
// before the application timer elapsed; cancellation does not call shutdown /a.
func (s *Server) powerStatusLocked(now time.Time) map[string]any {
	state := s.powerState
	if state == "" {
		state = "idle"
	}
	remaining := int64(0)
	if state == "pending" {
		remaining = s.powerDeadline.Sub(now).Milliseconds()
		if remaining < 0 {
			remaining = 0
		}
	}
	return map[string]any{"state": state, "kind": s.powerKind, "remainingMs": remaining}
}
func (s *Server) cancelPowerLocked() bool {
	if s.powerState != "pending" {
		return false
	}
	if s.powerTimer != nil {
		s.powerTimer.Stop()
	}
	s.powerTimer = nil
	s.powerID++
	s.powerState = "cancelled"
	s.confirm = ""
	fmt.Println("PC CONTROL: pending power action cancelled.")
	return true
}
func (s *Server) queuePowerLocked(kind string, now time.Time) {
	s.powerID++
	id := s.powerID
	session := s.session
	s.powerState = "pending"
	s.powerKind = kind
	s.powerDeadline = now.Add(s.powerDelay)
	fmt.Printf("PC CONTROL: %s in %g seconds. Cancel on phone or close this window (Ctrl+C).\n", kind, s.powerDelay.Seconds())
	s.powerTimer = time.AfterFunc(s.powerDelay, func() {
		s.mu.Lock()
		if s.powerID != id || s.powerState != "pending" || !same(s.session, session) {
			s.mu.Unlock()
			return
		}
		s.powerTimer = nil
		// Never allow a power operation to sit in an unbounded backend queue.
		if !s.op.TryLock() {
			s.powerState = "failed"
			s.mu.Unlock()
			fmt.Println("PC CONTROL: backend busy at power deadline; action not sent.")
			return
		}
		s.powerState = "executing"
		s.mu.Unlock()
		err := s.pc.Action(Action{Kind: kind})
		s.op.Unlock()
		s.mu.Lock()
		if s.powerID == id {
			if err != nil {
				s.powerState = "failed"
				fmt.Println("PC CONTROL: Windows rejected the power action.")
			} else {
				s.powerState = "sent"
				fmt.Println("PC CONTROL: normal Windows power action requested.")
			}
		}
		s.mu.Unlock()
	})
}
