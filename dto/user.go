package dto

type UserRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email" validate:"email"`
	Password string `json:"password" validate:"min=8"`
	Role     string `json:"role"`
}

type ProfileRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email" validate:"email"`
	Password string `json:"password" validate:"min=8"`
}

type UserQuery struct {
	Page  int
	Limit int
	All   bool
}