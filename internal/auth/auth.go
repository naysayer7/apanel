package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"math/big"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"
)

const SessionMaxAge = 30 * 24 * 60 * 60 // seconds

type Session struct {
	LoggedInAt int64 `json:"loggedInAt"`
}

var (
	passwordHash string
	// One-time login token of session mode, empty once used
	loginToken string
	sessions   = make(map[string]Session)
	mutex      = sync.RWMutex{}
)

func Authenticate(password string) string {
	mutex.RLock()
	hash := passwordHash
	mutex.RUnlock()
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	if err != nil {
		return ""
	}
	mutex.Lock()
	defer mutex.Unlock()
	// The password may have changed during the bcrypt comparison.
	if hash != passwordHash {
		return ""
	}
	return newSession()
}

// SetLoginToken sets a token that logs in once, for session mode where there is no password.
func SetLoginToken(token string) {
	mutex.Lock()
	defer mutex.Unlock()
	loginToken = token
}

// AuthenticateToken exchanges the login token for a session ID. It works only once,
// and returns "" for a wrong or already used token.
func AuthenticateToken(token string) string {
	mutex.Lock()
	defer mutex.Unlock()
	if loginToken == "" || subtle.ConstantTimeCompare([]byte(token), []byte(loginToken)) != 1 {
		return ""
	}
	loginToken = ""

	return newSession()
}

// newSession is called with mutex held. Sweep abandoned sessions on login.
func newSession() string {
	now := time.Now().Unix()
	for id, session := range sessions {
		if now-session.LoggedInAt >= SessionMaxAge {
			delete(sessions, id)
		}
	}
	sessionId := rand.Text()
	sessions[sessionId] = Session{LoggedInAt: now}
	return sessionId
}

func CheckSession(sessionId string) bool {
	mutex.RLock()
	defer mutex.RUnlock()
	session, exists := sessions[sessionId]
	return exists && time.Now().Unix()-session.LoggedInAt < SessionMaxAge
}

func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

func GeneratePassword() string {
	return RandStringRunes(12)
}

func SetPassword(hash string) {
	mutex.Lock()
	defer mutex.Unlock()
	passwordHash = hash
	clear(sessions)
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
