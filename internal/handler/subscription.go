package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"subsAPI/internal/domain"
	"subsAPI/internal/domain/entity"
)

type SubscriptionHandler struct {
	service SubscriptionService
	log     *slog.Logger
}

func NewSubscriptionHandler(service SubscriptionService, log *slog.Logger) *SubscriptionHandler {
	return &SubscriptionHandler{service: service, log: log}
}

func (h *SubscriptionHandler) Routes() chi.Router {
	r := chi.NewRouter()

	r.Post("/", h.CreateHandler)
	r.Get("/", h.List)
	r.Get("/cost", h.TotalCost)
	r.Get("/{id}", h.GetHandler)
	r.Put("/{id}", h.UpdateHandler)
	r.Delete("/{id}", h.DeleteHandler)

	return r
}

// CreateHandler создаёт запись о подписке
// @Summary      Создать подписку
// @Description  Создаёт новую запись о подписке пользователя
// @Tags         subscriptions
// @Accept       json
// @Produce      json
// @Param        request  body      createRequest  true  "Данные подписки"
// @Success      201      {object}  subscriptionResponse
// @Failure      400      {object}  errorResponse
// @Failure      500      {object}  errorResponse
// @Router       /subscriptions [post]
func (h *SubscriptionHandler) CreateHandler(w http.ResponseWriter, r *http.Request) {
	var req createRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid request body"})
		return
	}

	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid user_id"})
		return
	}

	startDate, err := parseDate(req.StartDate)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid start_date, expected MM-YYYY"})
		return
	}

	var expDate *time.Time
	if req.ExpirationDate != nil {
		parsed, err := parseDate(*req.ExpirationDate)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid expiration_date, expected MM-YYYY"})
			return
		}
		expDate = &parsed
	}

	sub := entity.Subscription{
		ServiceName:    req.ServiceName,
		Price:          req.Price,
		UserID:         userID,
		StartDate:      startDate,
		ExpirationDate: expDate,
	}

	created, err := h.service.Create(r.Context(), sub)
	if err != nil {
		h.writeError(w, err)
		return
	}

	h.log.Info("subscription created", "id", created.ID, "user_id", created.UserID)
	writeJSON(w, http.StatusCreated, toResponse(created))
}

// GetHandler возвращает подписку по ID
// @Summary      Получить подписку
// @Description  Возвращает подписку по её ID
// @Tags         subscriptions
// @Produce      json
// @Param        id   path      string  true  "ID подписки"  example("550e8400-e29b-41d4-a716-446655440000")
// @Success      200  {object}  subscriptionResponse
// @Failure      400  {object}  errorResponse
// @Failure      404  {object}  errorResponse
// @Failure      500  {object}  errorResponse
// @Router       /subscriptions/{id} [get]
func (h *SubscriptionHandler) GetHandler(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid id"})
		return
	}

	sub, err := h.service.Get(r.Context(), id)
	if err != nil {
		h.writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, toResponse(sub))
}

// UpdateHandler обновляет подписку
// @Summary      Обновить подписку
// @Description  Обновляет существующую запись о подписке
// @Tags         subscriptions
// @Accept       json
// @Produce      json
// @Param        id       path      string          true  "ID подписки"  example("550e8400-e29b-41d4-a716-446655440000")
// @Param        request  body      updateRequest   true  "Данные подписки"
// @Success      200      {object}  object{status=string}
// @Failure      400      {object}  errorResponse
// @Failure      404      {object}  errorResponse
// @Failure      500      {object}  errorResponse
// @Router       /subscriptions/{id} [put]
func (h *SubscriptionHandler) UpdateHandler(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid id"})
		return
	}

	var req updateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid request body"})
		return
	}

	if req.ServiceName == "" {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "service_name is required"})
		return
	}

	if req.Price <= 0 {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "price must be positive"})
		return
	}

	startDate, err := parseDate(req.StartDate)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid start_date, expected MM-YYYY"})
		return
	}

	var expDate *time.Time
	if req.ExpirationDate != nil {
		parsed, err := parseDate(*req.ExpirationDate)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid expiration_date, expected MM-YYYY"})
			return
		}
		expDate = &parsed
	}

	sub := entity.Subscription{
		ID:             id,
		ServiceName:    req.ServiceName,
		Price:          req.Price,
		StartDate:      startDate,
		ExpirationDate: expDate,
	}

	if err = h.service.Update(r.Context(), sub); err != nil {
		h.writeError(w, err)
		return
	}

	h.log.Info("subscription updated", "id", sub.ID)
	writeJSON(w, http.StatusOK, map[string]string{"status": "updated"})
}

// DeleteHandler удаляет подписку
// @Summary      Удалить подписку
// @Description  Удаляет запись о подписке по ID
// @Tags         subscriptions
// @Param        id   path      string  true  "ID подписки"  example("550e8400-e29b-41d4-a716-446655440000")
// @Success      204
// @Failure      400  {object}  errorResponse
// @Failure      404  {object}  errorResponse
// @Failure      500  {object}  errorResponse
// @Router       /subscriptions/{id} [delete]
func (h *SubscriptionHandler) DeleteHandler(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid id"})
		return
	}

	if err = h.service.Delete(r.Context(), id); err != nil {
		h.writeError(w, err)
		return
	}

	h.log.Info("subscription deleted", "id", id)
	w.WriteHeader(http.StatusNoContent)
}

// List возвращает список подписок
// @Summary      Список подписок
// @Description  Возвращает список подписок с опциональной фильтрацией
// @Tags         subscriptions
// @Produce      json
// @Param        user_id       query     string  false  "ID пользователя"  example("60601fee-2bf1-4721-ae6f-7636e79a0cba")
// @Param        service_name  query     string  false  "Название сервиса"  example("Yandex Plus")
// @Success      200           {array}   subscriptionResponse
// @Failure      400           {object}  errorResponse
// @Failure      500           {object}  errorResponse
// @Router       /subscriptions [get]
func (h *SubscriptionHandler) List(w http.ResponseWriter, r *http.Request) {
	filter := domain.SubscriptionFilter{}

	if uid := r.URL.Query().Get("user_id"); uid != "" {
		parsed, err := uuid.Parse(uid)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid user_id"})
			return
		}
		filter.UserID = &parsed
	}

	if name := r.URL.Query().Get("service_name"); name != "" {
		filter.ServiceName = &name
	}

	subs, err := h.service.List(r.Context(), filter)
	if err != nil {
		h.writeError(w, err)
		return
	}

	resp := make([]subscriptionResponse, len(subs))
	for i, sub := range subs {
		resp[i] = toResponse(sub)
	}

	writeJSON(w, http.StatusOK, resp)
}

// TotalCost подсчитывает суммарную стоимость подписок за период
// @Summary      Суммарная стоимость
// @Description  Подсчитывает сумму стоимостей подписок за выбранный период
// @Tags         subscriptions
// @Produce      json
// @Param        from          query     string  true   "Начало периода (MM-YYYY)"  example("01-2025")
// @Param        to            query     string  true   "Конец периода (MM-YYYY)"   example("12-2025")
// @Param        user_id       query     string  false  "ID пользователя"           example("60601fee-2bf1-4721-ae6f-7636e79a0cba")
// @Param        service_name  query     string  false  "Название сервиса"           example("Yandex Plus")
// @Success      200           {object}  totalCostResponse
// @Failure      400           {object}  errorResponse
// @Failure      500           {object}  errorResponse
// @Router       /subscriptions/cost [get]
func (h *SubscriptionHandler) TotalCost(w http.ResponseWriter, r *http.Request) {
	from, err := parseDate(r.URL.Query().Get("from"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid from, expected MM-YYYY"})
		return
	}

	to, err := parseDate(r.URL.Query().Get("to"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid to, expected MM-YYYY"})
		return
	}

	filter := domain.CostFilter{
		From: from,
		To:   to,
	}

	if uid := r.URL.Query().Get("user_id"); uid != "" {
		parsed, err := uuid.Parse(uid)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid user_id"})
			return
		}
		filter.UserID = &parsed
	}

	if name := r.URL.Query().Get("service_name"); name != "" {
		filter.ServiceName = &name
	}

	total, err := h.service.TotalCost(r.Context(), filter)
	if err != nil {
		h.writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, totalCostResponse{Total: total})
}

func (h *SubscriptionHandler) writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		h.log.Warn("not found", "error", err)
		writeJSON(w, http.StatusNotFound, errorResponse{Error: err.Error()})
	case errors.Is(err, domain.ErrPriceNotPositive),
		errors.Is(err, domain.ErrServiceNameRequired),
		errors.Is(err, domain.ErrInvalidPeriod):
		h.log.Warn("bad request", "error", err)
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
	default:
		h.log.Error("internal error", "error", err)
		writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "internal error"})
	}
}
