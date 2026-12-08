package commands

type RegisterUserCommand struct {
	Identifier string // Email or phone
	Password   string
	Name       string
}
