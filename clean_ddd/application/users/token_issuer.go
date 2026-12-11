package commands

// TokenIssuer creates bearer tokens for authenticated users.
type TokenIssuer interface {
	Issue(userID string) (string, error)
}
