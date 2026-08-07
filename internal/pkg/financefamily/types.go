package financefamily

type MemberResponse struct {
	ID        string `json:"id"`
	AccountID string `json:"accountId"`
	Name      string `json:"name"`
	Role      string `json:"role"`
	Status    string `json:"status"`
}

type InvitationResponse struct {
	ID        string `json:"id"`
	BookID    string `json:"bookId"`
	Role      string `json:"role"`
	Token     string `json:"token,omitempty"`
	ExpiresAt string `json:"expiresAt"`
	SharePath string `json:"sharePath,omitempty"`
}

type InvitationPreviewResponse struct {
	BookID    string `json:"bookId"`
	BookName  string `json:"bookName"`
	Role      string `json:"role"`
	ExpiresAt string `json:"expiresAt"`
}

type BookResponse struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	Role     string `json:"role"`
	Timezone string `json:"timezone"`
	Currency string `json:"currency"`
	Version  int64  `json:"version"`
}

type RoleRequest struct {
	Role string `json:"role"`
}

type InvitationRequest struct {
	Role string `json:"role"`
}

type TokenRequest struct {
	Token string `json:"token"`
}
