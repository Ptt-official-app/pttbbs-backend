package schema

import (
	"encoding/json"
	"time"

	"github.com/Ptt-official-app/go-pttbbs/bbs"
	"github.com/Ptt-official-app/pttbbs-backend/db"
)

type TwoFactor struct {
	Token string `json:"token" bson:"token"`
}

// Set2FA keeps the pending token of the user: it returns db.ErrRDBAlreadyExists if the user already has one,
// so an unauthenticated attemptlogin can not replace the token that the user is about to enter.
func Set2FA(userID bbs.UUserID, email string, token string, expireTSDuration time.Duration) (err error) {
	twoFactor := &TwoFactor{
		Token: token,
	}
	twoFactorBytes, err := json.Marshal(twoFactor)
	if err != nil {
		return err
	}
	return db.RDBSetNX(rdb, RDB_PREFIX_2FA+string(userID), string(twoFactorBytes), expireTSDuration)
}

func Get2FA(userID bbs.UUserID) (twoFactor *TwoFactor, err error) {
	twoFactorStr, err := db.RDBGet(rdb, RDB_PREFIX_2FA+string(userID))
	if err != nil {
		return nil, err
	}

	err = json.Unmarshal([]byte(twoFactorStr), &twoFactor)
	if err != nil {
		return nil, err
	}

	return twoFactor, nil
}

// Incr2FAAttempt increments the number of 2FA verification attempts of the user from clientIP.
//
// The counter expires expireTSDuration after the first attempt.
// It is intentionally not reset by Set2FA, so requesting a new token
// does not grant more attempts.
func Incr2FAAttempt(userID bbs.UUserID, clientIP string, expireTSDuration time.Duration) (attempts int64, err error) {
	return db.RDBIncrWithExpire(rdb, twoFAAttemptKey(userID, clientIP), expireTSDuration)
}

// Incr2FAAccountAttempt increments the number of 2FA verification attempts of the user from all client ips.
func Incr2FAAccountAttempt(userID bbs.UUserID, expireTSDuration time.Duration) (attempts int64, err error) {
	return db.RDBIncrWithExpire(rdb, RDB_PREFIX_2FA_ACCOUNT_ATTEMPT+string(userID), expireTSDuration)
}

// IncrUnknownLoginAttempt counts the login attempts from clientIP for an input that matches no account.
//
// The counters of unknown inputs have their own key namespace,
// so an input can not share the counters of a user id.
func IncrUnknownLoginAttempt(input string, clientIP string, expireTSDuration time.Duration) (attempts int64, err error) {
	return db.RDBIncrWithExpire(rdb, RDB_PREFIX_UNKNOWN_LOGIN_ATTEMPT+input+RDB_PREFIX_SEPARATOR+clientIP, expireTSDuration)
}

// IncrUnknownLoginAccountAttempt counts the login attempts from all client ips for an input that matches no account.
func IncrUnknownLoginAccountAttempt(input string, expireTSDuration time.Duration) (attempts int64, err error) {
	return db.RDBIncrWithExpire(rdb, RDB_PREFIX_UNKNOWN_LOGIN_ACCOUNT_ATTEMPT+input, expireTSDuration)
}

func twoFAAttemptKey(userID bbs.UUserID, clientIP string) string {
	return RDB_PREFIX_2FA_ATTEMPT + string(userID) + RDB_PREFIX_SEPARATOR + clientIP
}

// Delete2FA removes the 2FA token of the user, so the token can not be used again.
func Delete2FA(userID bbs.UUserID) (err error) {
	return db.RDBDel(rdb, RDB_PREFIX_2FA+string(userID))
}

// Reset2FAAttempt removes the 2FA attempt counters of the user from clientIP and from all client ips.
func Reset2FAAttempt(userID bbs.UUserID, clientIP string) (err error) {
	err = db.RDBDel(rdb, twoFAAttemptKey(userID, clientIP))
	if err != nil {
		return err
	}
	return db.RDBDel(rdb, RDB_PREFIX_2FA_ACCOUNT_ATTEMPT+string(userID))
}
