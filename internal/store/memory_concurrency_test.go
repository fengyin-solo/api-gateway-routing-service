package store

import (
	"sync"
	"testing"
	"time"

	"apigw/internal/model"
)

func TestMemoryStoreConcurrentAccess(t *testing.T) {
	s := NewMemoryStore()
	var wg sync.WaitGroup

	// 并发创建路由
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			now := time.Now()
			r := &model.Route{
				ID: string(rune('a' + n)), Path: "/api/" + string(rune('a'+n)),
				Method: model.MethodGet, UpstreamID: "u1", Enabled: true,
				CreatedAt: now, UpdatedAt: now,
			}
			_ = s.CreateRoute(r)
		}(i)
	}
	wg.Wait()
	if len(s.ListRoutes()) != 100 {
		t.Fatalf("并发创建后应有 100 条路由, got %d", len(s.ListRoutes()))
	}
}

func TestMemoryStoreConcurrentReadWrite(t *testing.T) {
	s := NewMemoryStore()
	_ = s.CreateUpstream(newTestUpstream("u1", "svc-a"))

	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			_, _ = s.GetUpstream("u1")
		}()
		go func(n int) {
			defer wg.Done()
			now := time.Now()
			_ = s.CreateCredential(&model.Credential{
				ID: string(rune('0' + n)), Name: "c", APIKey: "key" + string(rune('0'+n)),
				Status: model.CredentialActive, CreatedAt: now, UpdatedAt: now,
			})
		}(i)
	}
	wg.Wait()
	if len(s.ListCredentials()) != 50 {
		t.Fatalf("应有 50 条凭证, got %d", len(s.ListCredentials()))
	}
}
