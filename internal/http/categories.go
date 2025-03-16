package http

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"go-finance-htmx/internal/app"
	"go-finance-htmx/internal/domain"
	"go-finance-htmx/internal/http/templates"
)

type CategoryHandlers struct {
	CatSvc *app.CategoryService
	Log    *slog.Logger
}

func (h *CategoryHandlers) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}
	categories, err := h.CatSvc.ListByUser(r.Context(), userID, nil)
	if err != nil {
		RespondError(w, r, err, h.Log)
		return
	}
	token := CSRFTokenFromContext(r.Context())
	isHX := r.Header.Get("HX-Request") != ""
	if isHX {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = templates.CategoriesTable(categories, token).Render(r.Context(), w)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = templates.BaseLayout("Categories", token, templates.CategoriesList(categories, token)).Render(r.Context(), w)
}

func (h *CategoryHandlers) New(w http.ResponseWriter, r *http.Request) {
	_, ok := UserIDFromContext(r.Context())
	if !ok {
		RespondError(w, r, domain.ErrUnauthorized, h.Log)
		return
	}
	token := CSRFTokenFromContext(r.Context())
	_ = templates.CategoryForm(token, "", "expense", "/categories", "", "").Render(r.Context(), w)
}

func (h *CategoryHandlers) Edit(w http.ResponseWriter, r *http.Request) {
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
	cat, err := h.CatSvc.GetByID(r.Context(), userID, id)
	if err != nil {
		RespondError(w, r, err, h.Log)
		return
	}
	token := CSRFTokenFromContext(r.Context())
	_ = templates.CategoryForm(token, cat.Name, string(cat.Kind), "/categories", "/categories/"+id.String(), id.String()).Render(r.Context(), w)
}

func (h *CategoryHandlers) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		RespondError(w, r, domain.ErrUnauthorized, h.Log)
		return
	}
	if err := r.ParseForm(); err != nil {
		RespondError(w, r, domain.ErrInvalid, h.Log)
		return
	}
	name := r.FormValue("name")
	kindStr := r.FormValue("kind")
	if name == "" || kindStr == "" {
		RespondError(w, r, domain.ValidationError{Field: "name", Message: "required"}, h.Log)
		return
	}
	kind := domain.Kind(kindStr)
	if !kind.Valid() {
		kind = domain.KindExpense
	}
	_, err := h.CatSvc.Create(r.Context(), userID, app.CreateCategoryCmd{Name: name, Kind: kind})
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
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = templates.CategoriesListContent(categories, token).Render(r.Context(), w)
}

func (h *CategoryHandlers) Update(w http.ResponseWriter, r *http.Request) {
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
	name := r.FormValue("name")
	kindStr := r.FormValue("kind")
	if name == "" || kindStr == "" {
		RespondError(w, r, domain.ValidationError{Field: "name", Message: "required"}, h.Log)
		return
	}
	kind := domain.Kind(kindStr)
	if !kind.Valid() {
		kind = domain.KindExpense
	}
	_, err = h.CatSvc.Update(r.Context(), userID, id, app.UpdateCategoryCmd{Name: name, Kind: kind})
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
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = templates.CategoriesListContent(categories, token).Render(r.Context(), w)
}

func (h *CategoryHandlers) Delete(w http.ResponseWriter, r *http.Request) {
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
	if err := h.CatSvc.Delete(r.Context(), userID, id); err != nil {
		RespondError(w, r, err, h.Log)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *CategoryHandlers) ListAPI(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		RespondError(w, r, domain.ErrUnauthorized, h.Log)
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
		RespondError(w, r, err, h.Log)
		return
	}
	WriteJSON(w, http.StatusOK, list, nil)
}

func (h *CategoryHandlers) CreateAPI(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		RespondError(w, r, domain.ErrUnauthorized, h.Log)
		return
	}
	var body struct {
		Name string      `json:"name"`
		Kind domain.Kind `json:"kind"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		RespondError(w, r, domain.ErrInvalid, h.Log)
		return
	}
	c, err := h.CatSvc.Create(r.Context(), userID, app.CreateCategoryCmd{Name: body.Name, Kind: body.Kind})
	if err != nil {
		RespondError(w, r, err, h.Log)
		return
	}
	WriteJSON(w, http.StatusCreated, c, nil)
}

func (h *CategoryHandlers) GetAPI(w http.ResponseWriter, r *http.Request) {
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
	c, err := h.CatSvc.GetByID(r.Context(), userID, id)
	if err != nil {
		RespondError(w, r, err, h.Log)
		return
	}
	WriteJSON(w, http.StatusOK, c, nil)
}

func (h *CategoryHandlers) UpdateAPI(w http.ResponseWriter, r *http.Request) {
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
		Name       string      `json:"name"`
		Kind       domain.Kind `json:"kind"`
		IsArchived bool        `json:"is_archived"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		RespondError(w, r, domain.ErrInvalid, h.Log)
		return
	}
	c, err := h.CatSvc.Update(r.Context(), userID, id, app.UpdateCategoryCmd{
		Name: body.Name, Kind: body.Kind, IsArchived: body.IsArchived,
	})
	if err != nil {
		RespondError(w, r, err, h.Log)
		return
	}
	WriteJSON(w, http.StatusOK, c, nil)
}

func (h *CategoryHandlers) DeleteAPI(w http.ResponseWriter, r *http.Request) {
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
	if err := h.CatSvc.Delete(r.Context(), userID, id); err != nil {
		RespondError(w, r, err, h.Log)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
