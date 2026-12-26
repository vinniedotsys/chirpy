package auth

import "github.com/alexedwards/argon2id"


func HashPassword(password string) (string, error) {
	params:= argon2id.Params{
		Memory: 1048576,
		Iterations: 3,
		Parallelism: 4,
		SaltLength: 16,
		KeyLength: 32,
	}
	hash, err := argon2id.CreateHash(password, &params)
	if err != nil {
		hash = ""
	}
	return hash, err
}

func CheckPasswordHash(password, hash string) (bool, error) {
	check, _, err := argon2id.CheckHash(password, hash)
	if err != nil {
		check =  false
	}
	return check, err
}
