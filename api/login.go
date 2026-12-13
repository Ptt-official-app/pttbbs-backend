package api

import (
	"errors"
	"fmt"
	"time"

	"github.com/Ptt-official-app/pttbbs-backend/db"
	"github.com/Ptt-official-app/pttbbs-backend/oidcop"
	"github.com/Ptt-official-app/pttbbs-backend/schema"
	"github.com/Ptt-official-app/pttbbs-backend/types"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

const LOGIN_R = "/account/login"

type LoginParams struct {
	ClientID     string `json:"client_id" form:"client_id"`
	ClientSecret string `json:"client_secret" form:"client_secret"`

	// Input can be username or email
	Input string `json:"input" form:"input"`

	VerifyCode string `json:"verify_code" form:"verify_code"`

	// OIDCID is the OIDC auth request to complete. It must come from the request
	// that carries the verify code: a value stored by the unauthenticated
	// attemptlogin would let anyone bind the victim's code to their own auth request.
	OIDCID string `json:"oidc_id" form:"oidc_id"`
}

func NewLoginParams() *LoginParams {
	return &LoginParams{}
}

type LoginResult struct {
	Username        string `json:"username"`
	AccessToken     string `json:"access_token"`
	TokenType       string `json:"token_type"`
	RefreshToken    string `json:"refresh_token"`
	AccessExpireTS  uint64 `json:"access_expire"`
	RefreshExpireTS uint64 `json:"refresh_expire"`
	RedirectURI     string `json:"redirect_uri"`
}

// LoginLog record user login info, no matter success or not
type LoginLog struct {
	ClientInfo
	LoginID   string
	LoginTime types.NanoTS
	LoginIP   string
	IsSuccess bool
}

func (l *LoginLog) String() string {
	var success string
	if l.IsSuccess {
		success = "\033[97;42mSuccess\033[0m"
	} else {
		success = "\033[97;41mFail\033[0m"
	}
	return fmt.Sprintf("ID: %s login %s from %s at %v Client: %v \n", l.LoginID, success, l.LoginIP, l.LoginTime.ToTime(), l.ClientInfo)
}

func LoginWrapper(c *gin.Context) {
	params := NewLoginParams()
	FormJSON(Login, params, c)
}

func Login(remoteAddr string, user *UserInfo, params any, c *gin.Context) (result any, statusCode int, err error) {
	theParams, ok := params.(*LoginParams)
	if !ok {
		return nil, 400, ErrInvalidParams
	}

	// record user login
	loginLog := &LoginLog{
		ClientInfo: ClientInfo{
			ClientID: theParams.ClientID,
		},
		LoginID:   theParams.Input,
		LoginIP:   remoteAddr,
		LoginTime: types.NowNanoTS(),
		IsSuccess: false, // default is false
	}
	defer func() {
		logrus.Infof("%v", loginLog)
	}()

	// XXX skip client-info for now.
	/*
		isValidClient, client := checkClient(theParams.ClientID, theParams.ClientSecret)
		if !isValidClient {
			return nil, 401, ErrInvalidParams
		}

		clientInfo := getClientInfo(client)
	*/
	// All lookup / verification failures return the same ErrLoginFailed,
	// so the response does not reveal whether the username or email exists.
	userID, username, _, err := loginInputToUsernameEmail(theParams.Input)
	if err != nil {
		logrus.Warnf("api.Login: unable to loginInputToUsernameEmail: input: %v e: %v", theParams.Input, err)
		if isTooManyUnknownLoginAttempts(theParams.Input, remoteAddr) {
			return nil, 429, ErrTooManyAttempts
		}
		return nil, 401, ErrLoginFailed
	}

	oidcID := theParams.OIDCID
	if oidcID != "" {
		// fail before check2FAToken, so a wrong oidc_id does not consume the code.
		_, err = schema.GetOIDCAuthRequestByRequestID(oidcID)
		if err != nil {
			return nil, 400, ErrInvalidParams
		}
	}

	err = check2FAToken(userID, remoteAddr, theParams.VerifyCode)
	if errors.Is(err, ErrTooManyAttempts) {
		return nil, 429, err
	}
	if err != nil {
		logrus.Warnf("api.Login: unable to check2FAToken: userID: %v e: %v", userID, err)
		return nil, 401, ErrLoginFailed
	}

	if oidcID != "" {
		callbackSecret, err := schema.SetAuthRequestIsAuth(oidcID, username)
		if errors.Is(err, db.ErrRDBAlreadyExists) {
			return nil, 400, ErrInvalidParams
		}
		if err != nil {
			return nil, 500, err
		}

		redirectURI := oidcop.AUTH_CALLBACK_URL(c, oidcID, callbackSecret)
		loginLog.IsSuccess = true

		result = NewLoginResult(username, "", "", 0, redirectURI)

		return result, 200, nil
	}

	// gen tokens
	accessToken, refreshToken, expireTS, err := genAccessAndRefreshTokens(c, username, types.WEB_CLIENT_ID, "")
	if err != nil {
		return nil, 500, err
	}

	// update: loginLog success login
	loginLog.IsSuccess = true

	// result
	result = NewLoginResult(username, accessToken, refreshToken, expireTS, "")

	setTokenToCookie(c, accessToken, refreshToken)

	return result, 200, nil
}

func NewLoginResult(username string, accessToken string, refreshToken string, expireTS time.Duration, redirectURI string) *LoginResult {
	expireTS_u64 := uint64(expireTS.Seconds())
	refreshExpireTS_u64 := uint64(0)
	if refreshToken != "" {
		refreshExpireTS_u64 = uint64(types.REFRESH_TOKEN_EXPIRE_TS_DURATION.Seconds())
	}
	return &LoginResult{
		Username:        username,
		TokenType:       "bearer",
		AccessToken:     accessToken,
		AccessExpireTS:  expireTS_u64,
		RefreshToken:    refreshToken,
		RefreshExpireTS: refreshExpireTS_u64,
		RedirectURI:     redirectURI,
	}
}

// isTooManyUnknownLoginAttempts counts a login attempt for an input that
// matches no account with the same limits as check2FAToken for an
// existing account, so a 429 does not reveal whether the account exists.
func isTooManyUnknownLoginAttempts(input string, clientIP string) bool {
	isOverLimit, err := isOverAttemptLimits(
		func() (int64, error) {
			return schema.IncrUnknownLoginAttempt(input, clientIP, types.EXPIRE_ATTEMPT_LOGIN_EMAIL_TS_DURATION)
		},
		func() (int64, error) {
			return schema.IncrUnknownLoginAccountAttempt(input, types.EXPIRE_ATTEMPT_LOGIN_EMAIL_TS_DURATION)
		},
	)
	if err != nil {
		return false
	}
	return isOverLimit
}
