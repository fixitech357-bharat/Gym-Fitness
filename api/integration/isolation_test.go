package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"journeyfit/api/internal/config"
	"journeyfit/api/internal/db"
	"journeyfit/api/internal/httpapi"
)

type testEnv struct {
	t      *testing.T
	pools  *db.Pools
	srv    *httptest.Server
	client *http.Client
}

func setup(t *testing.T) *testEnv {
	t.Helper()
	cfg := config.Load()
	// Tests assume the development database is migrated and seeded.
	_ = os.Setenv("AUTO_MIGRATE", "false")
	ctx := context.Background()
	pools, err := db.NewPools(ctx, cfg)
	if err != nil {
		t.Fatalf("connect to database (run migrate + seed first): %v", err)
	}
	api := httpapi.New(cfg, pools)
	srv := httptest.NewServer(api.Router())
	jar, _ := cookiejar.New(nil)
	cli := &http.Client{Jar: jar}
	env := &testEnv{t: t, pools: pools, srv: srv, client: cli}
	t.Cleanup(func() {
		srv.Close()
		pools.Close()
	})
	return env
}

func (e *testEnv) request(method, path string, body any, headers map[string]string) (int, []byte) {
	e.t.Helper()
	var rdr io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rdr = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, e.srv.URL+path, rdr)
	if err != nil {
		e.t.Fatalf("new request: %v", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := e.client.Do(req)
	if err != nil {
		e.t.Fatalf("%s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, data
}

func (e *testEnv) login(email, password string) {
	e.t.Helper()
	// fresh cookie jar per login
	jar, _ := cookiejar.New(nil)
	e.client.Jar = jar
	code, data := e.request(http.MethodPost, "/api/v1/auth/login", map[string]string{"email": email, "password": password}, nil)
	if code != http.StatusOK {
		e.t.Fatalf("login %s failed: %d %s", email, code, string(data))
	}
}

type idName struct {
	ID   string
	Name string
}

func (e *testEnv) tenantBySlug(slug string) (uuid.UUID, string) {
	e.t.Helper()
	var id uuid.UUID
	var name string
	if err := e.pools.Admin.QueryRow(context.Background(), `SELECT id, name FROM platform.tenants WHERE slug=$1`, slug).Scan(&id, &name); err != nil {
		e.t.Fatalf("tenant %s: %v", slug, err)
	}
	return id, name
}

func (e *testEnv) userByEmail(email string) uuid.UUID {
	e.t.Helper()
	var id uuid.UUID
	if err := e.pools.Admin.QueryRow(context.Background(), `SELECT id FROM platform.users WHERE email=$1`, email).Scan(&id); err != nil {
		e.t.Fatalf("user %s: %v", email, err)
	}
	return id
}

func TestRLSTenantIsolation(t *testing.T) {
	env := setup(t)
	ctx := context.Background()
	powerID, _ := env.tenantBySlug("power-gym")
	fitzoneID, _ := env.tenantBySlug("fitzone")
	powerOwner := env.userByEmail("owner@powergym.in")
	fitzoneOwner := env.userByEmail("owner@fitzone.in")

	// Power Gym owner sees only Power Gym's 9 clients, even without a filter.
	var powerCount, foreignCount int
	powerTenant := powerID
	err := env.pools.WithAppTx(ctx, db.TxAuth{UserID: powerOwner, TenantID: &powerTenant, IsStaff: true}, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM fitness.clients WHERE deleted_at IS NULL`).Scan(&powerCount); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT COUNT(*) FROM fitness.clients WHERE tenant_id=$1`, fitzoneID).Scan(&foreignCount)
	})
	if err != nil {
		t.Fatalf("power owner RLS query: %v", err)
	}
	if powerCount != 9 {
		t.Fatalf("expected Power Gym owner to see 9 clients, got %d", powerCount)
	}
	if foreignCount != 0 {
		t.Fatalf("RLS leak: Power Gym owner saw %d FitZone clients", foreignCount)
	}

	// FitZone owner sees only the 4 FitZone clients.
	fzTenant := fitzoneID
	var fzCount int
	err = env.pools.WithAppTx(ctx, db.TxAuth{UserID: fitzoneOwner, TenantID: &fzTenant, IsStaff: true}, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT COUNT(*) FROM fitness.clients WHERE deleted_at IS NULL`).Scan(&fzCount)
	})
	if err != nil {
		t.Fatalf("fitzone owner RLS query: %v", err)
	}
	if fzCount != 4 {
		t.Fatalf("expected FitZone owner to see 4 clients, got %d", fzCount)
	}

	// Cross-tenant writes are rejected by RLS.
	err = env.pools.WithAppTx(ctx, db.TxAuth{UserID: fitzoneOwner, TenantID: &fzTenant, IsStaff: true}, func(tx pgx.Tx) error {
		var uid uuid.UUID
		_ = tx.QueryRow(ctx, `SELECT id FROM platform.users WHERE email='independent@journeyfitdaily.com'`).Scan(&uid)
		_, e := tx.Exec(ctx, `INSERT INTO fitness.clients (tenant_id, user_id, goal, status) VALUES ($1,$2,'x','active')`, powerID, uid)
		return e
	})
	if err == nil {
		t.Fatalf("RLS should have blocked FitZone owner from inserting a Power Gym client")
	}

	// A client (non-staff) only sees their own client record and cannot see others in the same gym.
	powerClient := env.userByEmail("client@powergym.in")
	var ownRows int
	err = env.pools.WithAppTx(ctx, db.TxAuth{UserID: powerClient, TenantID: &powerTenant, IsStaff: false}, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT COUNT(*) FROM fitness.clients WHERE deleted_at IS NULL`).Scan(&ownRows)
	})
	if err != nil {
		t.Fatalf("client RLS query: %v", err)
	}
	if ownRows != 1 {
		t.Fatalf("client should see exactly their own record, got %d rows", ownRows)
	}

	// Audit data is not writable by the app role (append-only via admin connection only).
	var auditTouched int64
	err = env.pools.WithAppTx(ctx, db.TxAuth{UserID: powerOwner, TenantID: &powerTenant, IsStaff: true}, func(tx pgx.Tx) error {
		tag, e := tx.Exec(ctx, `UPDATE platform.audit_logs SET action='tampered' WHERE tenant_id=$1`, powerID)
		auditTouched = tag.RowsAffected()
		return e
	})
	if err == nil && auditTouched > 0 {
		t.Fatalf("app role modified %d audit rows; audit logs must be immutable", auditTouched)
	}
	var tampered int
	_ = env.pools.Admin.QueryRow(ctx, `SELECT COUNT(*) FROM platform.audit_logs WHERE action='tampered'`).Scan(&tampered)
	if tampered > 0 {
		t.Fatalf("audit logs were tampered with")
	}
}

func TestAPITenantIsolation(t *testing.T) {
	env := setup(t)
	powerHeader := map[string]string{"X-Tenant-Slug": "power-gym"}
	fitzoneHeader := map[string]string{"X-Tenant-Slug": "fitzone"}

	// Unauthenticated workspace access is blocked.
	code, _ := env.request(http.MethodGet, "/api/v1/gym/members", nil, powerHeader)
	if code != http.StatusUnauthorized {
		t.Fatalf("expected 401 unauthenticated, got %d", code)
	}

	// Owner works in their own gym...
	env.login("owner@powergym.in", "Owner@12345")
	code, data := env.request(http.MethodGet, "/api/v1/gym/members", nil, powerHeader)
	if code != http.StatusOK {
		t.Fatalf("power owner list members: %d %s", code, string(data))
	}
	var list struct {
		Members []map[string]any `json:"members"`
	}
	_ = json.Unmarshal(data, &list)
	if len(list.Members) != 9 {
		t.Fatalf("expected 9 Power Gym members, got %d", len(list.Members))
	}

	// ...but cannot use another tenant's workspace header.
	code, data = env.request(http.MethodGet, "/api/v1/gym/members", nil, fitzoneHeader)
	if code != http.StatusForbidden {
		t.Fatalf("cross-tenant workspace access must be 403, got %d %s", code, string(data))
	}

	// Missing tenant header is rejected.
	code, _ = env.request(http.MethodGet, "/api/v1/gym/members", nil, nil)
	if code != http.StatusBadRequest {
		t.Fatalf("missing X-Tenant-Slug must be 400, got %d", code)
	}

	// Tenant owner cannot use the central admin API.
	code, _ = env.request(http.MethodGet, "/api/v1/admin/overview", nil, nil)
	if code != http.StatusForbidden {
		t.Fatalf("gym owner must not access /admin, got %d", code)
	}

	// Another gym's owner cannot read Power Gym's data.
	env.login("owner@fitzone.in", "Owner@12345")
	code, _ = env.request(http.MethodGet, "/api/v1/gym/members", nil, powerHeader)
	if code != http.StatusForbidden {
		t.Fatalf("FitZone owner reading Power Gym must be 403, got %d", code)
	}

	// A gym client cannot use the staff workspace API.
	env.login("client@powergym.in", "Client@12345")
	code, _ = env.request(http.MethodGet, "/api/v1/gym/members", nil, powerHeader)
	if code != http.StatusForbidden {
		t.Fatalf("client accessing staff API must be 403, got %d", code)
	}

	// Trainer sees only assigned clients.
	env.login("trainer@powergym.in", "Trainer@12345")
	code, data = env.request(http.MethodGet, "/api/v1/gym/members", nil, powerHeader)
	if code != http.StatusOK {
		t.Fatalf("trainer list members: %d %s", code, string(data))
	}
	list.Members = nil
	_ = json.Unmarshal(data, &list)
	if len(list.Members) == 0 || len(list.Members) >= 9 {
		t.Fatalf("trainer scope should be assigned clients only (got %d of 9)", len(list.Members))
	}

	// Member cannot pay or view another member's invoice (cross-tenant + cross-user).
	var foreignInvoice uuid.UUID
	if err := env.pools.Admin.QueryRow(context.Background(), `SELECT i.id FROM platform.invoices i JOIN platform.tenants t ON t.id=i.tenant_id WHERE t.slug='fitzone' AND i.status='paid' LIMIT 1`).Scan(&foreignInvoice); err != nil {
		t.Fatalf("find fitzone invoice: %v", err)
	}
	env.login("client@powergym.in", "Client@12345")
	code, data = env.request(http.MethodGet, "/api/v1/payments/invoices/"+foreignInvoice.String(), nil, nil)
	if code != http.StatusForbidden && code != http.StatusNotFound {
		t.Fatalf("client reading a foreign invoice must be 403/404, got %d %s", code, string(data))
	}
	code, _ = env.request(http.MethodPost, "/api/v1/payments/invoices/"+foreignInvoice.String()+"/pay", map[string]any{"method": "upi", "outcome": "success"}, nil)
	if code != http.StatusForbidden && code != http.StatusNotFound {
		t.Fatalf("client paying a foreign invoice must be 403/404, got %d", code)
	}

	// Super admin can access the central admin API and sees all tenants.
	env.login("admin@journeyfitdaily.com", "Admin@12345")
	code, data = env.request(http.MethodGet, "/api/v1/admin/overview", nil, nil)
	if code != http.StatusOK {
		t.Fatalf("admin overview: %d %s", code, string(data))
	}
	var overview struct {
		Metrics map[string]any `json:"metrics"`
	}
	_ = json.Unmarshal(data, &overview)
	if overview.Metrics["total_tenants"] != float64(4) {
		t.Fatalf("expected 4 tenants in admin overview, got %v", overview.Metrics["total_tenants"])
	}
	code, data = env.request(http.MethodGet, "/api/v1/admin/tenants", nil, nil)
	if code != http.StatusOK {
		t.Fatalf("admin tenants: %d %s", code, string(data))
	}
	var tenants struct {
		Tenants []map[string]any `json:"tenants"`
	}
	_ = json.Unmarshal(data, &tenants)
	if len(tenants.Tenants) != 4 {
		t.Fatalf("expected 4 tenants listed, got %d", len(tenants.Tenants))
	}

	// Public white-label site resolves active gyms, hides pending ones.
	code, data = env.request(http.MethodGet, "/api/v1/public/gym/fitzone", nil, nil)
	if code != http.StatusOK {
		t.Fatalf("public fitzone page: %d %s", code, string(data))
	}
	code, _ = env.request(http.MethodGet, "/api/v1/public/gym/zen-yoga", nil, nil)
	if code != http.StatusNotFound {
		t.Fatalf("pending gym public site must be 404, got %d", code)
	}
}

func TestIndividualSubscriptionAndPremiumGate(t *testing.T) {
	env := setup(t)
	ctx := context.Background()
	proUser := env.userByEmail("independent@journeyfitdaily.com")
	freeUser := env.userByEmail("dev@journeyfitdaily.com")

	var proActive, freeActive bool
	if err := env.pools.WithAppTx(ctx, db.TxAuth{UserID: proUser}, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT fitness.active_individual_premium($1)`, proUser).Scan(&proActive)
	}); err != nil {
		t.Fatalf("premium check pro: %v", err)
	}
	if err := env.pools.WithAppTx(ctx, db.TxAuth{UserID: freeUser}, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT fitness.active_individual_premium($1)`, freeUser).Scan(&freeActive)
	}); err != nil {
		t.Fatalf("premium check free: %v", err)
	}
	if !proActive || freeActive {
		t.Fatalf("premium gate wrong: pro=%v free=%v", proActive, freeActive)
	}
}
