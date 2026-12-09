package mutations

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"saas-go/internal/application/dto"
	domainerrors "saas-go/internal/domain/errors"

	"golang.org/x/crypto/bcrypt"
)

// Use a bcrypt hash at the registration cost even when the account is unavailable.
const dummyPasswordHash = "$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy"

func (s *User) Login(ctx context.Context, input dto.LoginInput) (dto.UserSummary, error) {
	username := strings.TrimSpace(input.Username)
	if username == "" || utf8.RuneCountInString(username) > 50 || input.Password == "" || len(input.Password) > 72 {
		return dto.UserSummary{}, domainerrors.ErrInvalidCredentials
	}

	credentials, err := s.repo.FindActiveCredentials(ctx, username)
	if errors.Is(err, domainerrors.ErrInvalidCredentials) {
		_ = bcrypt.CompareHashAndPassword([]byte(dummyPasswordHash), []byte(input.Password))
		return dto.UserSummary{}, domainerrors.ErrInvalidCredentials
	}
	if err != nil {
		return dto.UserSummary{}, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(credentials.PasswordHash), []byte(input.Password)); err != nil {
		return dto.UserSummary{}, domainerrors.ErrInvalidCredentials
	}

	return s.repo.RecordLogin(ctx, credentials)
}
