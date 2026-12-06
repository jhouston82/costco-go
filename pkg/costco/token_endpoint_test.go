package costco

import (
	"encoding/base64"
	"testing"
)

func unsignedJWT(payload string) string {
	enc := base64.RawURLEncoding
	return enc.EncodeToString([]byte(`{"alg":"none"}`)) + "." + enc.EncodeToString([]byte(payload)) + ".sig"
}

// A refresh token can only be redeemed under the policy that issued it, so the
// endpoint must follow the ID token's tfp claim (Costco moved 209 -> 221).
func TestTokenEndpointFor(t *testing.T) {
	cases := []struct{ name, idToken, want string }{
		{"follows tfp", unsignedJWT(`{"tfp":"B2C_1A_SSO_WCS_signup_signin_221"}`),
			"https://signin.costco.com/e0714dd4-784d-46d6-a278-3e29553483eb/b2c_1a_sso_wcs_signup_signin_221/oauth2/v2.0/token"},
		{"falls back to acr", unsignedJWT(`{"acr":"b2c_1a_sso_wcs_signup_signin_221"}`),
			"https://signin.costco.com/e0714dd4-784d-46d6-a278-3e29553483eb/b2c_1a_sso_wcs_signup_signin_221/oauth2/v2.0/token"},
		{"no claim -> default", unsignedJWT(`{"sub":"x"}`), TokenEndpoint},
		{"garbage -> default", "not-a-jwt", TokenEndpoint},
		{"unsafe policy -> default", unsignedJWT(`{"tfp":"../evil?x=1"}`), TokenEndpoint},
	}
	for _, c := range cases {
		if got := tokenEndpointFor(c.idToken); got != c.want {
			t.Errorf("%s: got %s", c.name, got)
		}
	}
}
