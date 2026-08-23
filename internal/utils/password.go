package utils

import "golang.org/x/crypto/bcrypt"

// HashPassword hashes the given password using bcrypt and returns the hashed password as a string.
func HashPassword(password string)(string,error) {
	hashedPass,err := bcrypt.GenerateFromPassword([]byte(password),bcrypt.DefaultCost)
	if err != nil {
		return "",err
	}
	return string(hashedPass),err
}

// CompareHashPassword compares a plaintext password with a hashed password and returns true if they match, false otherwise.
func CompareHashPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}