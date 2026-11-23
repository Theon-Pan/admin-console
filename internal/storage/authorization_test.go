package storage

import (
	"fmt"
	"slices"
	"sync"
	"testing"

	"github.com/casbin/casbin/v3"
	"github.com/casbin/casbin/v3/model"
)

func newTestAuthorizationEnforcer(t *testing.T) *casbin.SyncedEnforcer {
	t.Helper()
	m, err := model.NewModelFromString(`
[request_definition]
r = sub, dom, obj, act
[policy_definition]
p = sub, dom, obj, act
[role_definition]
g = _, _, _
[policy_effect]
e = some(where (p.eft == allow))
[matchers]
m = g(r.sub, p.sub, r.dom) && r.dom == p.dom && r.obj == p.obj && r.act == p.act
`)
	if err != nil {
		t.Fatal(err)
	}
	e, err := casbin.NewSyncedEnforcer(m)
	if err != nil {
		t.Fatal(err)
	}
	for _, rule := range [][]string{
		{"alice", "tenant1", "data1", "read"},
		{"admin", "tenant1", "data2", "read"},
		{"alice", "tenant2", "data3", "read"},
	} {
		if _, err := e.AddPolicy(rule); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := e.AddGroupingPolicy("alice", "admin", "tenant1"); err != nil {
		t.Fatal(err)
	}
	return e
}

func TestAuthorizationDomainWrappers(t *testing.T) {
	e := newTestAuthorizationEnforcer(t)
	store := &Storage{syncedCasbinEnforcer: e}
	resources, err := store.getImplicitResourcesForUserSyncedly("alice", "tenant1")
	if err != nil {
		t.Fatal(err)
	}
	var objects []string
	for _, rule := range resources {
		objects = append(objects, rule[2])
	}
	if !slices.Contains(objects, "data1") || !slices.Contains(objects, "data2") || slices.Contains(objects, "data3") {
		t.Fatalf("unexpected tenant1 objects: %v", objects)
	}

	if _, err := store.deleteAllUsersByDomainSyncedly("tenant1"); err != nil {
		t.Fatal(err)
	}
	if exists, err := e.HasPolicy("alice", "tenant1", "data1", "read"); err != nil || exists {
		t.Fatalf("tenant1 policy remains: exists=%t, err=%v", exists, err)
	}
	if exists, err := e.HasPolicy("alice", "tenant2", "data3", "read"); err != nil || !exists {
		t.Fatalf("tenant2 policy lost: exists=%t, err=%v", exists, err)
	}
}

func TestAuthorizationQueryResultsAreDetached(t *testing.T) {
	e := newTestAuthorizationEnforcer(t)
	store := &Storage{syncedCasbinEnforcer: e}
	queries := map[string]func() ([][]string, error){
		"resource": func() ([][]string, error) {
			return store.getImplicitUsersForResourceSyncedly("data1")
		},
		"named resource": func() ([][]string, error) {
			return store.getNamedImplicitUsersForResourceSyncedly("g", "data1")
		},
		"domain resource": func() ([][]string, error) {
			return store.getImplicitUsersForResourceByDomainSyncedly("data1", "tenant1")
		},
		"matcher": func() ([][]string, error) {
			return store.getFilteredNamedPolicyWithMatcherSyncedly("p", `p.obj == "data1"`)
		},
	}
	for name, query := range queries {
		t.Run(name, func(t *testing.T) {
			rules, err := query()
			if err != nil || len(rules) != 1 {
				t.Fatalf("query returned %v, %v", rules, err)
			}
			rules[0][0] = "changed"
			exists, err := e.HasPolicy("alice", "tenant1", "data1", "read")
			if err != nil || !exists {
				t.Fatalf("query result changed stored policy: exists=%t, err=%v", exists, err)
			}
		})
	}
}

func TestAuthorizationConcurrentQueriesAndWrites(t *testing.T) {
	e := newTestAuthorizationEnforcer(t)
	store := &Storage{syncedCasbinEnforcer: e}
	var wg sync.WaitGroup
	errs := make(chan error, 4)
	for worker := 0; worker < 4; worker++ {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()
			for i := 0; i < 50; i++ {
				if worker == 0 {
					if _, err := e.AddPolicy("bob", "tenant1", "data4", "read"); err != nil {
						errs <- err
						return
					}
					if _, err := e.RemovePolicy("bob", "tenant1", "data4", "read"); err != nil {
						errs <- err
						return
					}
				} else {
					if _, err := store.getImplicitResourcesForUserSyncedly("alice", "tenant1"); err != nil {
						errs <- err
						return
					}
					if _, err := store.getFilteredNamedPolicyWithMatcherSyncedly("p", `p.obj == "data1"`); err != nil {
						errs <- err
						return
					}

				}
			}
		}(worker)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(fmt.Errorf("concurrent operation: %w", err))
	}
}

func TestAuthorizationUninitializedEnforcer(t *testing.T) {
	store := &Storage{}
	if _, err := store.getImplicitResourcesForUserSyncedly("alice"); err == nil {
		t.Fatal("expected an error from a read on an uninitialized enforcer")
	}
	if _, err := store.deleteAllUsersByDomainSyncedly("tenant1"); err == nil {
		t.Fatal("expected an error from a write on an uninitialized enforcer")
	}
}
