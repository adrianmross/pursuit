package spec

import (
	"encoding/json"

	"github.com/adrianmross/appkit/account"
	"github.com/adrianmross/oauthlite"
)

// The OAuth server's, passkeys' and account routes' bodies, which appkit's account package answers with.
type (
	DeviceAuthorization oauthlite.DeviceAuthorization
	OAuthToken          oauthlite.Token
	AuthorizeInput      oauthlite.AuthorizeInput
	AuthorizeRequest    oauthlite.AuthorizeRequest
	DeviceRequest       oauthlite.DeviceRequest
	ClientRegistration  account.ClientRegistration
	ClientInfo          account.ClientInfo
	PasskeyView         account.Passkey
	MePatch             account.MePatch
	TokenInput          account.TokenInput
)

// Bodies the handlers in internal/httpapi declare inline. They mirror those
// anonymous structs and maps field for field; keep them in step.

type BatchInput struct {
	Requests    []BatchRequest `json:"requests"`
	StopOnError bool           `json:"stop_on_error"`
}

type BatchRequest struct {
	Method         string          `json:"method"`
	Path           string          `json:"path"`
	Body           json.RawMessage `json:"body"`
	IdempotencyKey string          `json:"idempotency_key"`
}

type BatchOutput struct {
	Results []BatchResponse `json:"results"`
	Failed  int             `json:"failed"`
}

type BatchResponse struct {
	Status int             `json:"status"`
	Body   json.RawMessage `json:"body,omitempty"`
}

type UploadInput struct {
	Kind        string `json:"kind"`
	Filename    string `json:"filename"`
	ContentType string `json:"content_type"`
	Body        string `json:"body"`
}

type ImportPosting struct {
	ID          string `json:"id"`
	Company     string `json:"company"`
	Title       string `json:"title"`
	Role        string `json:"role"`
	Location    string `json:"location"`
	Salary      string `json:"salary"`
	Fit         string `json:"fit"`
	Status      string `json:"status"`
	URL         string `json:"url"`
	PostingURL  string `json:"posting_url"`
	Notes       string `json:"notes"`
	NextStep    string `json:"next_step"`
	AppliedDate string `json:"applied_date"`
}

type SessionInput struct {
	Token string `json:"token"`
}

type DemoSession struct {
	Token  string `json:"token"`
	UserID string `json:"user_id"`
}

type Providers struct {
	TenantMode      string     `json:"tenant_mode"`
	Providers       []Provider `json:"providers"`
	AllowTokenLogin bool       `json:"allow_token_login"`
	DemoAvailable   bool       `json:"demo_available"`
	SignupsOpen     bool       `json:"signups_open"`
	Passkeys        bool       `json:"passkeys"`
}

type DeviceDecision struct {
	UserCode string `json:"user_code"`
	Approve  bool   `json:"approve"`
}

type Redirect struct {
	RedirectTo string `json:"redirect_to"`
}

type Status struct {
	Status string `json:"status"`
}

type VersionInfo struct {
	Version        string `json:"version"`
	FaviconService string `json:"favicon_service"`
}

type PasskeyInput struct {
	Name       string          `json:"name"`
	Credential json.RawMessage `json:"credential"`
}

// WebAuthnOptions is the {publicKey} options object, passed through to the browser.
type WebAuthnOptions struct {
	PublicKey json.RawMessage `json:"publicKey"`
}

type VersionInput struct {
	Version int `json:"version"`
}

// Revoked answers a token revocation.
type Revoked struct {
	Revoked bool `json:"revoked"`
}

// Provider is one way to sign in.
type Provider struct {
	Name  string `json:"name"`
	Label string `json:"label"`
}
