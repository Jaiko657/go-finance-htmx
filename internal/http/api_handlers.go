package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"go-finance-htmx/internal/app"
	"go-finance-htmx/internal/domain"
)

type APIHandlers struct {
	TxSvc  *app.TransactionService
	CatSvc *app.CategoryService
}

func apiErrorStatus(err error) int {
	var ve domain.ValidationError
	if errors.As(err, &ve) {
		return http.StatusBadRequest
	}
	if errors.Is(err, domain.ErrNotFound) {
		return http.StatusNotFound
	}
	if errors.Is(err, domain.ErrConflict) {
		return http.StatusConflict
	}
	return http.StatusInternalServerError
}

func (h *APIHandlers) ListCategories(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		WriteErr(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	kindStr := r.URL.Query().Get("kind")
	var kind *domain.Kind
	if kindStr != "" {
		k := domain.Kind(kindStr)
		if k.Valid() {
			kind = &k
		}
	}
	list, err := h.CatSvc.ListByUser(r.Context(), userID, kind)
	if err != nil {
		WriteErr(w, apiErrorStatus(err), err.Error())
		return
	}
	WriteJSON(w, http.StatusOK, list, nil)
}

func (h *APIHandlers) CreateCategory(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		WriteErr(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var body struct {
		Name string       `json:"name"`
		Kind domain.Kind  `json:"kind"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		WriteErr(w, http.StatusBadRequest, "invalid json")
		return
	}
	c, err := h.CatSvc.Create(r.Context(), userID, app.CreateCategoryCmd{Name: body.Name, Kind: body.Kind})
	if err != nil {
		WriteErr(w, apiErrorStatus(err), err.Error())
		return
	}
	WriteJSON(w, http.StatusCreated, c, nil)
}

func (h *APIHandlers) GetCategory(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		WriteErr(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		WriteErr(w, http.StatusBadRequest, "invalid id")
		return
	}
	c, err := h.CatSvc.GetByID(r.Context(), userID, id)
	if err != nil {
		WriteErr(w, apiErrorStatus(err), err.Error())
		return
	}
	WriteJSON(w, http.StatusOK, c, nil)
}

func (h *APIHandlers) UpdateCategory(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		WriteErr(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		WriteErr(w, http.StatusBadRequest, "invalid id")
		return
	}
	var body struct {
		Name       string      `json:"name"`
		Kind       domain.Kind `json:"kind"`
		IsArchived bool        `json:"is_archived"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		WriteErr(w, http.StatusBadRequest, "invalid json")
		return
	}
	c, err := h.CatSvc.Update(r.Context(), userID, id, app.UpdateCategoryCmd{
		Name: body.Name, Kind: body.Kind, IsArchived: body.IsArchived,
	})
	if err != nil {
		WriteErr(w, apiErrorStatus(err), err.Error())
		return
	}
	WriteJSON(w, http.StatusOK, c, nil)
}

func (h *APIHandlers) DeleteCategory(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		WriteErr(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		WriteErr(w, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.CatSvc.Delete(r.Context(), userID, id); err != nil {
		WriteErr(w, apiErrorStatus(err), err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *APIHandlers) ListTransactions(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		WriteErr(w, http.StatusUnauthorized, "unauthorized")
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
		WriteErr(w, apiErrorStatus(err), err.Error())
		return
	}
	WriteJSON(w, http.StatusOK, list, nil)
}

func (h *APIHandlers) CreateTransaction(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		WriteErr(w, http.StatusUnauthorized, "unauthorized")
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
		WriteErr(w, http.StatusBadRequest, "invalid json")
		return
	}
	occurredOn, err := time.Parse("2006-01-02", body.OccurredOn)
	if err != nil {
		WriteErr(w, http.StatusBadRequest, "invalid occurred_on")
		return
	}
	catID, err := uuid.Parse(body.CategoryID)
	if err != nil {
		WriteErr(w, http.StatusBadRequest, "invalid category_id")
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
		WriteErr(w, apiErrorStatus(err), err.Error())
		return
	}
	WriteJSON(w, http.StatusCreated, t, nil)
}

func (h *APIHandlers) GetTransaction(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		WriteErr(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		WriteErr(w, http.StatusBadRequest, "invalid id")
		return
	}
	t, err := h.TxSvc.GetByID(r.Context(), userID, id)
	if err != nil {
		WriteErr(w, apiErrorStatus(err), err.Error())
		return
	}
	WriteJSON(w, http.StatusOK, t, nil)
}

func (h *APIHandlers) UpdateTransaction(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		WriteErr(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		WriteErr(w, http.StatusBadRequest, "invalid id")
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
		WriteErr(w, http.StatusBadRequest, "invalid json")
		return
	}
	occurredOn, err := time.Parse("2006-01-02", body.OccurredOn)
	if err != nil {
		WriteErr(w, http.StatusBadRequest, "invalid occurred_on")
		return
	}
	catID, err := uuid.Parse(body.CategoryID)
	if err != nil {
		WriteErr(w, http.StatusBadRequest, "invalid category_id")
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
		WriteErr(w, apiErrorStatus(err), err.Error())
		return
	}
	WriteJSON(w, http.StatusOK, t, nil)
}

func (h *APIHandlers) DeleteTransaction(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		WriteErr(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		WriteErr(w, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.TxSvc.Delete(r.Context(), userID, id); err != nil {
		WriteErr(w, apiErrorStatus(err), err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *APIHandlers) MonthlySummary(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		WriteErr(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	yearStr := r.URL.Query().Get("year")
	monthStr := r.URL.Query().Get("month")
	if yearStr == "" || monthStr == "" {
		WriteErr(w, http.StatusBadRequest, "year and month required")
		return
	}
	year, err := strconv.Atoi(yearStr)
	if err != nil || year < 2000 || year > 2100 {
		WriteErr(w, http.StatusBadRequest, "invalid year")
		return
	}
	month, err := strconv.Atoi(monthStr)
	if err != nil || month < 1 || month > 12 {
		WriteErr(w, http.StatusBadRequest, "invalid month")
		return
	}
	sum, err := h.TxSvc.MonthlySummary(r.Context(), userID, year, month)
	if err != nil {
		WriteErr(w, apiErrorStatus(err), err.Error())
		return
	}
	WriteJSON(w, http.StatusOK, sum, nil)
}
