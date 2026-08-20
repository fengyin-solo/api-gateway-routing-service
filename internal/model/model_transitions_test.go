package model

import (
	"testing"
	"time"
)

func TestAllStateMachineTransitions(t *testing.T) {
	t.Run("upstream", func(t *testing.T) {
		valid := [][2]string{
			{UpstreamHealthy, UpstreamUnhealthy},
			{UpstreamHealthy, UpstreamDisabled},
			{UpstreamUnhealthy, UpstreamHealthy},
			{UpstreamUnhealthy, UpstreamDisabled},
			{UpstreamDisabled, UpstreamHealthy},
		}
		for _, c := range valid {
			if !CanTransitionUpstream(c[0], c[1]) {
				t.Fatalf("上游应允许 %s -> %s", c[0], c[1])
			}
		}
		if CanTransitionUpstream(UpstreamDisabled, UpstreamDisabled) {
			t.Fatalf("上游不应允许 disabled -> disabled")
		}
	})

	t.Run("credential", func(t *testing.T) {
		if !CanTransitionCredential(CredentialActive, CredentialRevoked) {
			t.Fatalf("凭证应允许 active -> revoked")
		}
		if !CanTransitionCredential(CredentialRevoked, CredentialActive) {
			t.Fatalf("凭证应允许 revoked -> active")
		}
		if CanTransitionCredential(CredentialActive, CredentialActive) {
			t.Fatalf("凭证不应允许 active -> active")
		}
	})
}

func TestCircuitBreakerHalfOpenFlow(t *testing.T) {
	cb := &CircuitBreaker{State: CircuitOpen, LastStateChange: mustTime(t, "2026-01-01T00:00:00Z"), OpenTimeoutMs: 100}
	// 未到冷却时间
	if cb.TryHalfOpen(mustTime(t, "2026-01-01T00:00:00Z").Add(50_000_000)) {
		t.Fatalf("未到冷却不应半开")
	}
	// 到冷却时间
	if !cb.TryHalfOpen(mustTime(t, "2026-01-01T00:00:00Z").Add(200_000_000)) {
		t.Fatalf("到冷却应半开")
	}
	if cb.State != CircuitHalfOpen {
		t.Fatalf("应为半开, got %s", cb.State)
	}
}

func mustTime(t *testing.T, s string) time.Time {
	t.Helper()
	tt, err := time.Parse(time.RFC3339, s)
	if err != nil {
		t.Fatalf("解析时间失败: %v", err)
	}
	return tt
}
