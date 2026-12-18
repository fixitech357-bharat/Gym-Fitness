package httpapi

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func scanInvoice(row interface{ Scan(...any) error }) (*InvoiceRow, error) {
	var inv InvoiceRow
	var lineRaw []byte
	var due time.Time
	var paidAt *time.Time
	var method, notes, payerName, payerEmail, gymName, tenantID, userID, subID, refID *string
	err := row.Scan(&inv.ID, &inv.Number, &tenantID, &userID, &subID, &inv.ReferenceType, &refID, &inv.Description, &lineRaw,
		&inv.Subtotal, &inv.Discount, &inv.Tax, &inv.Total, &inv.Status, &due, &inv.IssuedAt, &paidAt, &method, &notes, &payerName, &payerEmail, &gymName)
	if err != nil {
		return nil, err
	}
	inv.LineItems = parseJSONArray(lineRaw)
	inv.DueDate = dateOnly(due)
	inv.PaidAt = paidAt
	inv.PaymentMethod = deref(method)
	inv.Notes = deref(notes)
	inv.PayerName = deref(payerName)
	inv.PayerEmail = deref(payerEmail)
	inv.GymName = deref(gymName)
	inv.TenantID = deref(tenantID)
	inv.UserID = deref(userID)
	inv.SubscriptionID = deref(subID)
	inv.ReferenceID = deref(refID)
	return &inv, nil
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

const invoiceSelect = `SELECT i.id, i.number, i.tenant_id::text, i.user_id::text, i.subscription_id::text, i.reference_type, i.reference_id::text,
	i.description, i.line_items, i.subtotal::float8, i.discount::float8, i.tax::float8, i.total::float8, i.status, i.due_date, i.issued_at, i.paid_at,
	i.payment_method, i.notes, u.full_name, u.email, t.name
	FROM platform.invoices i
	LEFT JOIN platform.users u ON u.id=i.user_id
	LEFT JOIN platform.tenants t ON t.id=i.tenant_id`

func (s *Server) getInvoiceByID(ctx context.Context, id uuid.UUID) (*InvoiceRow, error) {
	inv, err := scanInvoice(s.db.Admin.QueryRow(ctx, invoiceSelect+` WHERE i.id=$1`, id))
	if err != nil {
		return nil, fail(404, "Invoice not found.")
	}
	return inv, nil
}

func (s *Server) canAccessInvoice(ctx context.Context, u *AuthUser, inv *InvoiceRow) bool {
	if inv.UserID == u.ID.String() {
		return true
	}
	if inv.TenantID != "" {
		if tid, err := uuid.Parse(inv.TenantID); err == nil && s.userIsTenantStaff(ctx, u.ID, tid) {
			return true
		}
	}
	return false
}

func (s *Server) handleGetInvoice(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r.Context())
	id, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	inv, err := s.getInvoiceByID(r.Context(), id)
	if err != nil {
		writeErr(w, err)
		return
	}
	if !s.canAccessInvoice(r.Context(), u, inv) {
		writeErr(w, fail(403, "You do not have access to this invoice."))
		return
	}
	mode := "sandbox"
	if s.cfg.RazorpayConfigured() {
		mode = "razorpay"
	}
	// In production with Razorpay configured, sandbox simulation is disabled server-side.
	sandboxAllowed := !(s.cfg.RazorpayConfigured() && s.cfg.Env == "production")
	resp := map[string]any{"invoice": inv, "payment_mode": mode, "razorpay_key_id": "", "sandbox_allowed": sandboxAllowed}
	if mode == "razorpay" {
		resp["razorpay_key_id"] = s.cfg.RazorpayKeyID
	}
	// Attach payment attempts (safe: caller already passed access check).
	rows, _ := s.db.Admin.Query(r.Context(), `SELECT id, provider, COALESCE(provider_order_id,''), COALESCE(provider_payment_id,''), COALESCE(method,''), status, COALESCE(failure_reason,''), amount::float8, created_at
		FROM platform.payments WHERE invoice_id=$1 ORDER BY created_at DESC`, inv.ID)
	attempts := []map[string]any{}
	if rows != nil {
		for rows.Next() {
			var pid, provider, orderID, payID, method, status, reason string
			var amount float64
			var created time.Time
			if rows.Scan(&pid, &provider, &orderID, &payID, &method, &status, &reason, &amount, &created) == nil {
				attempts = append(attempts, map[string]any{"id": pid, "provider": provider, "order_id": orderID, "payment_id": payID, "method": method, "status": status, "failure_reason": reason, "amount": amount, "created_at": created})
			}
		}
		rows.Close()
	}
	resp["attempts"] = attempts
	writeJSON(w, 200, resp)
}

type payReq struct {
	Method   string `json:"method"`
	Simulate string `json:"simulate"`
}

// handlePayInvoice completes a payment using the built-in sandbox provider.
// It is disabled in production when Razorpay live/test keys are configured.
func (s *Server) handlePayInvoice(w http.ResponseWriter, r *http.Request) {
	if s.cfg.RazorpayConfigured() && s.cfg.Env == "production" {
		writeErr(w, fail(400, "Online payments are processed through Razorpay. Please use the Razorpay checkout."))
		return
	}
	u := userFrom(r.Context())
	id, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	var req payReq
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	method := strings.ToLower(strings.TrimSpace(req.Method))
	if method != "upi" && method != "card" && method != "netbanking" && method != "wallet" {
		writeErr(w, fail(400, "Choose a valid payment method."))
		return
	}
	simulate := strings.ToLower(strings.TrimSpace(req.Simulate))
	if simulate == "" {
		simulate = "success"
	}
	inv, err := s.getInvoiceByID(r.Context(), id)
	if err != nil {
		writeErr(w, err)
		return
	}
	if !s.canAccessInvoice(r.Context(), u, inv) {
		writeErr(w, fail(403, "You do not have access to this invoice."))
		return
	}
	if inv.Status == "paid" {
		writeJSON(w, 200, map[string]any{"status": "paid", "invoice": inv, "already_paid": true})
		return
	}
	if inv.Status == "cancelled" || inv.Status == "refunded" {
		writeErr(w, fail(400, "This invoice can no longer be paid."))
		return
	}
	tx, err := s.db.Admin.Begin(r.Context())
	if err != nil {
		writeErr(w, err)
		return
	}
	defer func() { _ = tx.Rollback(r.Context()) }()

	// Lock the invoice row so two concurrent attempts cannot both succeed.
	var status string
	if err := tx.QueryRow(r.Context(), `SELECT status FROM platform.invoices WHERE id=$1 FOR UPDATE`, id).Scan(&status); err != nil {
		writeErr(w, fail(404, "Invoice not found."))
		return
	}
	if status == "paid" {
		if err := tx.Commit(r.Context()); err != nil {
			writeErr(w, err)
			return
		}
		inv, _ = s.getInvoiceByID(r.Context(), id)
		writeJSON(w, 200, map[string]any{"status": "paid", "invoice": inv, "already_paid": true})
		return
	}
	if simulate == "failure" {
		orderID := "order_sbx_" + randomHex(8)
		_, err = tx.Exec(r.Context(), `INSERT INTO platform.payments (invoice_id, tenant_id, user_id, amount, provider, provider_order_id, method, status, failure_reason)
			VALUES ($1,$2,$3,$4,'sandbox',$5,$6,'failed','Simulated payment failure')`,
			id, nullUUID(inv.TenantID), nullUUID(inv.UserID), inv.Total, orderID, method)
		if err != nil {
			writeErr(w, err)
			return
		}
		_, _ = tx.Exec(r.Context(), `UPDATE platform.invoices SET status='failed', updated_at=now() WHERE id=$1`, id)
		if err := tx.Commit(r.Context()); err != nil {
			writeErr(w, err)
			return
		}
		inv, _ = s.getInvoiceByID(r.Context(), id)
		s.auditReq(r, nullUUID(inv.TenantID), "payment.failed", "invoice", inv.ID, map[string]any{"invoice": inv.Number, "provider": "sandbox", "method": method})
		if inv.UserID != "" {
			if uid, perr := uuid.Parse(inv.UserID); perr == nil {
				_ = s.notify(r.Context(), NotifyInput{UserID: uid, TenantID: nullUUID(inv.TenantID), Type: "payment_failed", Title: "Payment failed", Body: fmt.Sprintf("Your payment of ₹%.0f for invoice %s did not go through. Please try again.", inv.Total, inv.Number), Link: "/app/membership"})
			}
		}
		writeJSON(w, 200, map[string]any{"status": "failed", "invoice": inv, "message": "Payment failed. No money was taken. You can try again."})
		return
	}
	payID := "pay_sbx_" + randomHex(8)
	orderID := "order_sbx_" + randomHex(8)
	_, err = tx.Exec(r.Context(), `INSERT INTO platform.payments (invoice_id, tenant_id, user_id, amount, provider, provider_order_id, provider_payment_id, method, status)
		VALUES ($1,$2,$3,$4,'sandbox',$5,$6,$7,'paid')`,
		id, nullUUID(inv.TenantID), nullUUID(inv.UserID), inv.Total, orderID, payID, method)
	if err != nil {
		writeErr(w, err)
		return
	}
	_, err = tx.Exec(r.Context(), `UPDATE platform.invoices SET status='paid', paid_at=now(), payment_method=$2, updated_at=now() WHERE id=$1`, id, method)
	if err != nil {
		writeErr(w, err)
		return
	}
	if err := s.fulfillInvoiceTx(r.Context(), tx, inv, method); err != nil {
		writeErr(w, err)
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		writeErr(w, err)
		return
	}
	s.auditReq(r, nullUUID(inv.TenantID), "payment.received", "invoice", inv.ID, map[string]any{"invoice": inv.Number, "amount": inv.Total, "provider": "sandbox", "method": method, "payment_id": payID})
	s.postPaymentNotifications(r.Context(), inv)
	inv, _ = s.getInvoiceByID(r.Context(), id)
	writeJSON(w, 200, map[string]any{"status": "paid", "invoice": inv, "payment_id": payID})
}

// fulfillInvoiceTx activates a subscription or membership after payment.
func (s *Server) fulfillInvoiceTx(ctx context.Context, tx pgx.Tx, inv *InvoiceRow, method string) error {
	now := time.Now()
	if inv.SubscriptionID != "" {
		subID, err := uuid.Parse(inv.SubscriptionID)
		if err == nil {
			var audience string
			_ = tx.QueryRow(ctx, `SELECT audience FROM platform.subscriptions WHERE id=$1`, subID).Scan(&audience)
			_, err = tx.Exec(ctx, `UPDATE platform.subscriptions SET status='active', amount=$2,
				current_period_start=COALESCE(current_period_start, $3), updated_at=now() WHERE id=$1 AND status <> 'cancelled'`, subID, inv.Total, now)
			if err != nil {
				return err
			}
			// A new plan replaces older active subscriptions of the same audience.
			if inv.TenantID != "" {
				_, err = tx.Exec(ctx, `UPDATE platform.subscriptions SET status='cancelled', cancelled_at=now(), updated_at=now()
					WHERE tenant_id=$1 AND audience=$2 AND id <> $3 AND status IN ('active','trialing','past_due','paused')`, inv.TenantID, audience, subID)
				if err != nil {
					return err
				}
			} else if inv.UserID != "" {
				_, err = tx.Exec(ctx, `UPDATE platform.subscriptions SET status='cancelled', cancelled_at=now(), updated_at=now()
					WHERE user_id=$1 AND tenant_id IS NULL AND audience=$2 AND id <> $3 AND status IN ('active','trialing','past_due','paused')`, inv.UserID, audience, subID)
				if err != nil {
					return err
				}
			}
		}
	}
	if inv.ReferenceType == "membership" && inv.ReferenceID != "" {
		mid, err := uuid.Parse(inv.ReferenceID)
		if err == nil {
			_, err = tx.Exec(ctx, `UPDATE fitness.client_memberships SET status='active', amount_paid=$2, updated_at=now() WHERE id=$1 AND status IN ('pending','frozen')`, mid, inv.Total)
			if err != nil {
				return err
			}
			_, err = tx.Exec(ctx, `UPDATE fitness.clients SET status='active', updated_at=now() WHERE id=(SELECT client_id FROM fitness.client_memberships WHERE id=$1) AND status <> 'cancelled'`, mid)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *Server) postPaymentNotifications(ctx context.Context, inv *InvoiceRow) {
	if inv.UserID != "" {
		if uid, err := uuid.Parse(inv.UserID); err == nil {
			_ = s.notify(ctx, NotifyInput{UserID: uid, TenantID: nullUUID(inv.TenantID), Type: "payment_receipt", Title: "Payment received", Body: fmt.Sprintf("We received ₹%.2f for invoice %s. A receipt is saved in your account.", inv.Total, inv.Number), Link: "/app/membership"})
		}
	}
	if inv.TenantID != "" {
		if tid, err := uuid.Parse(inv.TenantID); err == nil {
			rows, qerr := s.db.Admin.Query(ctx, `SELECT DISTINCT ur.user_id FROM platform.user_roles ur JOIN platform.roles r ON r.id=ur.role_id
				WHERE ur.tenant_id=$1 AND r.code IN ('gym_owner','gym_admin','branch_manager')`, tid)
			if qerr == nil {
				var ids []uuid.UUID
				for rows.Next() {
					var id uuid.UUID
					if rows.Scan(&id) == nil {
						ids = append(ids, id)
					}
				}
				rows.Close()
				for _, id := range ids {
					_ = s.notify(ctx, NotifyInput{UserID: id, TenantID: &tid, Type: "payment_received", Title: "Payment received", Body: fmt.Sprintf("%s paid ₹%.2f for invoice %s.", inv.PayerName, inv.Total, inv.Number), Link: "/gym/" + s.tenantSlug(ctx, tid) + "/dashboard/members"})
				}
			}
		}
	}
}

func (s *Server) tenantSlug(ctx context.Context, tid uuid.UUID) string {
	var slug string
	_ = s.db.Admin.QueryRow(ctx, `SELECT slug FROM platform.tenants WHERE id=$1`, tid).Scan(&slug)
	return slug
}

func nullUUID(s string) *uuid.UUID {
	if s == "" {
		return nil
	}
	id, err := uuid.Parse(s)
	if err != nil {
		return nil
	}
	return &id
}

// ---------- Razorpay (real test/live integration when keys are configured) ----------

func (s *Server) handleRazorpayOrder(w http.ResponseWriter, r *http.Request) {
	if !s.cfg.RazorpayConfigured() {
		writeErr(w, fail(400, "Razorpay is not configured. Use the sandbox checkout for testing."))
		return
	}
	u := userFrom(r.Context())
	id, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	inv, err := s.getInvoiceByID(r.Context(), id)
	if err != nil {
		writeErr(w, err)
		return
	}
	if !s.canAccessInvoice(r.Context(), u, inv) {
		writeErr(w, fail(403, "You do not have access to this invoice."))
		return
	}
	if inv.Status == "paid" {
		writeJSON(w, 200, map[string]any{"already_paid": true, "invoice": inv})
		return
	}
	if inv.Status == "cancelled" || inv.Status == "refunded" {
		writeErr(w, fail(400, "This invoice can no longer be paid."))
		return
	}
	payload := map[string]any{
		"amount":   int(inv.Total * 100),
		"currency": "INR",
		"receipt":  inv.Number,
		"notes":    map[string]string{"invoice_id": inv.ID, "gym": inv.GymName},
	}
	body, _ := json.Marshal(payload)
	req, _ := http.NewRequestWithContext(r.Context(), http.MethodPost, "https://api.razorpay.com/v1/orders", bytes.NewReader(body))
	req.SetBasicAuth(s.cfg.RazorpayKeyID, s.cfg.RazorpayKeySecret)
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.httpClient.Do(req)
	if err != nil {
		writeErr(w, fail(502, "Could not reach Razorpay. Please try again."))
		return
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode >= 300 {
		writeErr(w, fail(502, "Razorpay order creation failed. Check your payment keys."))
		return
	}
	var order struct {
		ID       string `json:"id"`
		Amount   int    `json:"amount"`
		Currency string `json:"currency"`
	}
	if err := json.Unmarshal(respBody, &order); err != nil || order.ID == "" {
		writeErr(w, fail(502, "Invalid response from Razorpay."))
		return
	}
	_, _ = s.db.Admin.Exec(r.Context(), `INSERT INTO platform.payments (invoice_id, tenant_id, user_id, amount, provider, provider_order_id, status)
		VALUES ($1,$2,$3,$4,'razorpay',$5,'created')`, id, nullUUID(inv.TenantID), nullUUID(inv.UserID), inv.Total, order.ID)
	s.auditReq(r, nullUUID(inv.TenantID), "payment.order_created", "invoice", inv.ID, map[string]any{"provider": "razorpay", "order_id": order.ID})
	writeJSON(w, 200, map[string]any{
		"key_id": s.cfg.RazorpayKeyID, "order_id": order.ID, "amount": order.Amount, "currency": order.Currency,
		"invoice": inv, "name": "JourneyFitDaily", "description": inv.Description, "prefill_name": inv.PayerName, "prefill_email": inv.PayerEmail,
	})
}

type razorpayVerifyReq struct {
	OrderID   string `json:"razorpay_order_id"`
	PaymentID string `json:"razorpay_payment_id"`
	Signature string `json:"razorpay_signature"`
}

func (s *Server) handleRazorpayVerify(w http.ResponseWriter, r *http.Request) {
	if !s.cfg.RazorpayConfigured() {
		writeErr(w, fail(400, "Razorpay is not configured."))
		return
	}
	u := userFrom(r.Context())
	id, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	var req razorpayVerifyReq
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	inv, err := s.getInvoiceByID(r.Context(), id)
	if err != nil {
		writeErr(w, err)
		return
	}
	if !s.canAccessInvoice(r.Context(), u, inv) {
		writeErr(w, fail(403, "You do not have access to this invoice."))
		return
	}
	mac := hmac.New(sha256.New, []byte(s.cfg.RazorpayKeySecret))
	mac.Write([]byte(req.OrderID + "|" + req.PaymentID))
	expected := hex.EncodeToString(mac.Sum(nil))
	if req.Signature == "" || !hmac.Equal([]byte(expected), []byte(req.Signature)) {
		writeErr(w, fail(400, "Payment signature verification failed."))
		return
	}
	tx, err := s.db.Admin.Begin(r.Context())
	if err != nil {
		writeErr(w, err)
		return
	}
	defer func() { _ = tx.Rollback(r.Context()) }()
	var existingID uuid.UUID
	err = tx.QueryRow(r.Context(), `SELECT id FROM platform.payments WHERE invoice_id=$1 AND provider='razorpay' AND provider_order_id=$2 FOR UPDATE`, id, req.OrderID).Scan(&existingID)
	if err != nil {
		writeErr(w, fail(400, "Payment order was not found for this invoice."))
		return
	}
	_, err = tx.Exec(r.Context(), `UPDATE platform.payments SET status='paid', provider_payment_id=$2, method='razorpay', updated_at=now() WHERE id=$1`, existingID, req.PaymentID)
	if err != nil {
		writeErr(w, err)
		return
	}
	_, err = tx.Exec(r.Context(), `UPDATE platform.invoices SET status='paid', paid_at=now(), payment_method='razorpay', updated_at=now() WHERE id=$1 AND status <> 'paid'`, id)
	if err != nil {
		writeErr(w, err)
		return
	}
	if err := s.fulfillInvoiceTx(r.Context(), tx, inv, "razorpay"); err != nil {
		writeErr(w, err)
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		writeErr(w, err)
		return
	}
	s.auditReq(r, nullUUID(inv.TenantID), "payment.received", "invoice", inv.ID, map[string]any{"provider": "razorpay", "payment_id": req.PaymentID, "order_id": req.OrderID, "amount": inv.Total})
	s.postPaymentNotifications(r.Context(), inv)
	inv, _ = s.getInvoiceByID(r.Context(), id)
	writeJSON(w, 200, map[string]any{"status": "paid", "invoice": inv})
}
