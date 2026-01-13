package github

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// AppConfig holds the configuration for GitHub App authentication
type AppConfig struct {
	APIBaseURL     string
	AppID          string
	InstallationID string
	PrivateKeyPath string
	EnterpriseName string
	LogLevel       string
}

// InstallationToken represents a GitHub App installation token response
type InstallationToken struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
}

// GenerateJWT creates a JWT token for GitHub App authentication
func GenerateJWT(appID string, privateKeyPath string) (string, error) {
	// Read the private key from file
	privateKeyBytes, err := os.ReadFile(privateKeyPath)
	if err != nil {
		return "", fmt.Errorf("failed to read private key file: %w", err)
	}

	// Parse the private key
	privateKey, err := jwt.ParseRSAPrivateKeyFromPEM(privateKeyBytes)
	if err != nil {
		return "", fmt.Errorf("failed to parse private key: %w", err)
	}

	// Create the JWT claims
	now := time.Now()
	claims := jwt.RegisteredClaims{
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(10 * time.Minute)),
		Issuer:    appID,
	}

	// Create the token
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)

	// Sign the token with the private key
	signedToken, err := token.SignedString(privateKey)
	if err != nil {
		return "", fmt.Errorf("failed to sign JWT: %w", err)
	}

	return signedToken, nil
}

// GetInstallationToken exchanges a JWT for an installation access token
func GetInstallationToken(apiBaseURL, jwtToken, installationID string) (string, error) {
	// Construct the API endpoint
	// For github.com: https://api.github.com/app/installations/{installation_id}/access_tokens
	// For GHES: https://ghes.example.com/api/v3/app/installations/{installation_id}/access_tokens
	var apiURL string
	if apiBaseURL == "" || apiBaseURL == "https://api.github.com" {
		apiURL = fmt.Sprintf("https://api.github.com/app/installations/%s/access_tokens", installationID)
	} else {
		// Remove trailing slash if present
		if apiBaseURL[len(apiBaseURL)-1] == '/' {
			apiBaseURL = apiBaseURL[:len(apiBaseURL)-1]
		}
		apiURL = fmt.Sprintf("%s/app/installations/%s/access_tokens", apiBaseURL, installationID)
	}

	// Create the HTTP request
	req, err := http.NewRequest("POST", apiURL, bytes.NewBuffer([]byte("{}")))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", jwtToken))
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")

	// Make the request
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	// Read the response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	// Check for errors
	if resp.StatusCode != http.StatusCreated {
		return "", fmt.Errorf("failed to get installation token (status %d): %s", resp.StatusCode, string(body))
	}

	// Parse the response
	var tokenResp InstallationToken
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return "", fmt.Errorf("failed to parse response: %w", err)
	}

	return tokenResp.Token, nil
}

// GetAppInstallationToken is a convenience function that generates a JWT and exchanges it for an installation token
func GetAppInstallationToken(config AppConfig) (string, error) {
	// Generate JWT
	jwtToken, err := GenerateJWT(config.AppID, config.PrivateKeyPath)
	if err != nil {
		return "", fmt.Errorf("failed to generate JWT: %w", err)
	}

	// Exchange JWT for installation token
	installationToken, err := GetInstallationToken(config.APIBaseURL, jwtToken, config.InstallationID)
	if err != nil {
		return "", fmt.Errorf("failed to get installation token: %w", err)
	}

	// Log the token if log level is set to verbose or debug
	if config.LogLevel == "verbose" || config.LogLevel == "debug" {
		log.Printf("[DEBUG] Generated installation token: %s", installationToken)
	}

	return installationToken, nil
}
