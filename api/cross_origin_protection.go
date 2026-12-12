package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// NewCrossOriginProtection rejects cross-site browser POSTs to the public apis that log the browser in,
// so another site can not log the user in as the attacker (login CSRF).
//
// Requests without Origin / Sec-Fetch-Site (non-browser clients) pass, as do the trustedOrigins.
func NewCrossOriginProtection(trustedOrigins []string) (gin.HandlerFunc, error) {
	protection := http.NewCrossOriginProtection()
	for _, each := range trustedOrigins {
		err := protection.AddTrustedOrigin(each)
		if err != nil {
			return nil, err
		}
	}

	return func(c *gin.Context) {
		err := protection.Check(c.Request)
		if err != nil {
			processResult(c, nil, 403, err, "")
			c.Abort()
		}
	}, nil
}
