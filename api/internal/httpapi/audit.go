package httpapi

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"github.com/google/uuid"
)

// audit writes an append-only audit record using the privileged pool.
func (s *Server) audit(ctx context.Context, tenantID *uuid.UUID, actorID *uuid.UUID, actorEmail, action, entityType, entityID string, meta any, ip string) {
	var metaBytes []byte
	if meta != nil {
		metaBytes, _ = json.Marshal(meta)
	} else {
		metaBytes = []byte("{}")
	}
	if actorEmail == "" && actorID != nil {
		_ = s.db.Admin.QueryRow(ctx, `SELECT email FROM platform.users WHERE id=$1`, *actorID).Scan(&actorEmail)
	}
	if _, err := s.db.Admin.Exec(ctx, `INSERT INTO platform.audit_logs
		(tenant_id, actor_user_id, actor_email, action, entity_type, entity_id, metadata, ip)
		VALUES ($1,$2,$3,$4,$5,$6,$7::jsonb,$8)`,
		tenantID, actorID, actorEmail, action, nullStr(entityType), nullStr(entityID), string(metaBytes), ip); err != nil {
		log.Printf("audit write failed (%s): %v", action, err)
	}
}

func (s *Server) auditReq(r *http.Request, tenantID *uuid.UUID, action, entityType, entityID string, meta any) {
	u := userFrom(r.Context())
	var uid *uuid.UUID
	email := ""
	if u != nil {
		id := u.ID
		uid = &id
		email = u.Email
	}
	s.audit(r.Context(), tenantID, uid, email, action, entityType, entityID, meta, clientIP(r))
}

func nullStr(s string) *string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	return &s
}
