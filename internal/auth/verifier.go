// Package auth contains the server-side identity boundary.
package auth

import "context"

type Identity struct {
	UID         string
	Email       string
	GameCreator bool
	// Admin is the custom Firebase claim "admin": it opens the server-side
	// repair interface and nothing else.
	Admin bool
}

type Verifier interface {
	VerifyIDToken(context.Context, string) (Identity, error)
}
