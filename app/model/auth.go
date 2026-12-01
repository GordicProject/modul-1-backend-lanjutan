package model

// RegisterRequest: bentuk masukan untuk POST /auth/register.
// TIDAK ADA field Role di sini — role ditentukan server (cegah mass
// assignment). Seseorang yang menambah "role":"admin" di request akan
// diabaikan; register selalu menyimpan role "user".
type RegisterRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

// LoginRequest: bentuk masukan untuk POST /auth/login.
type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// RefreshRequest: bentuk masukan untuk POST /auth/refresh dan /auth/logout.
type RefreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

// TokenPair: respons login & refresh. AccessToken adalah JWT berumur
// pendek (15 menit); RefreshToken adalah string acak 32 byte yang disimpan
// dalam bentuk hash di database.
type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"` // detik, berlaku untuk access token
}

// AuthUser: identitas yang dibawa access token (minimal, tanpa password).
// Ini yang disimpan di Locals oleh middleware.RequireAuth dan dibaca oleh
// handler lewat helper.CurrentUser.
type AuthUser struct {
	UserID   int    `json:"user_id"`
	Username string `json:"username"`
	Role     string `json:"role"`
}

// UpdateRoleRequest: bentuk masukan untuk PUT /admin/users/:id/role.
// Field Role adalah satu-satunya yang dipakai; tag json mengunci nama
// kuncinya agar typo klien ("rolee" mis.) terdeteksi sebagai 400.
type UpdateRoleRequest struct {
	Role string `json:"role"`
}

// SetActiveRequest: bentuk masukan untuk PUT /admin/users/:id/active.
type SetActiveRequest struct {
	IsActive *bool `json:"isActive"`
}

// ChangePasswordRequest: bentuk masukan untuk POST /auth/change-password.
// OldPassword diperiksa terhadap hash di database; NewPassword wajib
// memenuhi aturan kekuatan yang sama dengan register.
type ChangePasswordRequest struct {
	OldPassword string `json:"old_password"`
	NewPassword string `json:"new_password"`
}
