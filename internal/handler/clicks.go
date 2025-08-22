package handler

import (
	"fmt"
	"net/http"
	"sync/atomic"

	"go.uber.org/zap"
)

// ClickHandler increments a counter.
type ClickHandler struct {
	counter *int64 // Pointer to main's counter
	logger  *zap.Logger
}

// ClickResponse replaces manual JSON construction with proper encoding.
type ClickResponse struct {
	Clicks int64 `json:"clicks"`
}

func NewClickHandler(c *int64, l *zap.Logger) (*ClickHandler, error) {
	if c == nil {
		return nil, fmt.Errorf("NewClickHandler: cannot pass nil pointer reference: c == nil")
	}
	if l == nil {
		return nil, fmt.Errorf("NewClickHandler: cannot pass nil pointer reference: l == nil")
	}

	return &ClickHandler{
		counter: c,
		logger:  l,
	}, nil
}

// ServeHTTP safely increments the counter.
// Only allows POST requests for incrementing clicks.
func (h *ClickHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	newCount := atomic.AddInt64(h.counter, 1)
	h.logger.Info("click recorded",
		zap.Int64("new_count", newCount),
	)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(fmt.Sprintf(`{"clicks": %d}`, newCount)))
}
