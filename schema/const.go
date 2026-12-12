package schema

import (
	"time"

	"github.com/Ptt-official-app/pttbbs-backend/db"
	redis "github.com/go-redis/redis/v8"
)

const (
	TITLE_REGEX_N_GRAM              = 5
	TIME_CALC_ALL_USER_VISIT_COUNTS = -10 * time.Minute

	MAX_CONTENT_BLOCK = 5

	MAX_ALL_CONTENT_BLOCK = 2000

	// each round reads up to limit+1 articles, so a request scans at most 10 * (limit+1) articles.
	MAX_ARTICLE_SUMMARIES_BY_REGEX_ROUNDS = 10

	STR_REPLY       = "Re:"
	STR_REPLY_LOWER = "re:"

	STR_FORWARD       = "Fw:"
	STR_FORWARD_LOWER = "fw:"

	STR_LEGACY_FORWARD = "[轉錄]"

	MAX_COMMENT_BYTES = 90

	EMAIL_VERIFICATION_TOKEN_LEN = 32

	RDB_PREFIX_SEPARATOR                             = ":"
	RDB_PREFIX_2FA                                   = "2fa" + RDB_PREFIX_SEPARATOR
	RDB_PREFIX_2FA_ATTEMPT                           = "2faattempt" + RDB_PREFIX_SEPARATOR
	RDB_PREFIX_2FA_ACCOUNT_ATTEMPT                   = "2faaccountattempt" + RDB_PREFIX_SEPARATOR
	RDB_PREFIX_UNKNOWN_LOGIN_ATTEMPT                 = "unknownloginattempt" + RDB_PREFIX_SEPARATOR
	RDB_PREFIX_UNKNOWN_LOGIN_ACCOUNT_ATTEMPT         = "unknownloginaccountattempt" + RDB_PREFIX_SEPARATOR
	RDB_PREFIX_AUTH_RATE_LIMIT                       = "authratelimit" + RDB_PREFIX_SEPARATOR
	RDB_PREFIX_EMAIL                                 = "email" + RDB_PREFIX_SEPARATOR
	RDB_PREFIX_LOCK                                  = "lock" + RDB_PREFIX_SEPARATOR
	RDB_PREFIX_OIDC_OP_CODE                          = "opcode" + RDB_PREFIX_SEPARATOR
	RDB_PREFIX_OIDC_OP_REQUEST                       = "opreq" + RDB_PREFIX_SEPARATOR
	RDB_PREFIX_OIDC_OP_REQUEST_CHALLENGE             = "opreqchal" + RDB_PREFIX_SEPARATOR
	RDB_PREFIX_OIDC_OP_REQUEST_IS_AUTH               = "opreqauth" + RDB_PREFIX_SEPARATOR
	RDB_PREFIX_OIDC_OP_REQUEST_CALLBACK_SECRET       = "opreqcbsecret" + RDB_PREFIX_SEPARATOR
	RDB_OIDC_OP_REQUEST_TRUE                         = "1"
	RDB_PREFIX_OIDC_OP_CHALLENGE                     = "opchal" + RDB_PREFIX_SEPARATOR
	RDB_PREFIX_OIDC_OP_ACCESS_TOKEN                  = "opaccess" + RDB_PREFIX_SEPARATOR
	RDB_PREFIX_OIDC_OP_ACCESS_TOKEN_SUBJECT_CLIENTID = "opaccesssubcli" + RDB_PREFIX_SEPARATOR
	RDB_PREFIX_OIDC_OP_REFRESH_TOKEN                 = "oprefresh" + RDB_PREFIX_SEPARATOR
)

var (
	client *db.Client

	rdb *redis.Client

	DEFAULT_POST_TYPE = []string{"問題", "建議", "討論", "心得", "閒聊", "請益", "情報", "公告"}
)
