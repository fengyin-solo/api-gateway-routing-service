package store

import (
  "testing"
  "apigw/internal/model"
)

func TestRouteSnapshotIsolationAfterList(t *testing.T) {
  s := NewMemoryStore()
  r := &model.Route{ID:"r1", Path:"/a", Method:model.MethodGet, UpstreamID:"u", Enabled:true, Priority:1}
  if err := s.CreateRoute(r); err != nil { t.Fatal(err) }
  rows := s.ListRoutes()
  rows[0].Path = "/changed"
  got, err := s.GetRoute("r1")
  if err != nil { t.Fatal(err) }
  if got.Path != "/a" { t.Fatalf("stored route was mutated through list result: %q", got.Path) }
}
