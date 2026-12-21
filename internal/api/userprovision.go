// Account provisioning for external sign-in (Plex, Jellyfin/Emby) and the
// import flows, ported from Seerr's server/routes/auth.ts ('/plex',
// '/jellyfin') and server/routes/user/index.ts ('/import-from-plex',
// '/import-from-jellyfin') (MIT).
//
// Deviation (wiki rule 1): Seerr takes the Plex "owner" token from its
// hardcoded first user (id 1). Castrarium uses GetOwner. Jellyfin's user
// list has no email, so imported Jellyfin users get a placeholder
// <name>@jellyfin.invalid address they can edit on their profile.
package api

import (
	"context"
	"crypto/md5" //nolint:gosec // Gravatar's URL scheme is defined as an MD5 of the email.
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strings"

	"github.com/Fouchger/Castrarium/internal/auth"
	"github.com/Fouchger/Castrarium/internal/jellyfin"
	"github.com/Fouchger/Castrarium/internal/permission"
	"github.com/Fouchger/Castrarium/internal/user"
)

// avatarURL is the user's stored avatar (Plex/Jellyfin picture) or, like
// Seerr, a Gravatar for their email with the generic "mystery person"
// fallback when they have none.
func avatarURL(u *user.User) *string {
	if u.Avatar != nil && *u.Avatar != "" {
		return u.Avatar
	}
	sum := md5.Sum([]byte(strings.ToLower(strings.TrimSpace(u.Email)))) //nolint:gosec
	url := "https://gravatar.com/avatar/" + hex.EncodeToString(sum[:]) + "?d=mm&s=200"
	return &url
}

// checkSetupToken enforces CASTRARIUM_SETUP_TOKEN (when set) for the
// first-user bootstrap, so a freshly exposed instance can't be claimed by
// whoever signs in first.
func checkSetupToken(r *http.Request) bool {
	want := os.Getenv("CASTRARIUM_SETUP_TOKEN")
	return want == "" || subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Setup-Token")), []byte(want)) == 1
}

func (s *Server) defaultPermissions(ctx context.Context) int64 {
	if us, err := s.settings.GetUserSettings(ctx); err == nil {
		return us.DefaultPermissions
	}
	return 0
}

// provisionPlexUser creates the account for a Plex sign-in that matched no
// existing user: the owner on a brand-new instance, otherwise a regular
// user - but only if Settings > Users allows new Plex sign-ins and the
// Plex account has access to the configured server. It returns the new user,
// or nil with the HTTP status and message to answer with.
func (s *Server) provisionPlexUser(ctx context.Context, r *http.Request, account *auth.PlexAccount, plexID, token string) (*user.User, int, string) {
	count, err := s.users.Count(ctx)
	if err != nil {
		return nil, http.StatusInternalServerError, "Unable to authenticate."
	}

	if count == 0 {
		if !checkSetupToken(r) {
			return nil, http.StatusForbidden, "A valid setup token is required to create the first account."
		}
		u := &user.User{
			Email:        account.Email,
			DisplayName:  account.Username,
			PlexID:       &plexID,
			PlexUsername: &account.Username,
			PlexToken:    &token,
			Avatar:       &account.Thumb,
			IsAdmin:      true,
			Permissions:  int64(permission.Admin),
		}
		// Atomic: only one concurrent bootstrap can win.
		if err := s.users.CreateOwner(ctx, u); err != nil {
			if errors.Is(err, user.ErrOwnerExists) {
				return nil, http.StatusForbidden, "Access denied."
			}
			return nil, http.StatusInternalServerError, "Unable to authenticate."
		}
		return u, 0, ""
	}

	us, err := s.settings.GetUserSettings(ctx)
	if err != nil || !us.NewPlexLogin {
		return nil, http.StatusForbidden, "Access denied."
	}
	ms, err := s.settings.GetMediaServers(ctx)
	if err != nil || ms.Type != "plex" || ms.PlexMachineID == "" {
		return nil, http.StatusForbidden, "Access denied."
	}
	owner, err := s.users.GetOwner(ctx)
	if err != nil || owner.PlexToken == nil || *owner.PlexToken == "" {
		return nil, http.StatusForbidden, "Access denied."
	}
	friends, err := auth.GetFriends(*owner.PlexToken)
	if err != nil {
		return nil, http.StatusInternalServerError, "Unable to authenticate."
	}
	hasAccess := false
	for _, f := range friends {
		if f.ID == plexID && f.HasServerAccess(ms.PlexMachineID) {
			hasAccess = true
			break
		}
	}
	if !hasAccess {
		return nil, http.StatusForbidden, "Access denied."
	}

	u := &user.User{
		Email:        account.Email,
		DisplayName:  account.Username,
		PlexID:       &plexID,
		PlexUsername: &account.Username,
		PlexToken:    &token,
		Avatar:       &account.Thumb,
		Permissions:  us.DefaultPermissions,
	}
	if err := s.users.Create(ctx, u); err != nil {
		return nil, http.StatusInternalServerError, "Unable to authenticate."
	}
	return u, 0, ""
}

func (s *Server) jellyfinClient(ctx context.Context) (*jellyfin.Client, string, error) {
	ms, err := s.settings.GetMediaServers(ctx)
	if err != nil {
		return nil, "", err
	}
	if (ms.Type != "jellyfin" && ms.Type != "emby") || ms.JellyfinURL == "" {
		return nil, "", errNoJellyfin
	}
	c, err := jellyfin.New(ms.JellyfinURL, ms.JellyfinAPIKey, "castrarium")
	return c, ms.Type, err
}

var errNoJellyfin = errors.New("no Jellyfin/Emby server is configured")

// handleAuthJellyfin signs in against the configured Jellyfin/Emby server.
func (s *Server) handleAuthJellyfin(w http.ResponseWriter, r *http.Request) {
	if !s.throttle(w, r, auth.Key("jellyfin-ip", clientIP(r)), loginIPLimit, loginWindow) {
		return
	}
	var body struct {
		Username string `json:"username"`
		Password string `json:"password"`
		Email    string `json:"email"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || strings.TrimSpace(body.Username) == "" {
		writeError(w, http.StatusBadRequest, "You must provide a username and password.")
		return
	}

	ctx := r.Context()
	acctKey := auth.Key("jellyfin-acct", strings.ToLower(strings.TrimSpace(body.Username)))
	if blocked, wait := s.limiter.Blocked(ctx, acctKey, loginAccountLimit); blocked {
		tooManyRequests(w, wait)
		return
	}

	client, _, err := s.jellyfinClient(ctx)
	if err != nil {
		writeError(w, http.StatusBadRequest, "No Jellyfin/Emby server is configured.")
		return
	}
	jf, err := client.Authenticate(ctx, body.Username, body.Password)
	if err != nil {
		if errors.Is(err, jellyfin.ErrInvalidCredentials) {
			s.limiter.Hit(ctx, acctKey, loginAccountLimit, loginWindow)
			writeError(w, http.StatusForbidden, "Access denied.")
			return
		}
		writeError(w, http.StatusBadGateway, "Unable to reach the media server.")
		return
	}
	s.limiter.Reset(ctx, acctKey)

	u, err := s.users.GetByJellyfinID(ctx, jf.ID)
	if err != nil {
		u, err = s.createJellyfinUser(ctx, r, jf, strings.TrimSpace(body.Email))
		if err != nil {
			var he httpError
			if errors.As(err, &he) {
				writeError(w, he.status, he.msg)
				return
			}
			writeError(w, http.StatusInternalServerError, "Unable to authenticate.")
			return
		}
	}

	if err := s.sessions.Create(ctx, w, r, u.ID); err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to authenticate.")
		return
	}
	writeJSON(w, http.StatusOK, publicUser(u))
}

type httpError struct {
	status int
	msg    string
}

func (e httpError) Error() string { return e.msg }

func (s *Server) createJellyfinUser(ctx context.Context, r *http.Request, jf *jellyfin.User, email string) (*user.User, error) {
	count, err := s.users.Count(ctx)
	if err != nil {
		return nil, err
	}
	if email == "" || !strings.Contains(email, "@") {
		return nil, httpError{http.StatusBadRequest, "Please provide a valid email address."}
	}
	if _, err := s.users.GetByEmail(ctx, email); err == nil {
		return nil, httpError{http.StatusConflict, "A user with this email address already exists."}
	}

	nu := &user.User{
		Email:            email,
		DisplayName:      jf.Name,
		JellyfinUserID:   &jf.ID,
		JellyfinUsername: &jf.Name,
	}
	if jf.PrimaryImage != "" {
		nu.Avatar = &jf.PrimaryImage
	}

	if count == 0 {
		if !jf.IsAdmin {
			return nil, httpError{http.StatusForbidden, "The first account must be a media server administrator."}
		}
		if !checkSetupToken(r) {
			return nil, httpError{http.StatusForbidden, "A valid setup token is required to create the first account."}
		}
		nu.IsAdmin = true
		nu.Permissions = int64(permission.Admin)
		if err := s.users.CreateOwner(ctx, nu); err != nil {
			if errors.Is(err, user.ErrOwnerExists) {
				return nil, httpError{http.StatusForbidden, "Access denied."}
			}
			return nil, err
		}
		return nu, nil
	}

	us, err := s.settings.GetUserSettings(ctx)
	if err != nil || !us.NewJellyfinLogin {
		return nil, httpError{http.StatusForbidden, "Access denied."}
	}
	nu.Permissions = us.DefaultPermissions
	if err := s.users.Create(ctx, nu); err != nil {
		return nil, err
	}
	return nu, nil
}

// handleUsersPlexFriends lists the requester's Plex friends for the import
// picker, flagging those already imported.
func (s *Server) handleUsersPlexFriends(w http.ResponseWriter, r *http.Request) {
	requester, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	token := requester.PlexToken
	if token == nil || *token == "" {
		writeError(w, http.StatusBadRequest, "Your account has no linked Plex token to list friends with.")
		return
	}
	friends, err := auth.GetFriends(*token)
	if err != nil {
		writeError(w, http.StatusBadGateway, "Unable to fetch Plex friends.")
		return
	}

	ctx := r.Context()
	out := make([]map[string]any, 0, len(friends))
	for _, f := range friends {
		if f.Email == "" {
			continue
		}
		_, err := s.users.GetByPlexID(ctx, f.ID)
		out = append(out, map[string]any{
			"plexId":           f.ID,
			"title":            f.Title,
			"username":         f.Username,
			"email":            f.Email,
			"thumb":            f.Thumb,
			"alreadyImported":  err == nil,
		})
	}
	writeJSON(w, http.StatusOK, out)
}

// handleUsersJellyfinUsers lists the media server's users for the import
// picker.
func (s *Server) handleUsersJellyfinUsers(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	client, _, err := s.jellyfinClient(ctx)
	if err != nil {
		writeError(w, http.StatusBadRequest, "No Jellyfin/Emby server is configured.")
		return
	}
	list, err := client.ListUsers(ctx)
	if err != nil {
		writeError(w, http.StatusBadGateway, "Unable to fetch users from the media server.")
		return
	}
	out := make([]map[string]any, 0, len(list))
	for _, u := range list {
		_, err := s.users.GetByJellyfinID(ctx, u.ID)
		out = append(out, map[string]any{
			"jellyfinId":      u.ID,
			"name":            u.Name,
			"isAdmin":         u.IsAdmin,
			"thumb":           u.PrimaryImage,
			"alreadyImported": err == nil,
		})
	}
	writeJSON(w, http.StatusOK, out)
}

// handleUsersImportFromJellyfin creates Castrarium users for the chosen
// Jellyfin/Emby users with Settings > Users' default permissions.
func (s *Server) handleUsersImportFromJellyfin(w http.ResponseWriter, r *http.Request) {
	var body struct {
		JellyfinIDs []string `json:"jellyfinIds"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || len(body.JellyfinIDs) == 0 {
		writeError(w, http.StatusBadRequest, "Select at least one user to import.")
		return
	}
	ctx := r.Context()
	client, _, err := s.jellyfinClient(ctx)
	if err != nil {
		writeError(w, http.StatusBadRequest, "No Jellyfin/Emby server is configured.")
		return
	}
	list, err := client.ListUsers(ctx)
	if err != nil {
		writeError(w, http.StatusBadGateway, "Unable to fetch users from the media server.")
		return
	}
	want := map[string]bool{}
	for _, id := range body.JellyfinIDs {
		want[id] = true
	}

	perms := s.defaultPermissions(ctx)
	created := make([]map[string]any, 0)
	for _, jf := range list {
		if !want[jf.ID] {
			continue
		}
		if _, err := s.users.GetByJellyfinID(ctx, jf.ID); err == nil {
			continue
		}
		id, name := jf.ID, jf.Name
		nu := &user.User{
			Email:            strings.ToLower(name) + "@jellyfin.invalid",
			DisplayName:      name,
			JellyfinUserID:   &id,
			JellyfinUsername: &name,
			Permissions:      perms,
		}
		if jf.PrimaryImage != "" {
			img := jf.PrimaryImage
			nu.Avatar = &img
		}
		if _, err := s.users.GetByEmail(ctx, nu.Email); err == nil {
			continue
		}
		if err := s.users.Create(ctx, nu); err != nil {
			continue
		}
		created = append(created, publicUser(nu))
	}
	writeJSON(w, http.StatusCreated, map[string]any{"createdUsers": created})
}
