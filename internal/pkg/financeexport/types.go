package financeexport

import (
	"io"

	rep "github.com/icowan/cardbill/internal/repository/financeexport"
)

const (
	ScopeProfile = rep.ScopeProfile
	ScopeBook    = rep.ScopeBook

	StatusPreparing = rep.StatusPreparing
	StatusReady     = rep.StatusReady
	StatusFailed    = rep.StatusFailed
	StatusExpired   = rep.StatusExpired
)

type CreateRequest struct {
	Scope  string `json:"scope"`
	BookID string `json:"bookId,omitempty"`
}

type CreateResponse struct {
	ExportID  string `json:"exportId"`
	Status    string `json:"status"`
	ExpiresAt string `json:"expiresAt"`
}

type DownloadTokenResponse struct {
	Token string `json:"token"`
}

type StatusResponse struct {
	ExportID       string `json:"exportId"`
	Scope          string `json:"scope"`
	Status         string `json:"status"`
	ExpiresAt      string `json:"expiresAt"`
	ReadyAt        string `json:"readyAt,omitempty"`
	FailureMessage string `json:"failureMessage,omitempty"`
}

type DownloadArchive struct {
	Reader   io.ReadCloser
	FileName string
}
