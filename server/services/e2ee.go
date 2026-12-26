package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/commandlinecoding/elephant/server/config"
	"github.com/commandlinecoding/elephant/server/models"
	"github.com/commandlinecoding/elephant/server/repository"
)

// ErrWrongPassword wraps a password check that didn't pass.
var ErrWrongPassword = errors.New("password check failed")

// passwordError says what was wrong while still matching ErrWrongPassword.
type passwordError string

func (e passwordError) Error() string        { return string(e) }
func (e passwordError) Is(target error) bool { return target == ErrWrongPassword }

type E2EEService struct {
	repo *repository.E2EERepository
}

func NewE2EEService() *E2EEService {
	return &E2EEService{repo: repository.NewE2EERepository()}
}

func (s *E2EEService) UploadKeys(ctx context.Context, uid string, req models.UploadKeysReq) error {
	if req.DeviceID == "" || req.IdentityKey == "" || req.SignedPrekey == "" || req.Signature == "" {
		return errors.New("missing core payload parameters for prekey bundle submission")
	}
	return s.repo.SaveDeviceKeys(ctx, uid, req)
}

func (s *E2EEService) GetBundle(ctx context.Context, targetUID, deviceID string) (*models.PrekeyBundle, error) {
	if deviceID == "" {
		deviceID = "main"
	}
	return s.repo.FetchBundle(ctx, targetUID, deviceID)
}

// GetBundles returns a bundle for each of the user's devices.
func (s *E2EEService) GetBundles(ctx context.Context, targetUID string) ([]models.PrekeyBundle, error) {
	return s.repo.FetchBundles(ctx, targetUID)
}

func (s *E2EEService) CheckKeysExhaustion(ctx context.Context, uid string, deviceID string) (int, bool, error) {
	count, err := s.repo.GetOTPCount(ctx, uid, deviceID)
	if err != nil {
		return 0, false, err
	}
	return count, count < 10, nil
}

func (s *E2EEService) SetVerification(ctx context.Context, uid string, req models.VerifyContactReq) error {
	if req.VerifiedUserID == "" {
		return errors.New("target verified_user_id is required")
	}
	if uid == req.VerifiedUserID {
		return errors.New("cannot verify own user identity")
	}
	return s.repo.SetVerificationStatus(ctx, uid, req.VerifiedUserID, req.IsVerified)
}

func (s *E2EEService) GetVerification(ctx context.Context, uid, targetUID string) (*models.VerificationStatusResp, error) {
	if targetUID == "" {
		return nil, errors.New("target user_id is required")
	}
	isVerified, err := s.repo.GetVerificationStatus(ctx, uid, targetUID)
	if err != nil {
		return nil, err
	}

	return &models.VerificationStatusResp{
		UserID:         uid,
		VerifiedUserID: targetUID,
		IsVerified:     isVerified,
	}, nil
}

// ResetKeys wipes the keys of one device of the account, after the person
// proves who they are with their password.
func (s *E2EEService) ResetKeys(ctx context.Context, uid string, password string, device int) error {

	var passwordHash string
	query := `SELECT password_hash FROM users WHERE id = $1::uuid;`
	err := config.DB.QueryRow(ctx, query, uid).Scan(&passwordHash)
	if err != nil {
		return fmt.Errorf("couldn't load the account: %w", err)
	}

	if passwordHash != "" {
		if password == "" {
			return passwordError("password required for re-authentication")
		}

		match, err := VerifyPassword(password, passwordHash)
		if errors.Is(err, ErrServerBusy) {
			return err
		}
		if err != nil || !match {
			return passwordError("invalid password re-authentication attempt")
		}
	}

	return s.repo.ResetUserKeys(ctx, uid, device)
}
