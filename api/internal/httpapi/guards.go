package httpapi

import (
	"context"

	"github.com/google/uuid"
)

func (s *Server) userIsPlatformAdmin(ctx context.Context, uid uuid.UUID) bool {
	var ok bool
	_ = s.db.Admin.QueryRow(ctx, `SELECT EXISTS(
		SELECT 1 FROM platform.user_roles ur JOIN platform.roles r ON r.id=ur.role_id
		WHERE ur.user_id=$1 AND ur.tenant_id IS NULL AND r.code IN ('super_admin','platform_admin'))`, uid).Scan(&ok)
	return ok
}

func (s *Server) userPlatformPerms(ctx context.Context, uid uuid.UUID) []string {
	rows, err := s.db.Admin.Query(ctx, `SELECT DISTINCT p.code FROM platform.user_roles ur
		JOIN platform.role_permissions rp ON rp.role_id=ur.role_id
		JOIN platform.permissions p ON p.id=rp.permission_id
		WHERE ur.user_id=$1 AND ur.tenant_id IS NULL AND p.code LIKE 'platform.%'`, uid)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var c string
		if rows.Scan(&c) == nil {
			out = append(out, c)
		}
	}
	return out
}

func (s *Server) userIsTenantStaff(ctx context.Context, uid, tenantID uuid.UUID) bool {
	if s.userIsPlatformAdmin(ctx, uid) {
		return true
	}
	var ok bool
	_ = s.db.Admin.QueryRow(ctx, `SELECT EXISTS(
		SELECT 1 FROM platform.user_roles ur JOIN platform.roles r ON r.id=ur.role_id
		WHERE ur.user_id=$1 AND ur.tenant_id=$2 AND r.code IN ('gym_owner','gym_admin','branch_manager','trainer','nutritionist'))`, uid, tenantID).Scan(&ok)
	return ok
}

func (s *Server) tenantRoleCodes(ctx context.Context, uid, tenantID uuid.UUID) []string {
	rows, err := s.db.Admin.Query(ctx, `SELECT r.code FROM platform.user_roles ur JOIN platform.roles r ON r.id=ur.role_id
		WHERE ur.user_id=$1 AND ur.tenant_id=$2`, uid, tenantID)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var c string
		if rows.Scan(&c) == nil {
			out = append(out, c)
		}
	}
	return out
}

func containsString(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}
