package store
import("testing"; "apigw/internal/model")
func TestCredentialListDoesNotLeakState(t *testing.T){ s:=NewMemoryStore(); c:=&model.Credential{ID:"c1",Name:"one",APIKey:"key",Status:model.CredentialActive}; _=s.CreateCredential(c); rows:=s.ListCredentials(); rows[0].Name="evil"; got,_:=s.GetCredential("c1"); if got.Name!="one"{t.Fatalf("credential mutated: %s",got.Name)} }
