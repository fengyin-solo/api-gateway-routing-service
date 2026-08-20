package store
import("testing"; "apigw/internal/model")
func TestCircuitBreakerListDoesNotLeakState(t *testing.T){ s:=NewMemoryStore(); c:=&model.CircuitBreaker{ID:"c1",Name:"one",UpstreamID:"u1",FailureThreshold:2,SuccessThreshold:1,OpenTimeoutMs:10,State:model.CircuitClosed}; _=s.CreateCircuitBreaker(c); rows:=s.ListCircuitBreakers(); rows[0].FailureThreshold=99; got,_:=s.GetCircuitBreaker("c1"); if got.FailureThreshold!=2{t.Fatalf("circuit breaker mutated: %d",got.FailureThreshold)} }
