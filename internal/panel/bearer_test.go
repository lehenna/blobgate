package panel

import (
	"encoding/json"
	"testing"
)

func (c client) token(path, scope string) []string {
	c.e.t.Helper()
	var out struct{ Token string }
	check(c.e.t, json.Unmarshal([]byte(c.want(201, "POST", path, m{"name": "t", "scope": scope})), &out))
	return []string{"Authorization", "Bearer " + out.Token}
}

func TestManagementTokens(t *testing.T) {
	e := setup(t)
	a := e.login("admin")
	read := a.token("/api/account/tokens", "read")
	manage := a.token("/api/account/tokens", "manage")
	files := a.token("/api/account/tokens", "")
	e.login("ana").want(403, "POST", "/api/account/tokens", m{"name": "t", "scope": "manage"})
	a.want(422, "POST", "/api/account/tokens", m{"name": "t", "scope": "everything"})

	bot := e.anon()
	bot.want(200, "GET", "/api/users", nil, read...)
	bot.want(403, "POST", "/api/users", m{"username": "svc"}, read...)
	bot.want(401, "GET", "/api/users", nil, files...)
	bot.want(401, "GET", "/api/users", nil, "Authorization", "Bearer bga_made_up")

	// What Dársena needs: an API user and its file token.
	bot.want(201, "POST", "/api/users", m{"username": "svc"}, manage...)
	bot.want(201, "POST", "/api/users/4/tokens", m{"name": "app"}, manage...)

	// Nothing that leaves access for a person or for management beyond the token itself.
	bot.want(403, "POST", "/api/users", m{"username": "another", "password": pw}, manage...)
	bot.want(403, "PUT", "/api/users/3/password", m{"password": pw + "x"}, manage...)
	bot.want(403, "PATCH", "/api/users/3", m{"admin": true}, manage...)
	bot.want(403, "POST", "/api/users/4/tokens", m{"name": "x", "scope": "manage"}, manage...)
	bot.want(403, "POST", "/api/users/1/tokens", m{"name": "x"}, manage...)
	bot.want(403, "POST", "/api/account/tokens", m{"name": "x"}, manage...)
	bot.want(403, "GET", "/api/account/tokens", nil, manage...)
}
