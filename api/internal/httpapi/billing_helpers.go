package httpapi

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type invoiceParams struct {
	TenantID       *uuid.UUID
	UserID         uuid.UUID
	SubscriptionID *uuid.UUID
	ReferenceType  string
	ReferenceID    *uuid.UUID
	Description    string
	LineItemDesc   string
	Price          float64
	Discount       float64
	Total          float64
	Status         string
	PaidAt         *time.Time
	Method         string
	DueDate        time.Time
}

func createInvoiceTx(ctx context.Context, tx pgx.Tx, p invoiceParams) (uuid.UUID, error) {
	lineItems, _ := json.Marshal([]map[string]any{{"description": valOr(p.LineItemDesc, p.Description), "amount": p.Price}})
	if p.DueDate.IsZero() {
		p.DueDate = time.Now()
	}
	var id uuid.UUID
	err := tx.QueryRow(ctx, `INSERT INTO platform.invoices
		(number, tenant_id, user_id, subscription_id, reference_type, reference_id, description, line_items, subtotal, discount, tax, total, status, due_date, paid_at, payment_method)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8::jsonb,$9,$10,0,$11,$12,$13,$14,NULLIF($15,'')) RETURNING id`,
		invoiceNumber("INV"), p.TenantID, p.UserID, p.SubscriptionID, p.ReferenceType, p.ReferenceID, p.Description, string(lineItems),
		p.Price, p.Discount, p.Total, valOr(p.Status, "pending"), dateOnly(p.DueDate), p.PaidAt, valOr(p.Method, "")).Scan(&id)
	return id, err
}

func recordManualPaymentTx(ctx context.Context, tx pgx.Tx, invoiceID uuid.UUID, tenantID *uuid.UUID, userID uuid.UUID, amount float64, method string) error {
	_, err := tx.Exec(ctx, `INSERT INTO platform.payments (invoice_id, tenant_id, user_id, amount, provider, provider_order_id, provider_payment_id, method, status)
		VALUES ($1,$2,$3,$4,'sandbox',$5,$6,$7,'paid')`, invoiceID, tenantID, userID, amount, "order_manual_"+randomHex(5), "pay_manual_"+randomHex(5), valOr(method, "cash"))
	return err
}

func activeSubscriptionTx(ctx context.Context, tx pgx.Tx, userID uuid.UUID) (hasPro bool, subID string, err error) {
	err = tx.QueryRow(ctx, `SELECT EXISTS(
		SELECT 1 FROM platform.subscriptions s JOIN platform.plans p ON p.id=s.plan_id
		WHERE s.user_id=$1 AND s.audience='individual' AND s.status IN ('active','trialing') AND s.current_period_end > now() AND p.code <> 'individual_free')`, userID).Scan(&hasPro)
	if err != nil {
		return false, "", err
	}
	_ = tx.QueryRow(ctx, `SELECT COALESCE(id::text,'') FROM platform.subscriptions s JOIN platform.plans p ON p.id=s.plan_id
		WHERE s.user_id=$1 AND s.audience='individual' AND s.status IN ('active','trialing') AND s.current_period_end > now() AND p.code <> 'individual_free'
		ORDER BY current_period_end DESC LIMIT 1`, userID).Scan(&subID)
	return hasPro, subID, nil
}
