package service

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/kakozane/kakozane-blog/api/internal/model"
	"github.com/kakozane/kakozane-blog/api/internal/password"
	"github.com/kakozane/kakozane-blog/api/internal/repository"
)

var usernamePattern = regexp.MustCompile(`^[a-z0-9_]{3,64}$`)
var ErrRegistrationRateLimited = errors.New("registration rate limited")

type UserService struct {
	repo        *repository.UserRepository
	roleRepo    *repository.RoleRepository
	email       *RegistrationEmail
	visitorCard *VisitorCardService
}

func NewUserService(repo *repository.UserRepository, roleRepo *repository.RoleRepository, email *RegistrationEmail) *UserService {
	return &UserService{repo: repo, roleRepo: roleRepo, email: email}
}

func (s *UserService) SetVisitorCardService(vc *VisitorCardService) {
	s.visitorCard = vc
}

func (s *UserService) List(ctx context.Context, page, pageSize int, query string) ([]model.User, int64, error) {
	if page < 1 || page > 100000 || pageSize < 1 || pageSize > 50 || len(query) > 100 {
		return nil, 0, ErrInvalidInput
	}
	return s.repo.List(ctx, page, pageSize, strings.TrimSpace(query))
}

func (s *UserService) Create(ctx context.Context, input model.UserInput) (model.User, error) {
	input.Username = strings.ToLower(strings.TrimSpace(input.Username))
	input.DisplayName = strings.TrimSpace(input.DisplayName)
	if !usernamePattern.MatchString(input.Username) || !validDisplayName(input.DisplayName) {
		return model.User{}, ErrInvalidInput
	}
	role, legacyRole, err := s.resolveRole(ctx, input.RoleID, input.Role)
	if err != nil {
		return model.User{}, err
	}
	input.RoleID = role.ID
	input.Role = legacyRole
	hash, err := password.Hash(input.Password)
	if err != nil {
		return model.User{}, ErrInvalidInput
	}
	user, err := s.repo.Create(ctx, input, hash)
	return user, contentWriteError(err)
}

func (s *UserService) Register(ctx context.Context, input model.RegistrationInput, ip string) (model.User, error) {
	count, err := s.repo.RegistrationAttempts(ctx, ip)
	if err != nil {
		return model.User{}, err
	}
	// ponytail: one IP gets five attempts per hour; add CAPTCHA if public signups draw abuse.
	if count > 5 {
		return model.User{}, ErrRegistrationRateLimited
	}
	input.Username = strings.ToLower(strings.TrimSpace(input.Username))
	input.DisplayName = strings.TrimSpace(input.DisplayName)
	email, err := normalizeEmail(input.Email)
	if err != nil || !usernamePattern.MatchString(input.Username) || !validDisplayName(input.DisplayName) {
		return model.User{}, ErrInvalidInput
	}
	hash, err := password.Hash(input.Password)
	if err != nil {
		return model.User{}, ErrInvalidInput
	}
	if err := s.email.Verify(ctx, email, input.Code); err != nil {
		return model.User{}, err
	}
	input.Role = "reader"
	user, err := s.repo.CreateRegistered(ctx, input.UserInput, hash, email)
	if err != nil {
		return user, contentWriteError(err)
	}
	s.visitorCard.EnqueueUserBestEffort(ctx, user.ID)
	return user, nil
}

func (s *UserService) Update(ctx context.Context, id int64, input model.UserUpdate) (model.User, error) {
	input.DisplayName = strings.TrimSpace(input.DisplayName)
	if id < 1 || !validDisplayName(input.DisplayName) || (input.Status != "active" && input.Status != "disabled") {
		return model.User{}, ErrInvalidInput
	}
	role, legacyRole, err := s.resolveRole(ctx, input.RoleID, input.Role)
	if err != nil {
		return model.User{}, err
	}
	input.RoleID = role.ID
	input.Role = legacyRole
	return s.repo.Update(ctx, id, input, role.Code)
}

func (s *UserService) resolveRole(ctx context.Context, roleID int64, legacyRole string) (model.Role, string, error) {
	if s.roleRepo == nil {
		return model.Role{}, "", ErrInvalidInput
	}
	var role model.Role
	var err error
	switch {
	case roleID > 0:
		role, err = s.roleRepo.ByID(ctx, roleID)
	case legacyRole == "admin":
		role, err = s.roleRepo.ByCode(ctx, model.RoleSuperAdmin)
	case legacyRole == "reader":
		role, err = s.roleRepo.ByCode(ctx, model.RoleReader)
	default:
		return model.Role{}, "", ErrInvalidInput
	}
	if errors.Is(err, repository.ErrNotFound) {
		return model.Role{}, "", ErrInvalidInput
	}
	if err != nil {
		return model.Role{}, "", err
	}
	resolvedLegacy := "reader"
	if role.CanAccessAdmin {
		resolvedLegacy = "admin"
	}
	return role, resolvedLegacy, nil
}

func (s *UserService) UpdateProfile(ctx context.Context, id int64, displayName string) (model.User, error) {
	displayName = strings.TrimSpace(displayName)
	if id < 1 || !validDisplayName(displayName) {
		return model.User{}, ErrInvalidInput
	}
	user, err := s.repo.UpdateProfile(ctx, id, displayName)
	if err != nil {
		return user, err
	}
	s.visitorCard.RefreshExistingBestEffort(ctx, user.ID)
	return user, nil
}

func (s *UserService) ChangePassword(ctx context.Context, id int64, oldPassword, newPassword string) error {
	if id < 1 || oldPassword == newPassword {
		return ErrInvalidInput
	}
	currentHash, err := s.repo.PasswordHash(ctx, id)
	if err != nil {
		return err
	}
	if !password.Verify(oldPassword, currentHash) {
		return ErrInvalidCredentials
	}
	hash, err := password.Hash(newPassword)
	if err != nil {
		return ErrInvalidInput
	}
	return s.repo.SetPassword(ctx, id, hash)
}

func (s *UserService) ResetPassword(ctx context.Context, id int64) (string, error) {
	if id < 1 {
		return "", ErrInvalidInput
	}
	random := make([]byte, 24)
	if _, err := rand.Read(random); err != nil {
		return "", err
	}
	secret := base64.RawURLEncoding.EncodeToString(random)
	hash, err := password.Hash(secret)
	if err != nil {
		return "", err
	}
	if err := s.repo.SetPassword(ctx, id, hash); err != nil {
		return "", err
	}
	return secret, nil
}

func (s *UserService) Delete(ctx context.Context, id int64) error {
	if id < 1 {
		return ErrInvalidInput
	}
	return contentWriteError(s.repo.Delete(ctx, id))
}

func validDisplayName(value string) bool {
	count := utf8.RuneCountInString(value)
	return count >= 1 && count <= 100
}

func (s *UserService) SendRegistrationCode(ctx context.Context, email, ip string) error {
	return s.email.Send(ctx, email, ip)
}
