package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	googleAuthURL     = "https://accounts.google.com/o/oauth2/v2/auth"
	googleTokenURL    = "https://oauth2.googleapis.com/token"
	googleUserinfoURL = "https://openidconnect.googleapis.com/v1/userinfo"
)

// googleClient runs the Google OAuth2 code flow. It never logs tokens,
// authorization codes, or client secrets.
type googleClient struct {
	clientID     string
	clientSecret string
	redirectURI  string
	client       *http.Client
}

// NewGoogleClient returns a Google OAuth client when both the client ID
// and client secret are configured; otherwise it returns nil (the caller
// checks GoogleEnabled). It reads no other environment variables.
func NewGoogleClient(cfg Config) GoogleClient {
	if cfg.GoogleClientID == "" || cfg.GoogleClientSecret == "" {
		return nil
	}
	return &googleClient{
		clientID:     cfg.GoogleClientID,
		clientSecret: cfg.GoogleClientSecret,
		redirectURI:  cfg.GoogleRedirectURI,
		client:       &http.Client{Timeout: 10 * time.Second},
	}
}

// AuthURL returns the Google authorization URL for the given state.
func (c *googleClient) AuthURL(state string) string {
	u, err := url.Parse(googleAuthURL)
	if err != nil {
		// googleAuthURL is a constant valid URL; this cannot happen.
		return googleAuthURL
	}
	q := u.Query()
	q.Set("client_id", c.clientID)
	q.Set("redirect_uri", c.redirectURI)
	q.Set("response_type", "code")
	q.Set("scope", "openid email profile")
	q.Set("state", state)
	q.Set("access_type", "offline")
	u.RawQuery = q.Encode()
	return u.String()
}

type googleTokenResponse struct {
	AccessToken string `json:"access_token"`
}

type googleUserinfoResponse struct {
	Sub           string `json:"sub"`
	Email         string `json:"email"`
	Name          string `json:"name"`
	Picture       string `json:"picture"`
	EmailVerified bool   `json:"email_verified"`
}

// ExchangeCode trades an authorization code for the Google profile.
func (c *googleClient) ExchangeCode(ctx context.Context, code string) (*GoogleUser, error) {
	form := url.Values{}
	form.Set("grant_type", "authorization_code")
	form.Set("code", code)
	form.Set("client_id", c.clientID)
	form.Set("client_secret", c.clientSecret)
	form.Set("redirect_uri", c.redirectURI)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, googleTokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, fmt.Errorf("google: build token request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("google: exchange code: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("google: token exchange failed with status %s", resp.Status)
	}

	var token googleTokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&token); err != nil {
		return nil, fmt.Errorf("google: decode token response: %w", err)
	}
	if token.AccessToken == "" {
		return nil, fmt.Errorf("google: token response missing access_token")
	}

	userReq, err := http.NewRequestWithContext(ctx, http.MethodGet, googleUserinfoURL, nil)
	if err != nil {
		return nil, fmt.Errorf("google: build userinfo request: %w", err)
	}
	userReq.Header.Set("Authorization", "Bearer "+token.AccessToken)

	userResp, err := c.client.Do(userReq)
	if err != nil {
		return nil, fmt.Errorf("google: fetch userinfo: %w", err)
	}
	defer userResp.Body.Close()
	if userResp.StatusCode != http.StatusOK {
		// Drain the body so the connection can be reused; the body is
		// not included in the error.
		_, _ = io.Copy(io.Discard, userResp.Body)
		return nil, fmt.Errorf("google: userinfo request failed with status %s", userResp.Status)
	}

	var info googleUserinfoResponse
	if err := json.NewDecoder(userResp.Body).Decode(&info); err != nil {
		return nil, fmt.Errorf("google: decode userinfo response: %w", err)
	}
	if info.Sub == "" || info.Email == "" {
		return nil, fmt.Errorf("google: userinfo response missing sub or email")
	}

	return &GoogleUser{
		Sub:           info.Sub,
		Email:         info.Email,
		Name:          info.Name,
		Picture:       info.Picture,
		EmailVerified: info.EmailVerified,
	}, nil
}
