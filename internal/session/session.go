package session

type Session struct {
	ID       int
	Username string
	RoleID   int
	IsLogin  bool
}

var Current Session
