package linkedin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

// UserInfo is the identity the OpenID Connect scope returns. Sub is the
// member id behind the person URN (urn:li:person:<sub>) — needed once, then
// stored in config.
type UserInfo struct {
	Sub  string `json:"sub"`
	Name string `json:"name"`
}

func (ui UserInfo) PersonURN() string {
	return "urn:li:person:" + ui.Sub
}

// UserInfo resolves the authenticated member.
func (c *Client) UserInfo(ctx context.Context) (UserInfo, error) {
	resp, err := c.do(ctx, "userinfo", http.MethodGet, APIBase+"/v2/userinfo",
		map[string]string{"X-Restli-Protocol-Version": restliVersion}, nil)
	if err != nil {
		return UserInfo{}, err
	}
	defer resp.Body.Close()

	var ui UserInfo
	if err := json.NewDecoder(resp.Body).Decode(&ui); err != nil {
		return UserInfo{}, fmt.Errorf("linkedin: decoding userinfo: %w", err)
	}
	if ui.Sub == "" {
		return UserInfo{}, errors.New("linkedin: userinfo response has no sub — the app may be missing the Sign In with LinkedIn product")
	}
	return ui, nil
}
