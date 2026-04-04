package api

import (
	"golang.org/x/crypto/bcrypt"
)

func createHashedUsers() map[string]string {
	users := map[string]string{
		"user0": "dummypassword0",
		"user1": "dummypassword1",
		"user2": "dummypassword2",
	}

	hashedUsers := make(map[string]string)
	for username, password := range users {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			panic(err)
			return nil
		}
		hashedUsers[username] = string(hashedPassword)
	}
	return hashedUsers
}
