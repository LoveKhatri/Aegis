package auth

import (
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/LoveKhatri/aegis/internal/services/postgres"
)

const (
	NumRandomDigits = 3 // Can be modified as needed
)

func GenerateUserName(email string) string {
	baseUsername := strings.Split(email, "@")[0]

	// First try without numbers
	if !postgres.IsUserNameTaken(baseUsername) {
		return baseUsername
	}

	// Add random numbers until we find an available username
	rand.New(rand.NewSource(time.Now().UnixNano()))
	maxAttempts := 3 // Prevent infinite loop

	for i := 0; i < maxAttempts; i++ {
		randomNum := rand.Intn(pow10(NumRandomDigits))
		newUsername := fmt.Sprintf("%s%0*d", baseUsername, NumRandomDigits, randomNum)

		if !postgres.IsUserNameTaken(newUsername) {
			return newUsername
		}
	}

	// Fallback: use timestamp if all attempts fail
	return fmt.Sprintf("%s%d", baseUsername, time.Now().UnixNano())
}

func pow10(n int) int {
	result := 1
	for range n {
		result *= 10
	}
	return result
}
