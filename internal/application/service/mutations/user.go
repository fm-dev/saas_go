package mutations

import (
	"context"
	"net/mail"
	"regexp"
	"strings"
	"unicode/utf8"

	"saas-go/internal/application/dto"
	"saas-go/internal/application/ports"
	"saas-go/internal/domain/entity"
	domainerrors "saas-go/internal/domain/errors"

	"golang.org/x/crypto/bcrypt"
)

var usernamePattern = regexp.MustCompile(`^[a-zA-Z0-9_.-]{3,50}$`)

type User struct {
	repo ports.UserWriteRepository
}

func NewUser(repo ports.UserWriteRepository) *User {
	return &User{repo: repo}
}

func (s *User) UpdateRole(ctx context.Context, id uint64, roleCode string) (dto.UserSummary, error) {
	code := strings.TrimSpace(roleCode)
	if code == "" || utf8.RuneCountInString(code) > 50 {
		return dto.UserSummary{}, domainerrors.ErrInvalidRoleCode
	}
	return s.repo.UpdateRole(ctx, id, code)
}

func (s *User) Register(ctx context.Context, input dto.RegisterUserInput) (dto.UserSummary, error) {
	username := strings.TrimSpace(input.Username)
	if !usernamePattern.MatchString(username) {
		return dto.UserSummary{}, domainerrors.ErrInvalidUsername
	}
	fullName := strings.TrimSpace(input.FullName)
	if fullName == "" || utf8.RuneCountInString(fullName) > 150 {
		return dto.UserSummary{}, domainerrors.ErrInvalidFullName
	}
	email := strings.TrimSpace(input.Email)
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email || utf8.RuneCountInString(email) > 150 {
		return dto.UserSummary{}, domainerrors.ErrInvalidEmail
	}
	if utf8.RuneCountInString(input.Password) < 8 || len(input.Password) > 72 {
		return dto.UserSummary{}, domainerrors.ErrInvalidPassword
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return dto.UserSummary{}, err
	}

	return s.repo.Create(ctx, entity.User{
		Username: username, FullName: fullName, Email: &email, PasswordHash: string(hash),
	})
}
