package costco

import (
	"regexp"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

const tokenEndpointBase = "https://signin.costco.com/e0714dd4-784d-46d6-a278-3e29553483eb/"

var policyPattern = regexp.MustCompile(`^b2c_1a_[a-z0-9_]+$`)

// tokenEndpointFor returns the token endpoint for the sign-in policy that
// issued idToken (its tfp, else acr, claim). Costco rotates policies (201 ->
// 209 -> 221) and a refresh token is only accepted by its own policy. Falls
// back to TokenEndpoint when the token or claim is unreadable.
func tokenEndpointFor(idToken string) string {
	token, _, err := new(jwt.Parser).ParseUnverified(idToken, jwt.MapClaims{})
	if err != nil {
		return TokenEndpoint
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return TokenEndpoint
	}
	for _, key := range []string{"tfp", "acr"} {
		if p, ok := claims[key].(string); ok {
			p = strings.ToLower(p)
			if policyPattern.MatchString(p) {
				return tokenEndpointBase + p + "/oauth2/v2.0/token"
			}
		}
	}
	return TokenEndpoint
}
