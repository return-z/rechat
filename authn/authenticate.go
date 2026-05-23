package authn

import (
	"errors"
	"strings"
)

func ValidateUsername(username string) error {
	username = strings.TrimSpace(username)
	if username == "" {
		return errors.New("please enter a valid name")
	}
	if len(username) > 20 {
		return errors.New("name must be 20 characters or fewer")
	}
	return nil
}
