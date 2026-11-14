package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"golang.org/x/crypto/bcrypt"

	"github.com/hopealbert/ruqqy/shared/apierr"
	"github.com/hopealbert/ruqqy/shared/auth"
	"github.com/hopealbert/ruqqy/shared/tracking"
)

// fieldError is one entry of a VALIDATION_FAILED details array.
type fieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// writeValidationError writes a 400 VALIDATION_FAILED envelope.
func writeValidationError(w http.ResponseWriter, details []fieldError) {
	apierr.WriteError(w, apierr.CodeValidationFailed, "validation failed", http.StatusBadRequest, details)
}

// decodeJSONBody decodes a JSON request body with unknown fields rejected.
// On failure it writes a 400 VALIDATION_FAILED and returns false.
func decodeJSONBody(w http.ResponseWriter, r *http.Request, dst any) bool {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		msg := err.Error()
		if errors.Is(err, io.EOF) {
			msg = "request body is required"
		}
		writeValidationError(w, []fieldError{{Field: "body", Message: msg}})
		return false
	}
	// Reject a body holding more than one JSON value.
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		writeValidationError(w, []fieldError{{Field: "body", Message: "request body must contain a single JSON object"}})
		return false
	}
	return true
}

// writeStoreError maps a store sentinel error to the API error envelope.
// Anything unrecognised is a 500 (logged, details never leaked).
func (s *Server) writeStoreError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		apierr.WriteError(w, apierr.CodeNotFound, "not found", http.StatusNotFound, nil)
	case errors.Is(err, ErrConflict):
		apierr.WriteError(w, apierr.CodeConflict, "conflict", http.StatusConflict, nil)
	case errors.Is(err, ErrInvalidCredentials):
		apierr.WriteError(w, apierr.CodeUnauthenticated, "invalid credentials", http.StatusUnauthorized, nil)
	case errors.Is(err, ErrUnverified):
		apierr.WriteError(w, apierr.CodeForbidden, "email not verified", http.StatusForbidden, nil)
	case errors.Is(err, ErrInvalidToken), errors.Is(err, ErrTokenReuse):
		apierr.WriteError(w, apierr.CodeUnauthenticated, "invalid or expired token", http.StatusUnauthorized, nil)
	default:
		s.Log.Error("store error", "error", err)
		apierr.WriteError(w, apierr.CodeInternal, "internal error", http.StatusInternalServerError, nil)
	}
}

// authTokens is the token pair returned by sign-in, refresh and Google
// callback, in the body as well as in httpOnly cookies.
type authTokens struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
}

// newSession mints an access token + a fresh refresh-token family for the
// user, sets the token cookies and returns the body payload. On failure
// it writes a 500 and returns false.
//
// The access token's enrolled[] claim is loaded from the learning
// service (loadEnrolled): any learning failure degrades to [] and
// never fails the session — the claim refreshes at the next refresh.
// Signup does NOT use this path for a fresh user (it issues no tokens);
// Google callback does, for an existing-or-just-created user, and a
// just-created Google user has no enrolments, so the call returns [].
func (s *Server) newSession(ctx context.Context, w http.ResponseWriter, r *http.Request, user *User) (*authTokens, bool) {
	staff, err := s.Store.UserIsStaff(ctx, user.ID)
	if err != nil {
		s.Log.Error("staff lookup failed", "error", err, "user", user.ID)
		apierr.WriteError(w, apierr.CodeInternal, "internal error", http.StatusInternalServerError, nil)
		return nil, false
	}
	grants, err := s.loadGrants(ctx, user.ID)
	if err != nil {
		s.Log.Error("grants lookup failed", "error", err, "user", user.ID)
		apierr.WriteError(w, apierr.CodeInternal, "internal error", http.StatusInternalServerError, nil)
		return nil, false
	}
	access, err := IssueAccessToken(user, staff, s.loadEnrolled(ctx, user.ID), grants, s.Cfg.JWTSecret)
	if err != nil {
		s.Log.Error("access token issue failed", "error", err, "user", user.ID)
		apierr.WriteError(w, apierr.CodeInternal, "internal error", http.StatusInternalServerError, nil)
		return nil, false
	}
	family, err := NewTokenFamily()
	if err != nil {
		s.Log.Error("token family generation failed", "error", err, "user", user.ID)
		apierr.WriteError(w, apierr.CodeInternal, "internal error", http.StatusInternalServerError, nil)
		return nil, false
	}
	refresh, err := s.Store.CreateRefreshToken(ctx, user.ID, family, deviceLabel(r), RefreshTokenTTL)
	if err != nil {
		s.Log.Error("refresh token creation failed", "error", err, "user", user.ID)
		apierr.WriteError(w, apierr.CodeInternal, "internal error", http.StatusInternalServerError, nil)
		return nil, false
	}
	s.setTokenCookies(w, access, refresh)
	return &authTokens{
		AccessToken:  access,
		TokenType:    "Bearer",
		ExpiresIn:    int(AccessTokenTTL.Seconds()),
		RefreshToken: refresh,
	}, true
}

// deviceLabel is the request's User-Agent truncated to 200 characters.
func deviceLabel(r *http.Request) string {
	ua := []rune(r.UserAgent())
	if len(ua) > 200 {
		ua = ua[:200]
	}
	return string(ua)
}

// readRefreshToken returns the presented refresh token: the httpOnly
// "refresh_token" cookie first, else a {"refresh_token": "..."} JSON body.
// The body is read once, only on the refresh/sign-out endpoints.
func (s *Server) readRefreshToken(r *http.Request) string {
	if c, err := r.Cookie(RefreshCookieName); err == nil && c.Value != "" {
		return c.Value
	}
	var body struct {
		RefreshToken string `json:"refresh_token"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	return body.RefreshToken
}

// sendVerificationEmail issues a fresh email-verification token for the
// user and sends the link. Mail failures are logged, never fatal — the
// auth flow completes even when email is unconfigured or fails.
func (s *Server) sendVerificationEmail(ctx context.Context, user *User) {
	raw, err := s.Store.IssueVerificationToken(ctx, "verify:"+user.ID, "email_verification", VerifyTokenTTL)
	if err != nil {
		s.Log.Error("verification token issue failed", "error", err, "user", user.ID)
		return
	}
	if s.Mailer == nil {
		s.Log.Info("mailer not configured; verification link not sent", "user", user.ID)
		return
	}
	name := user.Email
	if user.Name != nil && *user.Name != "" {
		name = *user.Name
	}
	link := s.Cfg.FrontendURL + "/verify-email?token=" + raw
	if err := s.Mailer.SendVerificationEmail(ctx, user.Email, name, link); err != nil {
		s.Log.Error("verification email failed", "error", err, "user", user.ID)
	}
}

// markVerifiedViaToken flips a user to verified by issuing and immediately
// consuming an email-verification token (used for Google sign-in, where
// Google itself proves the email). Returns the verified user.
func (s *Server) markVerifiedViaToken(ctx context.Context, userID string) (*User, error) {
	raw, err := s.Store.IssueVerificationToken(ctx, "verify:"+userID, "email_verification", VerifyTokenTTL)
	if err != nil {
		return nil, err
	}
	// No browser verification here (Google proved the email), so
	// there is no tracking context to forward — the user.verified
	// event records with the email only.
	return s.Store.VerifyEmail(ctx, raw, tracking.Context{})
}

// Signup creates a user and emails a verification link. Duplicate
// email/username surfaces as 409 CONFLICT. Signup issues no tokens,
// so it never calls the learning service: a brand-new user has no
// enrolments, and enrolled[] is first loaded at signin.
func (s *Server) Signup(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email    string  `json:"email"`
		Username *string `json:"username"`
		Name     *string `json:"name"`
		Password string  `json:"password"`
	}
	if !decodeJSONBody(w, r, &body) {
		return
	}
	var details []fieldError
	if err := ValidateEmail(body.Email); err != nil {
		details = append(details, fieldError{Field: "email", Message: err.Error()})
	}
	if err := ValidatePassword(body.Password); err != nil {
		details = append(details, fieldError{Field: "password", Message: err.Error()})
	}
	username := body.Username
	if username != nil && *username == "" {
		username = nil
	}
	if username != nil {
		if err := ValidateUsername(*username); err != nil {
			details = append(details, fieldError{Field: "username", Message: err.Error()})
		}
	}
	if len(details) > 0 {
		writeValidationError(w, details)
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(body.Password), BcryptCost)
	if err != nil {
		s.Log.Error("password hash failed", "error", err)
		apierr.WriteError(w, apierr.CodeInternal, "internal error", http.StatusInternalServerError, nil)
		return
	}
	hashStr := string(hash)
	user, err := s.Store.CreateUser(r.Context(), CreateUserInput{
		Email:        body.Email,
		Username:     username,
		Name:         body.Name,
		PasswordHash: &hashStr,
	})
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	s.sendVerificationEmail(r.Context(), user)
	apierr.WriteData(w, http.StatusCreated, user)
}

// VerifyEmail consumes an email-verification token and returns the
// verified user. Tracking is the browser's tracking context
// (_fbp/_fbc cookies, fbclid, IP, UA) forwarded by the BFF, so the
// server CompleteRegistration carries it. The response also carries
// the deterministic CAPI event_id for the verification —
// tracking.EventID("user.verified", user.ID) — the SAME event_id
// the browser must fire, so Meta deduplicates the pair.
func (s *Server) VerifyEmail(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Token    string           `json:"token"`
		Tracking tracking.Context `json:"tracking,omitempty"`
	}
	if !decodeJSONBody(w, r, &body) {
		return
	}
	if body.Token == "" {
		writeValidationError(w, []fieldError{{Field: "token", Message: "token is required"}})
		return
	}
	user, err := s.Store.VerifyEmail(r.Context(), body.Token, body.Tracking)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	apierr.WriteData(w, http.StatusOK, VerifyEmailResponse{User: *user, EventID: tracking.EventID("user.verified", user.ID)})
}

// ResendVerification re-sends the verification email. Unknown emails and
// already-verified accounts get the same empty 200 and no email, so the
// endpoint never reveals whether an account exists.
func (s *Server) ResendVerification(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email string `json:"email"`
	}
	if !decodeJSONBody(w, r, &body) {
		return
	}
	if err := ValidateEmail(body.Email); err != nil {
		writeValidationError(w, []fieldError{{Field: "email", Message: err.Error()}})
		return
	}
	user, err := s.Store.GetUserByIdentifier(r.Context(), body.Email)
	if err != nil || user.EmailVerifiedAt != nil {
		// Not found or already verified: same empty 200, no email sent.
		apierr.WriteData(w, http.StatusOK, map[string]any{})
		return
	}
	s.sendVerificationEmail(r.Context(), user)
	apierr.WriteData(w, http.StatusOK, map[string]any{})
}

// Signin authenticates by email or username. Existence is never revealed:
// unknown identifiers and wrong passwords are both 401.
func (s *Server) Signin(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Identifier string `json:"identifier"`
		Password   string `json:"password"`
	}
	if !decodeJSONBody(w, r, &body) {
		return
	}
	if body.Identifier == "" || body.Password == "" {
		writeValidationError(w, []fieldError{{Field: "body", Message: "identifier and password are required"}})
		return
	}
	user, err := s.Store.GetUserByIdentifier(r.Context(), body.Identifier)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			apierr.WriteError(w, apierr.CodeUnauthenticated, "invalid credentials", http.StatusUnauthorized, nil)
			return
		}
		s.writeStoreError(w, err)
		return
	}
	if user.PasswordHash == nil ||
		bcrypt.CompareHashAndPassword([]byte(*user.PasswordHash), []byte(body.Password)) != nil {
		apierr.WriteError(w, apierr.CodeUnauthenticated, "invalid credentials", http.StatusUnauthorized, nil)
		return
	}
	if user.EmailVerifiedAt == nil {
		apierr.WriteError(w, apierr.CodeForbidden, "email not verified", http.StatusForbidden, nil)
		return
	}
	tokens, ok := s.newSession(r.Context(), w, r, user)
	if !ok {
		return
	}
	apierr.WriteData(w, http.StatusOK, tokens)
}

// Refresh rotates the presented refresh token and returns a fresh pair.
func (s *Server) Refresh(w http.ResponseWriter, r *http.Request) {
	raw := s.readRefreshToken(r)
	if raw == "" {
		apierr.WriteError(w, apierr.CodeUnauthenticated, "refresh token required", http.StatusUnauthorized, nil)
		return
	}
	newRaw, userID, err := s.Store.RotateRefreshToken(r.Context(), raw)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	user, err := s.Store.GetUserByID(r.Context(), userID)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	staff, err := s.Store.UserIsStaff(r.Context(), user.ID)
	if err != nil {
		s.Log.Error("staff lookup failed", "error", err, "user", user.ID)
		apierr.WriteError(w, apierr.CodeInternal, "internal error", http.StatusInternalServerError, nil)
		return
	}
	grants, err := s.loadGrants(r.Context(), user.ID)
	if err != nil {
		s.Log.Error("grants lookup failed", "error", err, "user", user.ID)
		apierr.WriteError(w, apierr.CodeInternal, "internal error", http.StatusInternalServerError, nil)
		return
	}
	// The enrolled[] claim is reloaded from learning on every refresh,
	// so a new enrolment (e.g. from a completed checkout) appears in
	// the claim as soon as the frontend refreshes the token.
	access, err := IssueAccessToken(user, staff, s.loadEnrolled(r.Context(), user.ID), grants, s.Cfg.JWTSecret)
	if err != nil {
		s.Log.Error("access token issue failed", "error", err, "user", user.ID)
		apierr.WriteError(w, apierr.CodeInternal, "internal error", http.StatusInternalServerError, nil)
		return
	}
	s.setTokenCookies(w, access, newRaw)
	apierr.WriteData(w, http.StatusOK, &authTokens{
		AccessToken:  access,
		TokenType:    "Bearer",
		ExpiresIn:    int(AccessTokenTTL.Seconds()),
		RefreshToken: newRaw,
	})
}

// Signout revokes sessions. It is idempotent: with no usable token it
// still returns 200. Body may be {} or {"all_devices": bool}; the refresh
// token comes from the cookie first, else the body.
func (s *Server) Signout(w http.ResponseWriter, r *http.Request) {
	var body struct {
		RefreshToken string `json:"refresh_token"`
		AllDevices   bool   `json:"all_devices"`
	}
	if raw, err := io.ReadAll(r.Body); err == nil && len(raw) > 0 {
		// Decode leniently: a malformed sign-out body is not an error,
		// the endpoint stays idempotent.
		_ = json.Unmarshal(raw, &body)
	}
	refresh := body.RefreshToken
	if c, err := r.Cookie(RefreshCookieName); err == nil && c.Value != "" {
		refresh = c.Value
	}

	// Resolve the caller from a valid Bearer access token, if present.
	var bearerUserID string
	if token, ok := auth.ParseBearer(r); ok {
		if verified, err := auth.VerifyHS256(token, s.Cfg.JWTSecret); err == nil {
			bearerUserID = verified.Sub
		}
	}

	ctx := r.Context()
	switch {
	case body.AllDevices:
		switch {
		case bearerUserID != "":
			_ = s.Store.RevokeAllRefreshTokens(ctx, bearerUserID)
		case refresh != "":
			// The store has no resolve-by-refresh-token lookup, so
			// identify the user by rotating the presented token (which
			// revokes it) and then revoking the whole family set
			// including the just-issued token.
			if _, userID, err := s.Store.RotateRefreshToken(ctx, refresh); err == nil {
				_ = s.Store.RevokeAllRefreshTokens(ctx, userID)
			}
		}
	case refresh != "":
		_ = s.Store.RevokeRefreshToken(ctx, refresh)
	case bearerUserID != "":
		_ = s.Store.RevokeAllRefreshTokens(ctx, bearerUserID)
	}
	s.clearTokenCookies(w)
	apierr.WriteData(w, http.StatusOK, map[string]any{})
}

// ForgotPassword issues a password-reset email when the account exists.
// It always returns the same empty 200 so it never reveals existence.
func (s *Server) ForgotPassword(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email string `json:"email"`
	}
	if !decodeJSONBody(w, r, &body) {
		return
	}
	if err := ValidateEmail(body.Email); err != nil {
		writeValidationError(w, []fieldError{{Field: "email", Message: err.Error()}})
		return
	}
	user, err := s.Store.GetUserByIdentifier(r.Context(), body.Email)
	if err == nil {
		raw, err := s.Store.IssueVerificationToken(r.Context(), "reset:"+user.ID, "password_reset", ResetTokenTTL)
		if err != nil {
			s.Log.Error("reset token issue failed", "error", err, "user", user.ID)
		} else if s.Mailer != nil {
			name := user.Email
			if user.Name != nil && *user.Name != "" {
				name = *user.Name
			}
			link := s.Cfg.FrontendURL + "/reset-password?token=" + raw
			if err := s.Mailer.SendPasswordResetEmail(r.Context(), user.Email, name, link); err != nil {
				s.Log.Error("password reset email failed", "error", err, "user", user.ID)
			}
		}
	}
	apierr.WriteData(w, http.StatusOK, map[string]any{})
}

// ResetPassword consumes a password-reset token and sets a new password.
// A bad/expired/used token is a 400 VALIDATION_FAILED, not a 401.
func (s *Server) ResetPassword(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Token    string `json:"token"`
		Password string `json:"password"`
	}
	if !decodeJSONBody(w, r, &body) {
		return
	}
	var details []fieldError
	if body.Token == "" {
		details = append(details, fieldError{Field: "token", Message: "token is required"})
	}
	if err := ValidatePassword(body.Password); err != nil {
		details = append(details, fieldError{Field: "password", Message: err.Error()})
	}
	if len(details) > 0 {
		writeValidationError(w, details)
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(body.Password), BcryptCost)
	if err != nil {
		s.Log.Error("password hash failed", "error", err)
		apierr.WriteError(w, apierr.CodeInternal, "internal error", http.StatusInternalServerError, nil)
		return
	}
	if _, err := s.Store.ResetPassword(r.Context(), body.Token, string(hash)); err != nil {
		if errors.Is(err, ErrInvalidToken) {
			writeValidationError(w, []fieldError{{Field: "token", Message: "invalid or expired token"}})
			return
		}
		s.writeStoreError(w, err)
		return
	}
	apierr.WriteData(w, http.StatusOK, map[string]any{})
}

// GoogleStart begins the Google OAuth2 flow: a random state is stored in
// a short-lived cookie and the user is redirected to Google.
func (s *Server) GoogleStart(w http.ResponseWriter, r *http.Request) {
	if s.Google == nil {
		apierr.WriteError(w, apierr.CodeNotImplemented, "google sign-in is not configured", http.StatusNotImplemented, nil)
		return
	}
	state, err := NewVerificationToken()
	if err != nil {
		s.Log.Error("oauth state generation failed", "error", err)
		apierr.WriteError(w, apierr.CodeInternal, "internal error", http.StatusInternalServerError, nil)
		return
	}
	s.setOAuthStateCookie(w, state)
	http.Redirect(w, r, s.Google.AuthURL(state), http.StatusFound)
}

// GoogleCallback completes the Google OAuth2 flow: it verifies state,
// exchanges the code for a profile, finds or creates the user (Google
// proves the email, so the account is marked verified), links the Google
// account and signs the user in like Signin.
func (s *Server) GoogleCallback(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	state := r.URL.Query().Get("state")
	if code == "" || state == "" {
		writeValidationError(w, []fieldError{{Field: "body", Message: "code and state are required"}})
		return
	}
	stateCookie, err := r.Cookie(OAuthStateCookieName)
	if err != nil || stateCookie.Value == "" || stateCookie.Value != state {
		writeValidationError(w, []fieldError{{Field: "state", Message: "invalid oauth state"}})
		return
	}
	if s.Google == nil {
		apierr.WriteError(w, apierr.CodeNotImplemented, "google sign-in is not configured", http.StatusNotImplemented, nil)
		return
	}
	profile, err := s.Google.ExchangeCode(r.Context(), code)
	if err != nil {
		s.Log.Error("google code exchange failed", "error", err)
		apierr.WriteError(w, apierr.CodeUnauthenticated, "google sign-in failed", http.StatusUnauthorized, nil)
		return
	}
	if profile == nil || profile.Sub == "" || profile.Email == "" {
		writeValidationError(w, []fieldError{{Field: "email", Message: "google did not return an email address"}})
		return
	}

	ctx := r.Context()
	user, err := s.Store.GetUserByOAuthAccount(ctx, "google", profile.Sub)
	if err != nil && !errors.Is(err, ErrNotFound) {
		s.writeStoreError(w, err)
		return
	}
	if err != nil { // no linked Google account yet
		user, err = s.Store.GetUserByIdentifier(ctx, profile.Email)
		if err != nil && !errors.Is(err, ErrNotFound) {
			s.writeStoreError(w, err)
			return
		}
		if err != nil { // brand-new user
			var name *string
			if profile.Name != "" {
				name = &profile.Name
			}
			user, err = s.Store.CreateUser(ctx, CreateUserInput{
				Email:        profile.Email,
				Username:     nil,
				Name:         name,
				PasswordHash: nil,
			})
			if err != nil {
				s.writeStoreError(w, err)
				return
			}
		}
	}
	// Google proves the email: mark the account verified if it is not.
	if user.EmailVerifiedAt == nil {
		verified, err := s.markVerifiedViaToken(ctx, user.ID)
		if err != nil {
			s.writeStoreError(w, err)
			return
		}
		user = verified
	}
	if err := s.Store.LinkOAuthAccount(ctx, user.ID, "google", profile.Sub, nil, nil, nil); err != nil {
		s.writeStoreError(w, err)
		return
	}
	if _, ok := s.newSession(ctx, w, r, user); !ok {
		return
	}
	// Browser flow: Google redirected the user's browser here, so finish
	// with a redirect to the frontend (which reads the session from the
	// httpOnly cookies set above) instead of a JSON body — a 200 JSON page
	// would strand the user on the gateway origin. In local development
	// the frontend and gateway share the localhost host, so the cookies
	// set here reach the frontend; in production the frontend must share
	// the gateway's parent domain (see docs/CUTOVER-RUNBOOK.md §5).
	http.Redirect(w, r, s.Cfg.FrontendURL+"/dashboard", http.StatusFound)
}
