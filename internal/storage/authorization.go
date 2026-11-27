package storage // import "admin-console/internal/storage"

import (
	"admin-console/internal/model"
	"admin-console/internal/utils"
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	sqladapter "github.com/Blank-Xu/sql-adapter"
	"github.com/casbin/casbin/v3"
	casbinmodel "github.com/casbin/casbin/v3/model"
)

//go:embed casbin/conf/model.conf
var casbinModelConfigFile embed.FS

func newCasbinEnforcer(db *sql.DB) (*casbin.SyncedEnforcer, error) {
	// Read model.conf
	modelConfigData, err := casbinModelConfigFile.ReadFile("casbin/conf/model.conf")
	if err != nil {
		return nil, err
	}
	m, err := casbinmodel.NewModelFromString(string(modelConfigData))
	if err != nil {
		return nil, err
	}

	// Initialize an adapter
	a, err := sqladapter.NewAdapter(db, "postgres", "sys_casbin_authz_rules")
	if err != nil {
		return nil, err
	}

	return casbin.NewSyncedEnforcer(m, a)
}

func (s *Storage) GetAllAvailableRoutersContext(ctx context.Context) (model.Routers, error) {
	menuList, err := s.GetAllAvailableMenusContext(ctx)
	if err != nil {
		return model.Routers{}, err
	}
	return utils.ConvertToRouters(menuList, 0, 0)
}

func (s *Storage) GetRouterListByUserIdContext(ctx context.Context, userID int64) (model.Routers, error) {
	menuList, err := s.GetMenuListByUserIdContext(ctx, userID)
	if err != nil {
		return model.Routers{}, err
	}

	return utils.ConvertToRouters(menuList, 0, 0)
}

func (s *Storage) GetMenuListByUserIdContext(ctx context.Context, userID int64) (model.Menus, error) {
	menuIDsString, err := s.GetAuthzObjectsByUserId(userID)
	if err != nil {
		return model.Menus{}, err
	}

	menuIDs := make([]int64, 0, len(menuIDsString))
	for i, value := range menuIDsString {
		id, err := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
		if err != nil {
			return model.Menus{}, fmt.Errorf("invalid menu_id at index %d (%q): %w", i, value, err)
		}
		menuIDs = append(menuIDs, id)
	}

	menuList, err := s.GetMenuListByMenuIDsContext(ctx, menuIDs)
	if err != nil {
		return model.Menus{}, err
	}

	return menuList, nil
}

func (s *Storage) GetPermissionsByUserIdContext(ctx context.Context, userID int64) ([]string, error) {
	var permissions = []string{}

	menuList, err := s.GetMenuListByUserIdContext(ctx, userID)
	if err != nil {
		return []string{}, nil
	}

	for _, menu := range menuList {
		if menu.Perms != nil {
			permissions = append(permissions, *menu.Perms)
		}
	}

	return permissions, nil
}

func (s *Storage) GetAuthzObjectsByUserId(userID int64) ([]string, error) {
	permissions := []string{}

	rules, err := s.getImplicitResourcesForUserSyncedly(strconv.FormatInt(userID, 10))
	if err != nil {
		return permissions, err
	}
	for _, rule := range rules {
		if len(rule) < 3 {
			return permissions, fmt.Errorf("Invalid policy rules: %v", rule)
		}
		if !slices.Contains(permissions, rule[1]) {
			permissions = append(permissions, rule[1])
		}
	}
	return permissions, nil
}

func (s *Storage) GetRolesByUserId(userID int64) ([]string, error) {
	e, err := s.casbinEnforcer()
	if err != nil {
		return []string{}, nil
	}

	roles, err := e.GetImplicitRolesForUser(strconv.FormatInt(userID, 10))
	if err != nil {
		return []string{}, nil
	}

	if roles != nil {
		roles = slices.Compact(roles)
	} else {
		roles = []string{}
	}

	return roles, nil
}

// func (s *Storage) GetMenuPermissionByUserId(userID int64) *model

func (s *Storage) AddPolicy(rule []string) (bool, error) {
	e, err := s.casbinEnforcer()
	if err != nil {
		return false, err
	}
	return e.AddPolicy(rule)
}

func (s *Storage) casbinEnforcer() (*casbin.SyncedEnforcer, error) {
	if s == nil || s.syncedCasbinEnforcer == nil {
		return nil, errors.New("casbin enforcer is not initialized")
	}
	return s.syncedCasbinEnforcer, nil
}

func (s *Storage) getImplicitResourcesForUserSyncedly(user string, domain ...string) ([][]string, error) {
	e, err := s.casbinEnforcer()
	if err != nil {
		return nil, err
	}
	e.GetLock().RLock()
	defer e.GetLock().RUnlock()
	return e.GetImplicitResourcesForUser(user, domain...)
}

func (s *Storage) getNamedImplicitRolesForUserSyncedly(ptype, name string, domain ...string) ([]string, error) {
	e, err := s.casbinEnforcer()
	if err != nil {
		return nil, err
	}
	e.GetLock().RLock()
	defer e.GetLock().RUnlock()
	return e.GetNamedImplicitRolesForUser(ptype, name, domain...)
}

func (s *Storage) getImplicitUsersForRoleSyncedly(name string, domain ...string) ([]string, error) {
	e, err := s.casbinEnforcer()
	if err != nil {
		return nil, err
	}
	e.GetLock().RLock()
	defer e.GetLock().RUnlock()
	return e.GetImplicitUsersForRole(name, domain...)
}

func (s *Storage) getDomainsForUserSyncedly(user string) ([]string, error) {
	e, err := s.casbinEnforcer()
	if err != nil {
		return nil, err
	}
	e.GetLock().RLock()
	defer e.GetLock().RUnlock()
	return e.GetDomainsForUser(user)
}

func (s *Storage) getAllowedObjectConditionsSyncedly(user, action, prefix string) ([]string, error) {
	e, err := s.casbinEnforcer()
	if err != nil {
		return nil, err
	}
	e.GetLock().RLock()
	defer e.GetLock().RUnlock()
	return e.GetAllowedObjectConditions(user, action, prefix)
}

func (s *Storage) getImplicitUsersForResourceSyncedly(resource string) ([][]string, error) {
	e, err := s.casbinEnforcer()
	if err != nil {
		return nil, err
	}
	e.GetLock().RLock()
	defer e.GetLock().RUnlock()
	rules, err := e.GetImplicitUsersForResource(resource)
	return clonePolicyRules(rules), err
}

func (s *Storage) getNamedImplicitUsersForResourceSyncedly(ptype, resource string) ([][]string, error) {
	e, err := s.casbinEnforcer()
	if err != nil {
		return nil, err
	}
	e.GetLock().RLock()
	defer e.GetLock().RUnlock()
	rules, err := e.GetNamedImplicitUsersForResource(ptype, resource)
	return clonePolicyRules(rules), err
}

func (s *Storage) getImplicitUsersForResourceByDomainSyncedly(resource, domain string) ([][]string, error) {
	e, err := s.casbinEnforcer()
	if err != nil {
		return nil, err
	}
	e.GetLock().RLock()
	defer e.GetLock().RUnlock()
	rules, err := e.GetImplicitUsersForResourceByDomain(resource, domain)
	return clonePolicyRules(rules), err
}

func (s *Storage) getAllUsersByDomainSyncedly(domain string) ([]string, error) {
	e, err := s.casbinEnforcer()
	if err != nil {
		return nil, err
	}
	e.GetLock().RLock()
	defer e.GetLock().RUnlock()
	return e.GetAllUsersByDomain(domain)
}

func (s *Storage) getAllDomainsSyncedly() ([]string, error) {
	e, err := s.casbinEnforcer()
	if err != nil {
		return nil, err
	}
	e.GetLock().RLock()
	defer e.GetLock().RUnlock()
	return e.GetAllDomains()
}

func (s *Storage) getAllRolesByDomainSyncedly(domain string) ([]string, error) {
	e, err := s.casbinEnforcer()
	if err != nil {
		return nil, err
	}
	e.GetLock().RLock()
	defer e.GetLock().RUnlock()
	return e.GetAllRolesByDomain(domain)
}

func (s *Storage) getFilteredNamedPolicyWithMatcherSyncedly(ptype, matcher string) ([][]string, error) {
	e, err := s.casbinEnforcer()
	if err != nil {
		return nil, err
	}
	e.GetLock().RLock()
	defer e.GetLock().RUnlock()
	rules, err := e.GetFilteredNamedPolicyWithMatcher(ptype, matcher)
	return clonePolicyRules(rules), err
}

func (s *Storage) deleteAllUsersByDomainSyncedly(domain string) (bool, error) {
	e, err := s.casbinEnforcer()
	if err != nil {
		return false, err
	}
	e.GetLock().Lock()
	defer e.GetLock().Unlock()
	return e.DeleteAllUsersByDomain(domain)
}

// Some Casbin queries return policy rows that still belong to the enforcer.
func clonePolicyRules(rules [][]string) [][]string {
	result := slices.Clone(rules)
	for i := range result {
		result[i] = slices.Clone(result[i])
	}
	return result
}
