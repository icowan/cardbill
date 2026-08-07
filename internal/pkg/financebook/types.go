package financebook

type CreateRequest struct {
	Name string `json:"name"`
	Kind string `json:"kind"`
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
