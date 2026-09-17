package auth

import (
	"crypto/rand"
	"math/big"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type Session struct {
	LoggedInAt int64 `json:"loggedInAt"`
}

var (
	passwordHash string
	sessions     = make(map[string]Session)
	mutex        = sync.RWMutex{}
)

func Authenticate(password string) string {
	err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(password))
	if err != nil {
		return ""
	}
	mutex.Lock()
	defer mutex.Unlock()
	now := time.Now().Unix()

	sessionId := rand.Text()
	sessions[sessionId] = Session{LoggedInAt: now}

	return sessionId
}

func CheckSession(sessionId string) bool {
	mutex.RLock()
	defer mutex.RUnlock()
	_, exists := sessions[sessionId]
	return exists
}

func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

func GeneratePassword() string {
	return RandStringRunes(12)
}

func SetPassword(hash string) {
	passwordHash = hash
}

var letterRunes = []rune("1234567890abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ_$&*")

func RandStringRunes(n int) string {
	b := make([]rune, n)
	for i := range b {
		r, err := rand.Int(rand.Reader, big.NewInt(int64(len(letterRunes))))
		if err != nil {
			panic(err)
		}
		b[i] = letterRunes[r.Int64()]
	}
	return string(b)
}
