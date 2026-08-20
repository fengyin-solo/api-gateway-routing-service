package store
import("testing"; "apigw/internal/model")
func TestUpstreamListDoesNotLeakState(t *testing.T){ s:=NewMemoryStore(); u:=&model.Upstream{ID:"u1",Name:"one",Target:"http://one",Weight:1,TimeoutMs:1,Status:model.UpstreamHealthy}; _=s.CreateUpstream(u); rows:=s.ListUpstreams(); rows[0].Target="http://evil"; got,_:=s.GetUpstream("u1"); if got.Target!="http://one"{t.Fatalf("upstream mutated: %s",got.Target)} }
