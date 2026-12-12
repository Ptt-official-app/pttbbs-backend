package api

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"strings"
	"time"

	pttbbsapi "github.com/Ptt-official-app/go-pttbbs/api"
	"github.com/Ptt-official-app/go-pttbbs/bbs"
	"github.com/Ptt-official-app/pttbbs-backend/db"
	"github.com/Ptt-official-app/pttbbs-backend/oidcop"
	"github.com/Ptt-official-app/pttbbs-backend/schema"
	"github.com/Ptt-official-app/pttbbs-backend/types"
	"github.com/Ptt-official-app/pttbbs-backend/utils"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/zitadel/oidc/v3/pkg/oidc"
	"github.com/zitadel/oidc/v3/pkg/op"
)

func setTokenToCookie(c *gin.Context, accessToken string, refreshToken string) {
	setCookie(c, types.ACCESS_TOKEN_NAME, accessToken, types.ACCESS_TOKEN_EXPIRE_TS_DURATION, true, "")
	setCookie(c, types.REFRESH_TOKEN_NAME, refreshToken, types.REFRESH_TOKEN_EXPIRE_TS_DURATION, true, "")
}

func removeTokenFromCookie(c *gin.Context) {
	removeCookie(c, types.ACCESS_TOKEN_NAME, true, "")
	removeCookie(c, types.REFRESH_TOKEN_NAME, true, "")
}

func gen2FATokenAndSendEmail(userID bbs.UUserID, username string, email string, title string, template string, expireTS time.Duration) (err error) {
	token, err := gen2FAToken()
	if err != nil {
		return err
	}

	err = schema.Set2FA(userID, email, token, expireTS)
	if errors.Is(err, db.ErrRDBAlreadyExists) {
		// resend the pending token without extending it.
		var pending *schema.TwoFactor
		pending, err = schema.Get2FA(userID)
		if err == nil {
			token = pending.Token
		}
	}
	if err != nil {
		return err
	}

	content := strings.ReplaceAll(
		strings.ReplaceAll(
			template, types.TEMPLATE_USER, username,
		), types.TEMPLATE_TOKEN, token,
	)

	return utils.SendEmail([]string{email}, title, content)
}

func gen2FAToken() (token string, err error) {
	randInt, err := utils.GenRandomInt64(types.MAX_2FA_TOKEN)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf(types.MAX_2FA_TOKEN_STR_PROMPT, randInt), nil
}

// check2FAToken verifies the 2FA token of the user.
//
// Every call counts as an attempt (before the token is compared),
// so concurrent guesses can not bypass the limit.
// Attempts are limited per client ip (MAX_2FA_ATTEMPT) and per account (MAX_2FA_ATTEMPT_PER_ACCOUNT).
// Reaching a limit only rejects the request and keeps the token,
// so guessing from other clients can not lock the user out.
// The token is removed after a successful verification, so it can be used only once.
func check2FAToken(userID bbs.UUserID, clientIP string, token string) (err error) {
	isOverLimit, err := isOverAttemptLimits(
		func() (int64, error) {
			return schema.Incr2FAAttempt(userID, clientIP, types.EXPIRE_ATTEMPT_LOGIN_EMAIL_TS_DURATION)
		},
		func() (int64, error) {
			return schema.Incr2FAAccountAttempt(userID, types.EXPIRE_ATTEMPT_LOGIN_EMAIL_TS_DURATION)
		},
	)
	if err != nil {
		return err
	}
	if isOverLimit {
		return ErrTooManyAttempts
	}

	twoFA_db, err := schema.Get2FA(userID)
	if err != nil {
		return ErrInvalidToken
	}

	if token == "" || subtle.ConstantTimeCompare([]byte(token), []byte(twoFA_db.Token)) != 1 {
		return ErrInvalidToken
	}

	err = schema.Delete2FA(userID)
	if err != nil {
		return err
	}
	_ = schema.Reset2FAAttempt(userID, clientIP)

	return nil
}

// isOverAttemptLimits counts the attempt for the client first, and for the account only
// if the client is within its limit, so a blocked client can not use up the account limit
// that the user shares.
func isOverAttemptLimits(incrClientAttempt func() (int64, error), incrAccountAttempt func() (int64, error)) (isOverLimit bool, err error) {
	attempts, err := incrClientAttempt()
	if err != nil {
		return false, err
	}
	if attempts > types.MAX_2FA_ATTEMPT {
		return true, nil
	}

	attempts, err = incrAccountAttempt()
	if err != nil {
		return false, err
	}
	return attempts > types.MAX_2FA_ATTEMPT_PER_ACCOUNT, nil
}

func genEmailVerificationTokenAndSendEmail(email string, title string, url string, template string) (err error) {
	token, err := schema.SetEmailVerification(email, types.EXPIRE_ATTEMPT_REGISTER_USER_EMAIL_TS_DURATION)
	if err != nil {
		return err
	}

	theUrl := url + "?token=" + token

	content := replaceEmailVerificationTemplate(template, "", email, theUrl)

	return utils.SendEmail([]string{email}, title, content)
}

func getEmailFromEmailVerificationToken(token string) (email string, err error) {
	emailtoken_db, err := schema.GetEmailVerification(token)
	if err != nil {
		return "", err
	}

	return emailtoken_db.Email, nil
}

func replaceEmailVerificationTemplate(template string, user string, email string, url string) string {
	return strings.ReplaceAll(strings.ReplaceAll(
		strings.ReplaceAll(
			template, types.TEMPLATE_EMAIL, email,
		), types.TEMPLATE_URL, url,
	), types.TEMPLATE_USER, user)
}

func genUserID(email string) (userID bbs.UUserID, err error) {
	updateNanoTS := types.NowNanoTS()

	userIDStr := ""
	for theLoop := range 3 {
		for range 3 {
			userIDStr = ""
			for range theLoop + 1 {
				userIDStr += utils.GenRandomString()
			}
			userID = bbs.UUserID(userIDStr)
			err = schema.CreateUserEmail(userID, email, true, updateNanoTS)
			if err == nil {
				return userID, nil
			}
		}
	}
	return "", ErrNoUserID
}

func genUsername(userID bbs.UUserID) (username string, err error) {
	updateNanoTS := types.NowNanoTS()

	theRandom := ""
	for theLoop := range 3 {
		for range 3 {
			theRandom = ""
			for range theLoop + 1 {
				theRandom += utils.GenRandomString()[:INIT_USERNAME_RANDOM_LEN+theLoop]
			}
			username = INIT_USERNAME_PREFIX + "." + theRandom
			err = schema.CreateUsername(userID, username, updateNanoTS)
			if err == nil {
				return username, nil
			}
		}
	}

	return "", ErrNoUsername
}

func genAccessAndRefreshTokens(ctx context.Context, username string, clientID string, refreshToken string) (accessToken string, newRefreshToken string, validity time.Duration, err error) {
	client, err := schema.GetClient(clientID)
	if err != nil {
		logrus.Warnf("api.genAccessAndRefreshTokens: unable to GetClient: clientID: %v e: %v", clientID, err)
		return "", "", 0, err
	}

	authRequest := schema.NewAuthRequestByUsername(username, clientID)
	ctx = op.ContextWithIssuer(ctx, types.OIDC_OP_ISSUER)

	return op.CreateAccessToken(ctx, authRequest, op.AccessTokenTypeJWT, oidcop.PROVIDER, client, refreshToken)
}

func verifyAccessToken(token string) (userID bbs.UUserID, expireTS int, newClientID string, clientType types.ClientType, isOver18 bool, err error) {
	defer func() {
		err2 := recover()
		if err2 == nil {
			return
		}

		err = types.ErrRecover(err2)
	}()

	if token == "" {
		return bbs.UUserID(pttbbsapi.GUEST), 0, "", types.CLIENT_TYPE_WEB, false, nil
	}

	claim, err := parseAccessToken(token)
	if err != nil {
		return "", 0, "", types.CLIENT_TYPE_WEB, false, err
	}

	username := claim.Subject
	userUsernameOver18, err := schema.GetUserUsernameOver18ByUsername(username)
	if err != nil {
		return "", 0, "", types.CLIENT_TYPE_WEB, false, err
	}
	if userUsernameOver18 == nil {
		return "", 0, "", types.CLIENT_TYPE_WEB, false, ErrInvalidToken
	}

	expireTS = int(claim.Expiration.AsTime().Unix())

	clientType = types.CLIENT_TYPE_APP
	if claim.ClientID == types.WEB_CLIENT_ID {
		clientType = types.CLIENT_TYPE_WEB
	}

	return userUsernameOver18.UserID, expireTS, claim.ClientID, clientType, userUsernameOver18.Over18, nil
}

// parseAccessToken verifies the signature / expiration of the access token,
// and checks that the token is not revoked (still exists in the token store).
func parseAccessToken(token string) (claim *oidc.AccessTokenClaims, err error) {
	ctx := op.ContextWithIssuer(context.TODO(), types.OIDC_OP_ISSUER)

	claim, err = op.VerifyAccessToken[*oidc.AccessTokenClaims](ctx, token, oidcop.PROVIDER.AccessTokenVerifier(ctx))
	if err != nil {
		return nil, ErrInvalidToken
	}

	if claim.JWTID == "" {
		return nil, ErrInvalidToken
	}

	accessToken_db, err := schema.GetOIDCAccessToken(claim.JWTID)
	if errors.Is(err, schema.ErrNotFound) {
		return nil, ErrInvalidToken
	}
	if err != nil {
		return nil, err
	}
	if accessToken_db.Subject != claim.Subject {
		return nil, ErrInvalidToken
	}

	return claim, nil
}

// revokeAccessToken removes the access token and its refresh token from the token store.
func revokeAccessToken(tokenID string) (err error) {
	accessToken_db, err := schema.GetOIDCAccessToken(tokenID)
	if errors.Is(err, schema.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}

	if accessToken_db.RefreshTokenID != "" {
		err = schema.DeleteOIDCRefreshToken(accessToken_db.RefreshTokenID)
		if err != nil {
			return err
		}
	}

	return schema.DeleteOIDCAccessToken(tokenID)
}

// revokeRefreshToken removes the refresh token and the access token issued with it from the token store.
func revokeRefreshToken(refreshTokenID string) (err error) {
	refreshToken_db, err := schema.GetOIDCRefreshToken(refreshTokenID)
	if err != nil { // not found or already removed.
		return nil
	}

	if refreshToken_db.AccessToken != "" {
		err = schema.DeleteOIDCAccessToken(refreshToken_db.AccessToken)
		if err != nil && !errors.Is(err, schema.ErrNotFound) {
			return err
		}
	}

	return schema.DeleteOIDCRefreshToken(refreshTokenID)
}

func loginInputToUsernameEmail(input string) (userID bbs.UUserID, username string, email string, err error) {
	email = input
	username = input
	var userEmail *schema.UserEmail
	if !strings.Contains(email, "@") { // username, not email
		email, userEmail, err = loginGetEmailByUsername(username)
		if err != nil {
			return "", "", "", err
		}
		if userEmail == nil {
			return "", "", "", ErrNoEmail
		}
		userID = userEmail.UserID
	} else {
		username, userEmail, err = loginGetUsernameByEmail(email)
		if err != nil {
			return "", "", "", err
		}
		if userEmail == nil {
			return "", "", "", ErrNoEmail
		}
		userID = userEmail.UserID
	}

	return userID, username, email, nil
}

func loginGetEmailByUsername(username string) (email string, userEmail *schema.UserEmail, err error) {
	userUsername, err := schema.GetUserUsernameByUsername(username)
	if err != nil {
		logrus.Errorf("loginGetEmailByUsername: unable to get userUsername: username: %v e: %v", username, err)
		return "", nil, err
	}
	if userUsername == nil {
		logrus.Errorf("loginGetEmailByUsername: unable to get userUsername (nil): username: %v", username)
		return "", nil, ErrNoUsername
	}
	userEmail, err = schema.GetUserEmailByUserID(userUsername.UserID)
	if err != nil {
		logrus.Errorf("loginGetEmailByUsername: unable to get userEmail: username: %v userID: %v e: %v", username, userUsername.UserID, err)
		return "", nil, err
	}
	if userEmail == nil {
		return "", nil, ErrNoEmail
	}

	return userEmail.Email, userEmail, nil
}

func loginGetUsernameByEmail(email string) (username string, userEmail *schema.UserEmail, err error) {
	userEmail, err = schema.GetUserEmailByEmail(email)
	if err != nil {
		return "", nil, err
	}
	if userEmail == nil {
		return "", nil, ErrNoEmail
	}
	userUsername, err := schema.GetUserUsernameByUserID(userEmail.UserID)
	if err != nil {
		return "", nil, err
	}
	if userUsername == nil {
		logrus.Errorf("loginGetUsernameByEmail: unable to get userUsername (nil): username: %v", username)
		return "", nil, ErrNoUsername
	}

	return userUsername.Username, userEmail, nil
}
