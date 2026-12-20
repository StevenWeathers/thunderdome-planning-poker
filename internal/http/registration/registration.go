// Package registration holds the rules a new account has to meet
package registration

import (
	"context"
	"strings"

	"github.com/go-playground/validator/v10"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

var validate = validator.New()

type Account struct {
	Name  string `json:"name" validate:"required"`
	Email string `json:"email" validate:"required,email"`
}

type Password struct {
	Password1 string `json:"password1" validate:"required,min=6,max=72"`
	Password2 string `json:"password2" validate:"required,min=6,max=72,eqfield=Password1"`
}

// ValidateAccount makes sure user's name, email are valid before creating the account
func ValidateAccount(name string, email string) (userName string, userEmail string, validateErr error) {
	a := Account{
		Name:  name,
		Email: email,
	}
	aErr := validate.Struct(a)
	if aErr != nil {
		return "", "", aErr
	}

	return name, email, nil
}

// ValidateAccountWithPasswords makes sure user's name, email, and password are valid before creating the account
func ValidateAccountWithPasswords(name string, email string, pwd1 string, pwd2 string) (userName string, userEmail string, updatedPassword string, validateErr error) {
	a := Account{
		Name:  name,
		Email: email,
	}
	p := Password{
		Password1: pwd1,
		Password2: pwd2,
	}
	aErr := validate.Struct(a)
	if aErr != nil {
		return "", "", "", aErr
	}
	pErr := validate.Struct(p)
	if pErr != nil {
		return "", "", "", pErr
	}

	return name, email, pwd1, nil
}

// ValidatePassword makes sure user password is valid before updating the password
func ValidatePassword(pwd1 string, pwd2 string) (updatedPassword string, validateErr error) {
	a := Password{
		Password1: pwd1,
		Password2: pwd2,
	}
	err := validate.Struct(a)

	return pwd1, err
}

// Accounts tells whether an address has a Google account
type Accounts interface {
	HasGoogleAccount(ctx context.Context, email string) (bool, error)
}

// GoogleAccountBlocksRegistration reports whether a new account would shadow a Google user's. When magic
// links are required they reach their account by link, which a new account with their email would take over.
func GoogleAccountBlocksRegistration(ctx context.Context, magicLinkRequired bool, accounts Accounts, email string) (bool, error) {
	if !magicLinkRequired {
		return false, nil
	}

	for _, address := range []string{strings.ToLower(email), thunderdome.SanitizeEmail(email)} {
		exists, err := accounts.HasGoogleAccount(ctx, address)
		if err != nil || exists {
			return exists, err
		}
	}

	return false, nil
}
