// Route structure ported from Seerr's server/routes/user/index.ts and the
// `router.use('/user', isAuthenticated(), user)` mount in
// server/routes/index.ts (MIT): list/create/get/update/delete and the
// import-from-Plex flow for Users Management (issue #25/#26), plus the
// current user's own profile endpoints (issue #21/#22). Castrarium
// pluralizes to /users.
package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/Fouchger/Castrarium/internal/auth"
	"github.com/Fouchger/Castrarium/internal/permission"
	"github.com/Fouchger/Castrarium/internal/user"
)

func (s *Server) mountUsers(r chi.Router) {
	r.Route("/users", func(r chi.Router) {
		r.Get("/me", s.handleUsersMe)
		r.Put("/me", s.handleUsersUpdateMe)
		r.Post("/me/password", s.handleUsersChangeMyPassword)

		r.Group(func(r chi.Router) {
			r.Use(s.requirePermission(int64(permission.ManageUsers)))
			r.Get("/", s.handleUsersList)
			r.Post("/", s.handleUsersCreate)
			r.Put("/", s.handleUsersBulkUpdate)
			r.Post("/import-from-plex", s.handleUsersImportFromPlex)
			r.Get("/plex-friends", s.handleUsersPlexFriends)
			r.Get("/jellyfin-users", s.handleUsersJellyfinUsers)
			r.Post("/import-from-jellyfin", s.handleUsersImportFromJellyfin)
			r.Post("/{userID}/password", s.handleUsersSetPassword)
			r.Put("/{userID}", s.handleUsersUpdate)
			r.Delete("/{userID}", s.handleUsersDelete)
			r.Post("/{userID}/reset-password-link", s.handleUsersResetPasswordLink)
		})

		// GET /{userID} is available to any logged-in user for their own
		// profile; requirePermission would wrongly 403 that case, so it
		// checks the "own profile or admin" rule itself.
		r.Get("/{userID}", s.handleUsersGet)
	})
}

func (s *Server) handleUsersMe(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, publicUser(u))
}

// handleUsersUpdateMe also accepts an email change (Profile > Settings >
// General, wiki UI/UX parity with Seerr's own General tab): validated
// non-empty with a basic shape, 409 if another user already has it, same
// pattern as handleUsersCreate's duplicate-email check.
func (s *Server) handleUsersUpdateMe(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}

	var body struct {
		DisplayName *string `json:"displayName"`
		Email       *string `json:"email"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body.")
		return
	}

	ctx := r.Context()
	var email *string
	if body.Email != nil {
		trimmed := strings.TrimSpace(*body.Email)
		if trimmed == "" || !strings.Contains(trimmed, "@") {
			writeError(w, http.StatusBadRequest, "Please provide a valid email address.")
			return
		}
		if existing, err := s.users.GetByEmail(ctx, trimmed); err == nil && existing.ID != u.ID {
			writeError(w, http.StatusConflict, "A user with this email address already exists.")
			return
		}
		email = &trimmed
	}

	if err := s.users.UpdateProfile(ctx, u.ID, body.DisplayName, email, nil); err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to update profile.")
		return
	}

	if body.DisplayName != nil {
		u.DisplayName = *body.DisplayName
	}
	if email != nil {
		u.Email = *email
	}
	writeJSON(w, http.StatusOK, publicUser(u))
}

// handleUsersChangeMyPassword mirrors Seerr's UserPasswordChange flow: a
// Plex-only account (no password_hash yet) may set one without proving a
// current password; everyone else must.
func (s *Server) handleUsersChangeMyPassword(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}

	var body struct {
		CurrentPassword string `json:"currentPassword"`
		NewPassword     string `json:"newPassword"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body.")
		return
	}

	if len(body.NewPassword) < 8 {
		writeError(w, http.StatusBadRequest, "Password must be at least 8 characters long.")
		return
	}

	if u.PasswordHash != nil {
		if !auth.CheckPassword(*u.PasswordHash, body.CurrentPassword) {
			writeError(w, http.StatusForbidden, "The current password is incorrect.")
			return
		}
	}

	hash, err := auth.HashPassword(body.NewPassword)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to update password.")
		return
	}

	if err := s.users.UpdatePasswordHash(r.Context(), u.ID, hash); err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to update password.")
		return
	}
	// Sign every other device out; the session that made the change stays.
	_ = s.sessions.RevokeUser(r.Context(), u.ID, r)

	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleUsersList(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	take := 10
	if v, err := strconv.Atoi(q.Get("take")); err == nil && v > 0 {
		take = v
	}
	skip := 0
	if v, err := strconv.Atoi(q.Get("skip")); err == nil && v >= 0 {
		skip = v
	}

	users, total, err := s.users.List(r.Context(), user.ListOptions{
		Query:         q.Get("q"),
		Sort:          q.Get("sort"),
		SortDirection: q.Get("sortDirection"),
		Limit:         take,
		Offset:        skip,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to list users.")
		return
	}

	results := make([]map[string]any, 0, len(users))
	for _, u := range users {
		results = append(results, publicUser(u))
	}

	pages := (total + take - 1) / take
	if pages == 0 {
		pages = 1
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"pageInfo": map[string]any{
			"pages":    pages,
			"pageSize": take,
			"results":  total,
			"page":     skip/take + 1,
		},
		"results": results,
	})
}

// handleUsersCreate requires an explicit password.
//
// Deviation (wiki rule 1): Seerr can auto-generate a password and email it
// to the new user. Castrarium has no mailer yet (Settings > Notifications
// is still a stub), so an explicit password is required instead.
func (s *Server) handleUsersCreate(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email       string `json:"email"`
		DisplayName string `json:"displayName"`
		Password    string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Email == "" || body.Password == "" {
		writeError(w, http.StatusBadRequest, "An email address and password are required.")
		return
	}
	if len(body.Password) < 8 {
		writeError(w, http.StatusBadRequest, "Password must be at least 8 characters long.")
		return
	}

	ctx := r.Context()
	if _, err := s.users.GetByEmail(ctx, body.Email); err == nil {
		writeError(w, http.StatusConflict, "A user with this email address already exists.")
		return
	}

	hash, err := auth.HashPassword(body.Password)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to create user.")
		return
	}

	defaultPerms := int64(0)
	if us, err := s.settings.GetUserSettings(ctx); err == nil {
		defaultPerms = us.DefaultPermissions
	}
	newUser := &user.User{
		Email:        body.Email,
		DisplayName:  body.DisplayName,
		PasswordHash: &hash,
		Permissions:  defaultPerms,
	}
	if err := s.users.Create(ctx, newUser); err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to create user.")
		return
	}

	// Create doesn't populate server-assigned defaults (created_at) on
	// newUser, so re-fetch the row it just inserted.
	created, err := s.users.GetByID(ctx, newUser.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to create user.")
		return
	}

	writeJSON(w, http.StatusCreated, publicUser(created))
}

func (s *Server) handleUsersGet(w http.ResponseWriter, r *http.Request) {
	requester, ok := s.requireUser(w, r)
	if !ok {
		return
	}

	userID := chi.URLParam(r, "userID")
	if userID != requester.ID && !permission.Has(requester.Permissions, int64(permission.ManageUsers)) {
		writeError(w, http.StatusForbidden, "You do not have permission to view this user.")
		return
	}

	u, err := s.users.GetByID(r.Context(), userID)
	if err != nil {
		writeError(w, http.StatusNotFound, "User not found.")
		return
	}

	writeJSON(w, http.StatusOK, publicUser(u))
}

// canModifyUser and canMakePermissionsChange are ported from Seerr's
// server/routes/user/index.ts (MIT), substituting IsOwner for its
// hardcoded `id === 1` owner check (Castrarium uses UUIDs, not integer
// ids, so there's no "id 1" to compare against).
func canModifyUser(target *user.User, requester *user.User) bool {
	return !permission.Has(target.Permissions, int64(permission.Admin)) ||
		requester.IsOwner ||
		requester.ID == target.ID
}

func canMakePermissionsChange(permissions int64, requester *user.User) bool {
	return !(permission.Has(permissions, int64(permission.Admin)) && !requester.IsOwner)
}

func (s *Server) handleUsersUpdate(w http.ResponseWriter, r *http.Request) {
	requester, ok := s.requireUser(w, r)
	if !ok {
		return
	}

	userID := chi.URLParam(r, "userID")
	ctx := r.Context()
	target, err := s.users.GetByID(ctx, userID)
	if err != nil {
		writeError(w, http.StatusNotFound, "User not found.")
		return
	}

	if !canModifyUser(target, requester) {
		writeError(w, http.StatusForbidden, "You do not have permission to modify this user.")
		return
	}

	var body struct {
		DisplayName *string `json:"displayName"`
		Email       *string `json:"email"`
		Permissions *int64  `json:"permissions"`
		// Quotas, when present, replaces all four per-user overrides; a null
		// field clears that override so the global default applies.
		Quotas *struct {
			MovieQuotaLimit *int `json:"movieQuotaLimit"`
			MovieQuotaDays  *int `json:"movieQuotaDays"`
			TVQuotaLimit    *int `json:"tvQuotaLimit"`
			TVQuotaDays     *int `json:"tvQuotaDays"`
		} `json:"quotas"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body.")
		return
	}

	if body.Permissions != nil && !canMakePermissionsChange(*body.Permissions, requester) {
		writeError(w, http.StatusForbidden, "You do not have permission to grant this level of access.")
		return
	}

	var email *string
	if body.Email != nil {
		trimmed := strings.TrimSpace(*body.Email)
		if trimmed == "" || !strings.Contains(trimmed, "@") {
			writeError(w, http.StatusBadRequest, "Please provide a valid email address.")
			return
		}
		if existing, err := s.users.GetByEmail(ctx, trimmed); err == nil && existing.ID != userID {
			writeError(w, http.StatusConflict, "A user with this email address already exists.")
			return
		}
		email = &trimmed
	}
	if body.Quotas != nil {
		for _, q := range []*int{body.Quotas.MovieQuotaLimit, body.Quotas.MovieQuotaDays, body.Quotas.TVQuotaLimit, body.Quotas.TVQuotaDays} {
			if q != nil && (*q < 0 || *q > 100000) {
				writeError(w, http.StatusBadRequest, "Quota values must be between 0 and 100000.")
				return
			}
		}
	}

	if err := s.users.UpdateProfile(ctx, userID, body.DisplayName, email, body.Permissions); err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to update user.")
		return
	}
	if body.Quotas != nil {
		if err := s.users.UpdateQuotas(ctx, userID, body.Quotas.MovieQuotaLimit, body.Quotas.MovieQuotaDays, body.Quotas.TVQuotaLimit, body.Quotas.TVQuotaDays); err != nil {
			writeError(w, http.StatusInternalServerError, "Unable to update user.")
			return
		}
	}
	if body.Permissions != nil && *body.Permissions != target.Permissions {
		// Force re-authentication after a permission change.
		_ = s.sessions.RevokeUser(ctx, userID, keepIfSelf(r, requester.ID, userID))
	}

	u, err := s.users.GetByID(ctx, userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to update user.")
		return
	}
	writeJSON(w, http.StatusOK, publicUser(u))
}

func (s *Server) handleUsersBulkUpdate(w http.ResponseWriter, r *http.Request) {
	requester, ok := s.requireUser(w, r)
	if !ok {
		return
	}

	var body struct {
		IDs         []string `json:"ids"`
		Permissions int64    `json:"permissions"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body.")
		return
	}

	if !canMakePermissionsChange(body.Permissions, requester) {
		writeError(w, http.StatusForbidden, "You do not have permission to grant this level of access.")
		return
	}

	ctx := r.Context()
	updated := make([]map[string]any, 0, len(body.IDs))
	for _, id := range body.IDs {
		if id == requester.ID {
			continue
		}
		target, err := s.users.GetByID(ctx, id)
		if err != nil || !canModifyUser(target, requester) {
			continue
		}
		if err := s.users.Update(ctx, id, nil, &body.Permissions); err != nil {
			continue
		}
		if target.Permissions != body.Permissions {
			_ = s.sessions.RevokeUser(ctx, id, nil)
		}
		target.Permissions = body.Permissions
		updated = append(updated, publicUser(target))
	}

	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) handleUsersDelete(w http.ResponseWriter, r *http.Request) {
	requester, ok := s.requireUser(w, r)
	if !ok {
		return
	}

	userID := chi.URLParam(r, "userID")
	ctx := r.Context()
	target, err := s.users.GetByID(ctx, userID)
	if err != nil {
		writeError(w, http.StatusNotFound, "User not found.")
		return
	}

	if target.IsOwner {
		writeError(w, http.StatusMethodNotAllowed, "The instance owner cannot be deleted.")
		return
	}
	if permission.Has(target.Permissions, int64(permission.Admin)) && !requester.IsOwner {
		writeError(w, http.StatusMethodNotAllowed, "Only the instance owner can delete an admin.")
		return
	}

	if err := s.users.Delete(ctx, userID); err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to delete user.")
		return
	}
	_ = s.sessions.RevokeUser(ctx, userID, nil)

	writeJSON(w, http.StatusOK, publicUser(target))
}

// handleUsersImportFromPlex is ported from Seerr's
// server/routes/user/index.ts '/import-from-plex' (MIT).
//
// Deviation (wiki rule 1): Seerr always uses a hardcoded "owner" user
// (id === 1)'s Plex token. Castrarium has no single hardcoded owner id, so
// it uses the requesting admin's own linked Plex token instead.
//
// Deviation (wiki rule 1): Seerr also checks that the Plex account has
// library access on the configured server (checkUserAccess), which needs
// Settings > Media Servers' machineId - that page doesn't exist yet
// (#29/#30), so friends are imported directly from the Plex friends list
// without that check.
//
// Deviation (wiki rule 1): new Plex-linked users are created with
// Permissions: 0 - there's no default-permissions setting yet to draw
// from.
func (s *Server) handleUsersImportFromPlex(w http.ResponseWriter, r *http.Request) {
	requester, ok := s.requireUser(w, r)
	if !ok {
		return
	}

	if requester.PlexToken == nil || *requester.PlexToken == "" {
		writeError(w, http.StatusBadRequest, "Your account has no linked Plex token to import friends with.")
		return
	}

	var body struct {
		PlexIDs []string `json:"plexIds"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)

	friends, err := auth.GetFriends(*requester.PlexToken)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to fetch Plex friends.")
		return
	}

	wantsID := func(id string) bool {
		if len(body.PlexIDs) == 0 {
			return true
		}
		for _, want := range body.PlexIDs {
			if want == id {
				return true
			}
		}
		return false
	}

	ctx := r.Context()
	defaultPerms := int64(0)
	if us, err := s.settings.GetUserSettings(ctx); err == nil {
		defaultPerms = us.DefaultPermissions
	}
	created := make([]map[string]any, 0)
	refreshed := 0
	for _, friend := range friends {
		if friend.Email == "" {
			continue
		}

		existing, err := s.users.GetByPlexID(ctx, friend.ID)
		if err != nil {
			existing, err = s.users.GetByEmail(ctx, friend.Email)
		}

		if err == nil && existing != nil {
			username := friend.Username
			thumb := friend.Thumb
			if existing.PlexID == nil {
				plexID := friend.ID
				_ = s.users.UpdatePlexIdentity(ctx, existing.ID, &plexID, &username, nil, &thumb)
			} else {
				_ = s.users.UpdatePlexIdentity(ctx, existing.ID, existing.PlexID, &username, existing.PlexToken, &thumb)
			}
			refreshed++
			continue
		}

		if !wantsID(friend.ID) {
			continue
		}

		plexID := friend.ID
		username := friend.Username
		thumb := friend.Thumb
		newUser := &user.User{
			Email:        friend.Email,
			DisplayName:  friend.Title,
			PlexID:       &plexID,
			PlexUsername: &username,
			PlexToken:    nil,
			Avatar:       &thumb,
			Permissions:  defaultPerms,
		}
		if strings.TrimSpace(newUser.DisplayName) == "" {
			newUser.DisplayName = friend.Username
		}
		if err := s.users.Create(ctx, newUser); err != nil {
			continue
		}
		created = append(created, publicUser(newUser))
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"createdUsers":   created,
		"refreshedUsers": refreshed,
	})
}

// keepIfSelf returns r (keep the caller's own session) when requester
// changed their own account, else nil (revoke every session of the target).
func keepIfSelf(r *http.Request, requesterID, targetID string) *http.Request {
	if requesterID == targetID {
		return r
	}
	return nil
}

// handleUsersResetPasswordLink lets a user manager generate a one-hour
// password-reset link for a user, to hand over out-of-band. This is the
// delivery path while no mailer/notification agent exists: the public
// reset request no longer writes tokens to the server log.
func (s *Server) handleUsersResetPasswordLink(w http.ResponseWriter, r *http.Request) {
	requester, ok := s.requireUser(w, r)
	if !ok {
		return
	}

	ctx := r.Context()
	target, err := s.users.GetByID(ctx, chi.URLParam(r, "userID"))
	if err != nil {
		writeError(w, http.StatusNotFound, "User not found.")
		return
	}
	if !canModifyUser(target, requester) {
		writeError(w, http.StatusForbidden, "You do not have permission to modify this user.")
		return
	}

	token, err := s.resetTokens.Create(ctx, target.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to create a reset link.")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"link":      "/resetpassword/" + token,
		"expiresIn": 3600,
	})
}

// handleUsersSetPassword lets a user manager set another user's password
// directly (Seerr allows this for MANAGE_USERS), signing that user out of
// every session.
func (s *Server) handleUsersSetPassword(w http.ResponseWriter, r *http.Request) {
	requester, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	target, err := s.users.GetByID(ctx, chi.URLParam(r, "userID"))
	if err != nil {
		writeError(w, http.StatusNotFound, "User not found.")
		return
	}
	if !canModifyUser(target, requester) {
		writeError(w, http.StatusForbidden, "You do not have permission to modify this user.")
		return
	}

	var body struct {
		NewPassword string `json:"newPassword"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || len(body.NewPassword) < 8 {
		writeError(w, http.StatusBadRequest, "Password must be at least 8 characters long.")
		return
	}
	hash, err := auth.HashPassword(body.NewPassword)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to update password.")
		return
	}
	if err := s.users.UpdatePasswordHash(ctx, target.ID, hash); err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to update password.")
		return
	}
	_ = s.sessions.RevokeUser(ctx, target.ID, keepIfSelf(r, requester.ID, target.ID))
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
