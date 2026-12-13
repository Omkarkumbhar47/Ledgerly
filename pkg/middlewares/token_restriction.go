package middlewares

import (
	"github.com/omkarkumbhar47/ledgerly/pkg/core"
	"github.com/omkarkumbhar47/ledgerly/pkg/errs"
	"github.com/omkarkumbhar47/ledgerly/pkg/log"
	"github.com/omkarkumbhar47/ledgerly/pkg/utils"
)

// CheckCurrentTokenType checks if the current token type is allowed
func CheckCurrentTokenType(c *core.WebContext, onlyAllowedTokenTypes ...core.TokenType) bool {
	if len(onlyAllowedTokenTypes) > 0 {
		claims := c.GetTokenClaims()

		if claims == nil {
			log.Warnf(c, "[token_restriction.CheckCurrentTokenType] current token is null")
			utils.PrintJsonErrorResult(c, errs.ErrInvalidToken)
			return false
		}

		for i := 0; i < len(onlyAllowedTokenTypes); i++ {
			if claims.Type == onlyAllowedTokenTypes[i] {
				return true
			}
		}

		log.Warnf(c, "[token_restriction.CheckCurrentTokenType] token type \"%v\" is not allowed to access this API", claims.Type)
		utils.PrintJsonErrorResult(c, errs.ErrInvalidToken)
		return false
	}

	return true
}
