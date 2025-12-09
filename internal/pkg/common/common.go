package common

type Requester interface {
	GetUserId() uint
	GetEmail() string
}

type CurrentUserKey string

const (
	CurrentUser CurrentUserKey = "current_user"
)
