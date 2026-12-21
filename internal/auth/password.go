package auth

import "golang.org/x/crypto/bcrypt"

func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hash), err
}

func CheckPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// dummyHash is a valid bcrypt hash of a random value, compared against
// when a login names an unknown email (or an account with no password) so
// the failure path costs the same bcrypt work as a real wrong-password
// attempt and response time doesn't reveal which emails are registered.
var dummyHash = func() string {
	h, err := HashPassword("dummy-" + mustToken()[:32])
	if err != nil {
		panic(err)
	}
	return h
}()

func mustToken() string {
	t, err := newToken()
	if err != nil {
		panic(err)
	}
	return t
}

// CheckPasswordConstantTime verifies password against hash, or against a
// dummy hash when hash is nil, always doing one bcrypt comparison.
func CheckPasswordConstantTime(hash *string, password string) bool {
	if hash == nil {
		CheckPassword(dummyHash, password)
		return false
	}
	return CheckPassword(*hash, password)
}
