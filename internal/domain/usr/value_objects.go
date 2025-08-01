package usr

import (
	"errors"
	"regexp"
)

func ValidateEmail(e string) error {
	re := regexp.MustCompile(`^[a-zA-Z0-9._%%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

	if !re.MatchString(e) {
		return errors.New("invalid email format")
	}

	return nil
}

func ValidatePassword(pass string) error {
	if len(pass) < 8 {
		return errors.New("password must be at least 8 characters")
	}
	hasUpper := regexp.MustCompile(`[A-Z]`).MatchString(pass)
	hasLower := regexp.MustCompile(`[a-z]`).MatchString(pass)
	hasNumber := regexp.MustCompile(`[0-9]`).MatchString(pass)
	hasSpecial := regexp.MustCompile(`[!@#\$%\^&\*]`).MatchString(pass)

	if !hasUpper || !hasLower || !hasNumber || !hasSpecial {
		return errors.New("password must include upper, lower, number, and special char")
	}
	return nil
}
