package http

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"go-finance-htmx/internal/app"
	"go-finance-htmx/internal/domain"
	"go-finance-htmx/internal/http/templates"
)

type TransactionHandlers struct {
	TxSvc  *app.TransactionService
	CatSvc *app.CategoryService
	Log    *slog.Logger
}

func (h *TransactionHandlers) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}
	yearStr := r.URL.Query().Get("year")
	monthStr := r.URL.Query().Get("month")
	kindFilter := r.URL.Query().Get("kind")
	categoryFilter := r.URL.Query().Get("category_id")
	now := time.Now().UTC()
	year, month := now.Year(), int(now.Month())
	if yearStr != "" {
		if y, err := strconv.Atoi(yearStr); err == nil && y >= 2020 && y <= 2030 {
			year = y
		}
	}
	if monthStr != "" {
		if m, err := strconv.Atoi(monthStr); err == nil && m >= 1 && m <= 12 {
			month = m
		}
	}
	from := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	to := from.AddDate(0, 1, 0).Add(-time.Nanosecond)
	var kind *domain.Kind
	if kindFilter == "income" || kindFilter == "expense" {
		k := domain.Kind(kindFilter)
		kind = &k
	}
	var catID *uuid.UUID
	if categoryFilter != "" {
		if id, err := uuid.Parse(categoryFilter); err == nil {
			catID = &id
		}
	}
	filter := app.TransactionListFilter{
		From:       &from,
		To:         &to,
		Kind:       kind,
		CategoryID: catID,
		Limit:      100,
		Offset:     0,
	}
	transactions, err := h.TxSvc.List(r.Context(), userID, filter)
	if err != nil {
		RespondError(w, r, err, h.Log)
		return
	}
	categories, err := h.CatSvc.ListByUser(r.Context(), userID, nil)
	if err != nil {
		RespondError(w, r, err, h.Log)
		return
	}
	token := CSRFTokenFromContext(r.Context())
	ys, ms := strconv.Itoa(year), strconv.Itoa(month)
	isHX := r.Header.Get("HX-Request") != ""
	if isHX {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = templates.TransactionsListContent(transactions, token).Render(r.Context(), w)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = templates.BaseLayout("Transactions", token, templates.TransactionsList(transactions, categories, token, ys, ms, kindFilter, categoryFilter)).Render(r.Context(), w)
}

func (h *TransactionHandlers) PartialList(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		RespondError(w, r, domain.ErrUnauthorized, h.Log)
		return
	}
	yearStr := r.URL.Query().Get("year")
	monthStr := r.URL.Query().Get("month")
	kindFilter := r.URL.Query().Get("kind")
	categoryFilter := r.URL.Query().Get("category_id")
	now := time.Now().UTC()
	year, month := now.Year(), int(now.Month())
	if yearStr != "" {
		if y, err := strconv.Atoi(yearStr); err == nil && y >= 2020 && y <= 2030 {
			year = y
		}
	}
	if monthStr != "" {
		if m, err := strconv.Atoi(monthStr); err == nil && m >= 1 && m <= 12 {
			month = m
		}
	}
	from := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	to := from.AddDate(0, 1, 0).Add(-time.Nanosecond)
	var kind *domain.Kind
	if kindFilter == "income" || kindFilter == "expense" {
		k := domain.Kind(kindFilter)
		kind = &k
	}
	var catID *uuid.UUID
	if categoryFilter != "" {
		if id, err := uuid.Parse(categoryFilter); err == nil {
			catID = &id
		}
	}
	filter := app.TransactionListFilter{
		From:       &from,
		To:         &to,
		Kind:       kind,
		CategoryID: catID,
		Limit:      100,
		Offset:     0,
	}
	transactions, err := h.TxSvc.List(r.Context(), userID, filter)
	if err != nil {
		RespondError(w, r, err, h.Log)
		return
	}
	token := CSRFTokenFromContext(r.Context())
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = templates.TransactionsListContent(transactions, token).Render(r.Context(), w)
}

func (h *TransactionHandlers) New(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		RespondError(w, r, domain.ErrUnauthorized, h.Log)
		return
	}
	categories, err := h.CatSvc.ListByUser(r.Context(), userID, nil)
	if err != nil {
		RespondError(w, r, err, h.Log)
		return
	}
	token := CSRFTokenFromContext(r.Context())
	occurredOn := time.Now().UTC().Format("2006-01-02")
	_ = templates.TransactionForm(token, categories, occurredOn, "expense", "", "USD", uuid.Nil, "", "", "/transactions", "", "").Render(r.Context(), w)
}

func (h *TransactionHandlers) Edit(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		RespondError(w, r, domain.ErrUnauthorized, h.Log)
		return
	}
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		RespondError(w, r, domain.ErrInvalid, h.Log)
		return
	}
	tx, err := h.TxSvc.GetByID(r.Context(), userID, id)
	if err != nil {
		RespondError(w, r, err, h.Log)
		return
	}
	categories, err := h.CatSvc.ListByUser(r.Context(), userID, nil)
	if err != nil {
		RespondError(w, r, err, h.Log)
		return
	}
	token := CSRFTokenFromContext(r.Context())
	occurredOn := tx.OccurredOn.Format("2006-01-02")
	amountCents := strconv.FormatInt(tx.AmountCents, 10)
	_ = templates.TransactionForm(token, categories, occurredOn, string(tx.Kind), amountCents, tx.Currency, tx.CategoryID, tx.Merchant, tx.Note, "/transactions", "/transactions/"+id.String(), id.String()).Render(r.Context(), w)
}

func (h *TransactionHandlers) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		RespondError(w, r, domain.ErrUnauthorized, h.Log)
		return
	}
	if err := r.ParseForm(); err != nil {
		RespondError(w, r, domain.ErrInvalid, h.Log)
		return
	}
	occurredOnStr := r.FormValue("occurred_on")
	kindStr := r.FormValue("kind")
	amountStr := r.FormValue("amount_cents")
	currency := r.FormValue("currency")
	categoryIDStr := r.FormValue("category_id")
	merchant := r.FormValue("merchant")
	note := r.FormValue("note")
	if occurredOnStr == "" || kindStr == "" || amountStr == "" || currency == "" || categoryIDStr == "" {
		RespondError(w, r, domain.ValidationError{Field: "form", Message: "required fields missing"}, h.Log)
		return
	}
	occurredOn, err := time.Parse("2006-01-02", occurredOnStr)
	if err != nil {
		RespondError(w, r, domain.ValidationError{Field: "occurred_on", Message: "invalid date"}, h.Log)
		return
	}
	amountCents, err := strconv.ParseInt(amountStr, 10, 64)
	if err != nil || amountCents <= 0 {
		RespondError(w, r, domain.ValidationError{Field: "amount_cents", Message: "must be positive"}, h.Log)
		return
	}
	categoryID, err := uuid.Parse(categoryIDStr)
	if err != nil {
		RespondError(w, r, domain.ValidationError{Field: "category_id", Message: "invalid"}, h.Log)
		return
	}
	kind := domain.Kind(kindStr)
	if !kind.Valid() {
		kind = domain.KindExpense
	}
	_, err = h.TxSvc.Create(r.Context(), userID, app.CreateTransactionCmd{
		OccurredOn:  occurredOn,
		Kind:        kind,
		AmountCents: amountCents,
		Currency:    currency,
		CategoryID:  categoryID,
		Merchant:    merchant,
		Note:        note,
	})
	if err != nil {
		RespondError(w, r, err, h.Log)
		return
	}
	now := time.Now().UTC()
	year, month := now.Year(), int(now.Month())
	from := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	to := from.AddDate(0, 1, 0).Add(-time.Nanosecond)
	filter := app.TransactionListFilter{From: &from, To: &to, Limit: 100, Offset: 0}
	transactions, err := h.TxSvc.List(r.Context(), userID, filter)
	if err != nil {
		RespondError(w, r, err, h.Log)
		return
	}
	token := CSRFTokenFromContext(r.Context())
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = templates.TransactionsListContent(transactions, token).Render(r.Context(), w)
}

func (h *TransactionHandlers) Update(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		RespondError(w, r, domain.ErrUnauthorized, h.Log)
		return
	}
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		RespondError(w, r, domain.ErrInvalid, h.Log)
		return
	}
	if err := r.ParseForm(); err != nil {
		RespondError(w, r, domain.ErrInvalid, h.Log)
		return
	}
	occurredOnStr := r.FormValue("occurred_on")
	kindStr := r.FormValue("kind")
	amountStr := r.FormValue("amount_cents")
	currency := r.FormValue("currency")
	categoryIDStr := r.FormValue("category_id")
	merchant := r.FormValue("merchant")
	note := r.FormValue("note")
	if occurredOnStr == "" || kindStr == "" || amountStr == "" || currency == "" || categoryIDStr == "" {
		RespondError(w, r, domain.ValidationError{Field: "form", Message: "required fields missing"}, h.Log)
		return
	}
	occurredOn, err := time.Parse("2006-01-02", occurredOnStr)
	if err != nil {
		RespondError(w, r, domain.ValidationError{Field: "occurred_on", Message: "invalid date"}, h.Log)
		return
	}
	amountCents, err := strconv.ParseInt(amountStr, 10, 64)
	if err != nil || amountCents <= 0 {
		RespondError(w, r, domain.ValidationError{Field: "amount_cents", Message: "must be positive"}, h.Log)
		return
	}
	categoryID, err := uuid.Parse(categoryIDStr)
	if err != nil {
		RespondError(w, r, domain.ValidationError{Field: "category_id", Message: "invalid"}, h.Log)
		return
	}
	kind := domain.Kind(kindStr)
	if !kind.Valid() {
		kind = domain.KindExpense
	}
	_, err = h.TxSvc.Update(r.Context(), userID, id, app.UpdateTransactionCmd{
		OccurredOn:  occurredOn,
		Kind:        kind,
		AmountCents: amountCents,
		Currency:    currency,
		CategoryID:  categoryID,
		Merchant:    merchant,
		Note:        note,
	})
	if err != nil {
		RespondError(w, r, err, h.Log)
		return
	}
	now := time.Now().UTC()
	year, month := now.Year(), int(now.Month())
	from := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	to := from.AddDate(0, 1, 0).Add(-time.Nanosecond)
	filter := app.TransactionListFilter{From: &from, To: &to, Limit: 100, Offset: 0}
	transactions, err := h.TxSvc.List(r.Context(), userID, filter)
	if err != nil {
		RespondError(w, r, err, h.Log)
		return
	}
	token := CSRFTokenFromContext(r.Context())
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = templates.TransactionsListContent(transactions, token).Render(r.Context(), w)
}

func (h *TransactionHandlers) Delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		RespondError(w, r, domain.ErrUnauthorized, h.Log)
		return
	}
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		RespondError(w, r, domain.ErrInvalid, h.Log)
		return
	}
	if err := h.TxSvc.Delete(r.Context(), userID, id); err != nil {
		RespondError(w, r, err, h.Log)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *TransactionHandlers) ListAPI(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		RespondError(w, r, domain.ErrUnauthorized, h.Log)
		return
	}
	f := app.TransactionListFilter{}
	if v := r.URL.Query().Get("category_id"); v != "" {
		if id, err := uuid.Parse(v); err == nil {
			f.CategoryID = &id
		}
	}
	if v := r.URL.Query().Get("kind"); v != "" {
		k := domain.Kind(v)
		if k.Valid() {
			f.Kind = &k
		}
	}
	if v := r.URL.Query().Get("from"); v != "" {
		if t, err := time.Parse("2006-01-02", v); err == nil {
			f.From = &t
		}
	}
	if v := r.URL.Query().Get("to"); v != "" {
		if t, err := time.Parse("2006-01-02", v); err == nil {
			f.To = &t
		}
	}
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			f.Limit = n
		}
	}
	if v := r.URL.Query().Get("offset"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			f.Offset = n
		}
	}
	list, err := h.TxSvc.List(r.Context(), userID, f)
	if err != nil {
		RespondError(w, r, err, h.Log)
		return
	}
	WriteJSON(w, http.StatusOK, list, nil)
}

func (h *TransactionHandlers) CreateAPI(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		RespondError(w, r, domain.ErrUnauthorized, h.Log)
		return
	}
	var body struct {
		OccurredOn  string       `json:"occurred_on"`
		Kind        domain.Kind  `json:"kind"`
		AmountCents int64        `json:"amount_cents"`
		Currency    string       `json:"currency"`
		CategoryID  string       `json:"category_id"`
		Merchant    string       `json:"merchant"`
		Note        string       `json:"note"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		RespondError(w, r, domain.ErrInvalid, h.Log)
		return
	}
	occurredOn, err := time.Parse("2006-01-02", body.OccurredOn)
	if err != nil {
		RespondError(w, r, domain.ValidationError{Field: "occurred_on", Message: "invalid date"}, h.Log)
		return
	}
	catID, err := uuid.Parse(body.CategoryID)
	if err != nil {
		RespondError(w, r, domain.ValidationError{Field: "category_id", Message: "invalid"}, h.Log)
		return
	}
	cmd := app.CreateTransactionCmd{
		OccurredOn:  occurredOn,
		Kind:        body.Kind,
		AmountCents: body.AmountCents,
		Currency:    body.Currency,
		CategoryID:  catID,
		Merchant:    body.Merchant,
		Note:        body.Note,
	}
	t, err := h.TxSvc.Create(r.Context(), userID, cmd)
	if err != nil {
		RespondError(w, r, err, h.Log)
		return
	}
	WriteJSON(w, http.StatusCreated, t, nil)
}

func (h *TransactionHandlers) GetAPI(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		RespondError(w, r, domain.ErrUnauthorized, h.Log)
		return
	}
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		RespondError(w, r, domain.ErrInvalid, h.Log)
		return
	}
	t, err := h.TxSvc.GetByID(r.Context(), userID, id)
	if err != nil {
		RespondError(w, r, err, h.Log)
		return
	}
	WriteJSON(w, http.StatusOK, t, nil)
}

func (h *TransactionHandlers) UpdateAPI(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		RespondError(w, r, domain.ErrUnauthorized, h.Log)
		return
	}
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		RespondError(w, r, domain.ErrInvalid, h.Log)
		return
	}
	var body struct {
		OccurredOn  string      `json:"occurred_on"`
		Kind        domain.Kind `json:"kind"`
		AmountCents int64       `json:"amount_cents"`
		Currency    string      `json:"currency"`
		CategoryID  string      `json:"category_id"`
		Merchant    string      `json:"merchant"`
		Note        string      `json:"note"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		RespondError(w, r, domain.ErrInvalid, h.Log)
		return
	}
	occurredOn, err := time.Parse("2006-01-02", body.OccurredOn)
	if err != nil {
		RespondError(w, r, domain.ValidationError{Field: "occurred_on", Message: "invalid date"}, h.Log)
		return
	}
	catID, err := uuid.Parse(body.CategoryID)
	if err != nil {
		RespondError(w, r, domain.ValidationError{Field: "category_id", Message: "invalid"}, h.Log)
		return
	}
	cmd := app.UpdateTransactionCmd{
		OccurredOn:  occurredOn,
		Kind:        body.Kind,
		AmountCents: body.AmountCents,
		Currency:    body.Currency,
		CategoryID:  catID,
		Merchant:    body.Merchant,
		Note:        body.Note,
	}
	t, err := h.TxSvc.Update(r.Context(), userID, id, cmd)
	if err != nil {
		RespondError(w, r, err, h.Log)
		return
	}
	WriteJSON(w, http.StatusOK, t, nil)
}

func (h *TransactionHandlers) DeleteAPI(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		RespondError(w, r, domain.ErrUnauthorized, h.Log)
		return
	}
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		RespondError(w, r, domain.ErrInvalid, h.Log)
		return
	}
	if err := h.TxSvc.Delete(r.Context(), userID, id); err != nil {
		RespondError(w, r, err, h.Log)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *TransactionHandlers) MonthlySummary(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		RespondError(w, r, domain.ErrUnauthorized, h.Log)
		return
	}
	yearStr := r.URL.Query().Get("year")
	monthStr := r.URL.Query().Get("month")
	if yearStr == "" || monthStr == "" {
		RespondError(w, r, domain.ValidationError{Field: "query", Message: "year and month required"}, h.Log)
		return
	}
	year, err := strconv.Atoi(yearStr)
	if err != nil || year < 2000 || year > 2100 {
		RespondError(w, r, domain.ValidationError{Field: "year", Message: "invalid"}, h.Log)
		return
	}
	month, err := strconv.Atoi(monthStr)
	if err != nil || month < 1 || month > 12 {
		RespondError(w, r, domain.ValidationError{Field: "month", Message: "invalid"}, h.Log)
		return
	}
	sum, err := h.TxSvc.MonthlySummary(r.Context(), userID, year, month)
	if err != nil {
		RespondError(w, r, err, h.Log)
		return
	}
	WriteJSON(w, http.StatusOK, sum, nil)
}
