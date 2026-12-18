package db

import (
	"context"
	"fmt"
	"io/fs"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"journeyfit/api/internal/config"
)

type Pools struct {
	// Admin is a privileged connection used only for auth, tenant resolution,
	// platform administration and creating notifications/audit records.
	Admin *pgxpool.Pool
	// App is a restricted role that is always subject to PostgreSQL RLS.
	App *pgxpool.Pool
}

type TxAuth struct {
	UserID          uuid.UUID
	TenantID        *uuid.UUID
	IsStaff         bool
	IsPlatformAdmin bool
}

func NewPools(ctx context.Context, cfg config.Config) (*Pools, error) {
	adminCfg, err := poolConfig(cfg.AdminDatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("admin database config: %w", err)
	}
	appCfg, err := poolConfig(cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("app database config: %w", err)
	}
	admin, err := pgxpool.NewWithConfig(ctx, adminCfg)
	if err != nil {
		return nil, fmt.Errorf("admin pool: %w", err)
	}
	app, err := pgxpool.NewWithConfig(ctx, appCfg)
	if err != nil {
		admin.Close()
		return nil, fmt.Errorf("app pool: %w", err)
	}
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := admin.Ping(pingCtx); err != nil {
		admin.Close()
		app.Close()
		return nil, fmt.Errorf("admin database unreachable: %w", err)
	}
	if err := app.Ping(pingCtx); err != nil {
		admin.Close()
		app.Close()
		return nil, fmt.Errorf("app database unreachable (did you run scripts/setup-db.sql?): %w", err)
	}
	return &Pools{Admin: admin, App: app}, nil
}

func poolConfig(url string) (*pgxpool.Config, error) {
	pc, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, err
	}
	pc.ConnConfig.RuntimeParams["search_path"] = "platform,fitness,public"
	pc.MaxConns = 20
	pc.MinConns = 2
	pc.MaxConnLifetime = 30 * time.Minute
	return pc, nil
}

func (p *Pools) Close() {
	if p.App != nil {
		p.App.Close()
	}
	if p.Admin != nil {
		p.Admin.Close()
	}
}

// WithAppTx opens a transaction on the restricted pool and sets RLS session
// variables from auth. Every tenant- or member-scoped query must run through it.
func (p *Pools) WithAppTx(ctx context.Context, auth TxAuth, fn func(pgx.Tx) error) error {
	tx, err := p.App.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	tenant := ""
	if auth.TenantID != nil {
		tenant = auth.TenantID.String()
	}
	staff := "off"
	if auth.IsStaff {
		staff = "on"
	}
	admin := "off"
	if auth.IsPlatformAdmin {
		admin = "on"
	}
	_, err = tx.Exec(ctx, `SELECT set_config('app.user_id',$1,true), set_config('app.tenant_id',$2,true),
		set_config('app.tenant_staff',$3,true), set_config('app.platform_admin',$4,true)`,
		auth.UserID.String(), tenant, staff, admin)
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// Migrate applies embedded SQL migrations once, in filename order.
func Migrate(ctx context.Context, admin *pgxpool.Pool, fsys fs.FS) error {
	if _, err := admin.Exec(ctx, `CREATE SCHEMA IF NOT EXISTS platform`); err != nil {
		return err
	}
	if _, err := admin.Exec(ctx, `CREATE TABLE IF NOT EXISTS platform.schema_migrations (
		version text PRIMARY KEY, applied_at timestamptz NOT NULL DEFAULT now())`); err != nil {
		return err
	}
	// Ensure the restricted app role exists (idempotent). Runs as the admin (superuser).
	if _, err := admin.Exec(ctx, `DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname='journeyfit_app') THEN CREATE ROLE journeyfit_app LOGIN PASSWORD 'journeyfit_dev_password' NOSUPERUSER NOCREATEDB NOCREATEROLE; END IF; END $$`); err != nil {
		return fmt.Errorf("ensure app role: %w", err)
	}

	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return err
	}
	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			files = append(files, e.Name())
		}
	}
	sort.Strings(files)
	for _, name := range files {
		var exists bool
		if err := admin.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM platform.schema_migrations WHERE version=$1)`, name).Scan(&exists); err != nil {
			return err
		}
		if exists {
			continue
		}
		sqlBytes, err := fs.ReadFile(fsys, name)
		if err != nil {
			return err
		}
		tx, err := admin.Begin(ctx)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, string(sqlBytes)); err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("migration %s: %w", name, err)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO platform.schema_migrations (version) VALUES ($1)`, name); err != nil {
			_ = tx.Rollback(ctx)
			return err
		}
		if err := tx.Commit(ctx); err != nil {
			return fmt.Errorf("commit migration %s: %w", name, err)
		}
	}
	return nil
}
