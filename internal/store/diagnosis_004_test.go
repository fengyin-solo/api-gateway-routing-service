package store
import("testing"; "apigw/internal/model")
func TestPluginListDoesNotLeakState(t *testing.T){ s:=NewMemoryStore(); p:=&model.Plugin{ID:"p1",Name:"one",Enabled:true}; _=s.CreatePlugin(p); rows:=s.ListPlugins(); rows[0].Name="evil"; got,_:=s.GetPlugin("p1"); if got.Name!="one"{t.Fatalf("plugin mutated: %s",got.Name)} }
