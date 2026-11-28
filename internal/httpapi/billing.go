package httpapi

import (
	"bytes"
	"io"
	"net/http"

	"github.com/pursuit/pursuit/internal/domain"
)

func (s *Server) billingCheckout(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Code string `json:"code"`
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 4096))
	if err == nil && len(bytes.TrimSpace(body)) > 0 {
		err = decode(body, &in)
	}
	if err != nil {
		writeErr(w, err)
		return
	}
	url, err := s.Svc.Checkout(r.Context(), s.Svc.BaseURL(publicBase(r)), in.Code)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 200, map[string]string{"url": url})
}

func (s *Server) billingPortal(w http.ResponseWriter, r *http.Request) {
	url, err := s.Svc.Portal(r.Context(), s.Svc.BaseURL(publicBase(r)))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 200, map[string]string{"url": url})
}

func (s *Server) billingSync(w http.ResponseWriter, r *http.Request) {
	out, err := s.Svc.SyncMyBilling(r.Context())
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 200, out)
}

// stripeWebhook is unauthenticated; the Stripe signature is the credential.
// It syncs before answering rather than in a goroutine: a Vercel function
// can be frozen once the response is written. The sync is two Stripe reads.
func (s *Server) stripeWebhook(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeErr(w, domain.Validation("read body: %s", err.Error()))
		return
	}
	if err := s.Svc.HandleStripeEvent(r.Context(), body, r.Header.Get("Stripe-Signature")); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 200, map[string]bool{"received": true})
}
