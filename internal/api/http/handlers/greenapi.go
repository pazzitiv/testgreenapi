package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"testProjectGreenAPI/internal/api"
	"testProjectGreenAPI/internal/api/http/view"
	"testProjectGreenAPI/internal/usecase"
)

func NewGreenAPIHandlers(
	instances map[string]string,
	usecases api.GreenAPIUsecases,
	presenter Presenter,
) *greenApiHandlers {
	return &greenApiHandlers{
		instances: instances,
		usecases:  usecases,
		presenter: presenter,
	}
}

type greenApiHandlers struct {
	instances map[string]string
	usecases  api.GreenAPIUsecases
	presenter Presenter

	handler
}

func (h *greenApiHandlers) GetSettings(w http.ResponseWriter, r *http.Request) {
	h.CORS(w, r)

	ctx, ctxCancel := context.WithTimeout(r.Context(), RequestTimeout)
	defer ctxCancel()

	// Опускаем ключ за ненадобностью.
	id, _, ok := h.checkAuth(w, r)
	if !ok {
		return
	}

	settings, err := h.usecases.GetSettings(ctx, id)
	if err != nil {
		if errors.Is(err, usecase.ErrInvalidRequest) {
			w.WriteHeader(http.StatusBadRequest)
		} else {
			w.WriteHeader(http.StatusInternalServerError)
		}
		res, _ := h.presenter.Err(err)
		w.Write(res)
		return
	}

	// Опускаем презентер данных ответа для упрощения.
	res, err := h.presenter.Ok(settings)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		errRes, _ := h.presenter.Err(err)
		w.Write(errRes)
		return
	}
	w.WriteHeader(http.StatusOK)
	w.Write(res)
}

func (h *greenApiHandlers) GetStateInstance(w http.ResponseWriter, r *http.Request) {
	h.CORS(w, r)

	_, _, ok := h.checkAuth(w, r)
	if !ok {
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (h *greenApiHandlers) SendMessage(w http.ResponseWriter, r *http.Request) {
	h.CORS(w, r)

	_, _, ok := h.checkAuth(w, r)
	if !ok {
		return
	}

	b, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		res, _ := h.presenter.Err(err)
		w.Write(res)
		return
	}
	defer r.Body.Close()
	var (
		data view.Message
	)
	err = json.Unmarshal(b, &data)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		res, _ := h.presenter.Err(err)
		w.Write(res)
		return
	}

	res, _ := h.presenter.Ok(&view.Message{Message: "recieved: " + data.Message})
	w.WriteHeader(http.StatusOK)
	w.Write(res)
}

func (h *greenApiHandlers) SendFileByURL(w http.ResponseWriter, r *http.Request) {
	h.CORS(w, r)

	w.WriteHeader(http.StatusMethodNotAllowed)
	res, _ := h.presenter.Err(errors.New("method not implemented"))
	w.Write(res)
}

func (h *greenApiHandlers) checkAuth(w http.ResponseWriter, r *http.Request) (id, key string, ok bool) {
	id, key, ok = r.BasicAuth()
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		// Опускаем ошибку за ненадобностью.
		_, _ = w.Write([]byte(http.StatusText(http.StatusUnauthorized)))
		return "", "", false
	}
	if k, ok := h.instances[id]; !ok || k != key {
		w.WriteHeader(http.StatusForbidden)
		// Опускаем ошибку за ненадобностью.
		_, _ = w.Write([]byte(http.StatusText(http.StatusForbidden)))
		return "", "", false
	}
	return
}
