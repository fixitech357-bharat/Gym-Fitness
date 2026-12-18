package httpapi

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type staffScope struct {
	ViewAll      bool
	ViewBranch   bool
	ViewAssigned bool
	BranchID     *uuid.UUID
	TrainerID    *uuid.UUID
	Kind         string
}

func (s *Server) buildStaffScope(ctx context.Context, tx pgx.Tx, tc *TenantContext) (*staffScope, error) {
	if tc == nil {
		return nil, fail(403, "Workspace access is required.")
	}
	sc := &staffScope{}
	if tc.can("clients.view_all") {
		sc.ViewAll = true
		return sc, nil
	}
	if tc.can("clients.view_branch") {
		sc.ViewBranch = true
		if tc.BranchID == nil {
			return nil, fail(403, "You are not assigned to a branch. Ask the gym owner to assign one.")
		}
		id := *tc.BranchID
		sc.BranchID = &id
		return sc, nil
	}
	if tc.can("clients.view_assigned") {
		sc.ViewAssigned = true
		var id uuid.UUID
		var kind string
		err := tx.QueryRow(ctx, `SELECT id, kind FROM fitness.trainers WHERE tenant_id=$1 AND user_id=$2 AND deleted_at IS NULL AND status='active'`, tc.TenantID, userFrom(ctx).ID).Scan(&id, &kind)
		if err != nil {
			return nil, fail(403, "Your trainer profile is not active. Ask the gym owner to activate it.")
		}
		sc.TrainerID = &id
		sc.Kind = kind
		return sc, nil
	}
	return nil, fail(403, "You do not have permission to view clients.")
}

func (sc *staffScope) allows(branchID, trainerID, nutritionistID *uuid.UUID) bool {
	if sc == nil {
		return false
	}
	if sc.ViewAll {
		return true
	}
	if sc.ViewBranch {
		return branchID != nil && sc.BranchID != nil && *branchID == *sc.BranchID
	}
	if sc.ViewAssigned && sc.TrainerID != nil {
		if sc.Kind == "nutritionist" {
			return nutritionistID != nil && *nutritionistID == *sc.TrainerID
		}
		return trainerID != nil && *trainerID == *sc.TrainerID
	}
	return false
}

func (sc *staffScope) listFilter(tenantCol string, startArg int, branchExpr, trainerExpr, nutritionCol string) (string, []any) {
	if sc.ViewBranch {
		return fmt.Sprintf(" AND %s = $%d", branchExpr, startArg), []any{*sc.BranchID}
	}
	if sc.ViewAssigned {
		col := trainerExpr
		if sc.Kind == "nutritionist" {
			col = nutritionCol
		}
		return fmt.Sprintf(" AND %s = $%d", col, startArg), []any{*sc.TrainerID}
	}
	return "", nil
}

type clientInfo struct {
	ID             uuid.UUID
	TenantID       uuid.UUID
	UserID         uuid.UUID
	FullName       string
	Email          string
	BranchID       *uuid.UUID
	TrainerID      *uuid.UUID
	NutritionistID *uuid.UUID
	HealthConsent  bool
	Status         string
	Notes          string
	CreatedBy      *uuid.UUID
}

func getClientInfo(ctx context.Context, tx pgx.Tx, tenantID, clientID uuid.UUID, forUpdate bool) (*clientInfo, error) {
	q := `SELECT c.id, c.tenant_id, c.user_id, u.full_name, u.email, c.branch_id, c.trainer_id, c.nutritionist_id, c.health_consent, c.status, COALESCE(c.notes,''), c.created_by
		FROM fitness.clients c JOIN platform.users u ON u.id=c.user_id
		WHERE c.id=$1 AND c.tenant_id=$2 AND c.deleted_at IS NULL`
	if forUpdate {
		q += ` FOR UPDATE OF c`
	}
	var c clientInfo
	err := tx.QueryRow(ctx, q, clientID, tenantID).Scan(&c.ID, &c.TenantID, &c.UserID, &c.FullName, &c.Email, &c.BranchID, &c.TrainerID, &c.NutritionistID, &c.HealthConsent, &c.Status, &c.Notes, &c.CreatedBy)
	if err != nil {
		return nil, fail(404, "Member not found.")
	}
	return &c, nil
}

// requireClientAccess loads a client and checks branch/trainer scoping in addition to RLS.
func (s *Server) requireClientAccess(ctx context.Context, tx pgx.Tx, tc *TenantContext, clientID uuid.UUID, forUpdate bool) (*clientInfo, error) {
	sc, err := s.buildStaffScope(ctx, tx, tc)
	if err != nil {
		return nil, err
	}
	c, err := getClientInfo(ctx, tx, tc.TenantID, clientID, forUpdate)
	if err != nil {
		return nil, err
	}
	if !sc.allows(c.BranchID, c.TrainerID, c.NutritionistID) {
		return nil, fail(403, "This member is outside your assigned branch or client list.")
	}
	return c, nil
}

func (s *Server) trainerName(ctx context.Context, tx pgx.Tx, trainerID *uuid.UUID) string {
	if trainerID == nil {
		return ""
	}
	var name string
	_ = tx.QueryRow(ctx, `SELECT u.full_name FROM fitness.trainers t JOIN platform.users u ON u.id=t.user_id WHERE t.id=$1`, *trainerID).Scan(&name)
	return name
}

func (s *Server) tenantOwnerIDs(ctx context.Context, tenantID uuid.UUID) []uuid.UUID {
	rows, err := s.db.Admin.Query(ctx, `SELECT DISTINCT ur.user_id FROM platform.user_roles ur JOIN platform.roles r ON r.id=ur.role_id
		WHERE ur.tenant_id=$1 AND r.code='gym_owner'`, tenantID)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if rows.Scan(&id) == nil {
			out = append(out, id)
		}
	}
	return out
}

func (s *Server) tenantStaffUserIDs(ctx context.Context, tenantID uuid.UUID) []uuid.UUID {
	rows, err := s.db.Admin.Query(ctx, `SELECT DISTINCT ur.user_id FROM platform.user_roles ur JOIN platform.roles r ON r.id=ur.role_id
		WHERE ur.tenant_id=$1 AND r.code IN ('gym_owner','gym_admin','branch_manager','trainer','nutritionist')`, tenantID)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if rows.Scan(&id) == nil {
			out = append(out, id)
		}
	}
	return out
}
