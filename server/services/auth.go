package services

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/commandlinecoding/elephant/server/models"
	"github.com/commandlinecoding/elephant/server/repository"
	"github.com/jackc/pgx/v5"
)

type AuthService struct {
	repo *repository.UserRepository
}

func NewAuthService() *AuthService {
	return &AuthService{repo: repository.NewUserRepository()}
}

// MaxDeviceNameLength is the longest device name kept; longer ones are cut.
const MaxDeviceNameLength = 60

// CleanDeviceName trims a device name sent by an app and cuts it to length. It
// is only shown back to the same person, but still comes from the client.
func CleanDeviceName(name string) string {
	name = strings.Join(strings.Fields(name), " ")
	if r := []rune(name); len(r) > MaxDeviceNameLength {
		name = string(r[:MaxDeviceNameLength])
	}
	return name
}

// StartSession issues tokens for a new signed-in device and records it.
func (s *AuthService) StartSession(ctx context.Context, userID, deviceName string) (*TokenPair, error) {
	pairs, err := GenerateTokenPair(userID)
	if err != nil {
		return nil, errors.New("failed to issue tokens")
	}
	expiry := time.Now().Add(7 * 24 * time.Hour)
	if err := repository.NewRefreshTokenRepository().StoreSessionToken(
		ctx, userID, pairs.SessionID, CleanDeviceName(deviceName), HashToken(pairs.RefreshToken), expiry,
	); err != nil {
		return nil, errors.New("failed to securely record login token metrics")
	}
	return pairs, nil
}

// StartDeviceSession is StartSession for a device that was linked to the
// account: its session belongs to that device.
func (s *AuthService) StartDeviceSession(ctx context.Context, userID, deviceName string, device int) (*TokenPair, error) {
	pairs, err := GenerateTokenPair(userID)
	if err != nil {
		return nil, errors.New("failed to issue tokens")
	}
	expiry := time.Now().Add(7 * 24 * time.Hour)
	if err := repository.NewRefreshTokenRepository().StoreDeviceSessionToken(
		ctx, userID, pairs.SessionID, CleanDeviceName(deviceName), HashToken(pairs.RefreshToken), expiry, device,
	); err != nil {
		return nil, errors.New("failed to securely record login token metrics")
	}
	return pairs, nil
}

func (s *AuthService) Login(ctx context.Context, username, password, deviceName string) (*models.User, *TokenPair, error) {
	username = strings.ToLower(strings.TrimSpace(username))

	user, err := s.repo.FindByUsername(ctx, username)
	if err != nil {
		return nil, nil, errors.New("invalid username or password credentials")
	}

	match, err := VerifyPassword(password, user.PasswordHash)
	if errors.Is(err, ErrServerBusy) {
		return nil, nil, err
	}
	if err != nil || !match {
		return nil, nil, errors.New("invalid username or password credentials")
	}

	// With two-step sign-in on, the password alone isn't enough: no tokens
	// yet, only a short challenge to answer with a code.
	on, err := repository.NewTwoFactorRepository().Enabled(ctx, user.ID)
	if err != nil {
		return nil, nil, errors.New("failed to check two-step sign-in")
	}
	if on {
		challenge, err := newChallenge(user.ID)
		if err != nil {
			return nil, nil, errors.New("failed to issue tokens")
		}
		return nil, nil, &TwoFactorRequiredError{Challenge: challenge}
	}

	pairs, err := s.StartSession(ctx, user.ID, deviceName)
	if err != nil {
		return nil, nil, err
	}
	return user, pairs, nil
}

// The reasons a refresh token is refused. Any other error from Refresh is the
// server's trouble, and the token may still be good.
var (
	ErrRefreshInvalid = errors.New("invalid or altered refresh token payload")
	ErrRefreshRevoked = errors.New("refresh token expired or revoked")
)

func (s *AuthService) Refresh(ctx context.Context, oldRefreshToken, deviceName string) (*TokenPair, error) {
	uid, err := ParseRefreshToken(oldRefreshToken)
	if err != nil {
		return nil, ErrRefreshInvalid
	}

	tokenRepo := repository.NewRefreshTokenRepository()
	oldHash := HashToken(oldRefreshToken)

	dbUID, sessionID, err := tokenRepo.GetValidToken(ctx, oldHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrRefreshRevoked
	}
	if err != nil {
		return nil, fmt.Errorf("failed to check the refresh token: %w", err)
	}
	if dbUID != uid {
		return nil, ErrRefreshRevoked
	}

	// The database knows the session, even for a token issued before
	// sessions existed.
	newPairs, err := GenerateSessionTokens(uid, sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to regenerate token chain: %w", err)
	}

	newHash := HashToken(newPairs.RefreshToken)
	newExpiry := time.Now().Add(7 * 24 * time.Hour)
	ok, err := tokenRepo.Rotate(ctx, oldHash, newHash, newExpiry, CleanDeviceName(deviceName))
	if err != nil {
		return nil, fmt.Errorf("failed to process rotated token registration: %w", err)
	}
	if !ok {
		// Signed out, or used a second time, between the check and now.
		return nil, ErrRefreshRevoked
	}

	return newPairs, nil
}
