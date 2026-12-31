package usecases

import (
	"context"
	"crypto/hmac"
	"net/netip"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
	"uuid"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/climblive/platform/backend/internal/emaildelivery"
	"github.com/climblive/platform/backend/internal/emailotp"
	"github.com/go-errors/errors"
)

type emailAuthRepository interface {
	domain.Transactor
	LockEmailAuthLimit(ctx context.Context, tx domain.Transaction, key [32]byte) (domain.EmailAuthLimit, error)
	StoreEmailAuthLimit(ctx context.Context, tx domain.Transaction, limit domain.EmailAuthLimit) error
	InsertEmailChallenge(ctx context.Context, tx domain.Transaction, challenge domain.EmailChallenge) error
	GetEmailChallenge(ctx context.Context, tx domain.Transaction, id domain.IdentityID) (domain.EmailChallenge, error)
	UpdateEmailChallenge(ctx context.Context, tx domain.Transaction, challenge domain.EmailChallenge) error
	GetIdentityByEmail(ctx context.Context, tx domain.Transaction, email string) (domain.Identity, error)
	GetIdentityByUsername(ctx context.Context, tx domain.Transaction, username string) (domain.Identity, error)
	InsertIdentity(ctx context.Context, tx domain.Transaction, identity domain.Identity) error
	StoreOrganizer(ctx context.Context, tx domain.Transaction, organizer domain.Organizer) (domain.Organizer, error)
}

type sessionIssuer interface {
	Establish(ctx context.Context, tx domain.Transaction, identity domain.Identity, previousSecret string) (domain.Session, string, error)
}

type EmailAuthUseCase struct {
	Repo     emailAuthRepository
	Hasher   *emailotp.Hasher
	Delivery emaildelivery.Provider
	Sessions sessionIssuer
	Roles    roleAssigner
}

func (uc *EmailAuthUseCase) limits(ctx context.Context, tx domain.Transaction, email string, ip netip.Addr, issue bool) error {
	if !ip.IsValid() {
		return errors.Wrap(domain.ErrInvalidData, 0)
	}
	now := time.Now().UTC()
	keys := [][32]byte{
		uc.Hasher.Hash(
			"email-limit",
			email,
		),
		uc.Hasher.Hash(
			"ip-limit",
			ip.Unmap().String(),
		),
	}
	limits := make([]domain.EmailAuthLimit, 0, 2)
	for i, key := range keys {
		limit, err := uc.Repo.LockEmailAuthLimit(ctx, tx, key)
		if err != nil {
			return errors.Wrap(err, 0)
		}
		if !now.Before(limit.WindowStart.Add(emailotp.RateWindow)) {
			limit.WindowStart, limit.Issued, limit.Verified = now, 0, 0
		}
		issueMax, verifyMax, resend := emailotp.EmailIssueLimit, emailotp.EmailVerifyLimit, emailotp.ResendInterval
		if i == 1 {
			issueMax, verifyMax, resend = emailotp.IPIssueLimit, emailotp.IPVerifyLimit, emailotp.IPResendInterval
		}
		if issue {
			if limit.Issued >= issueMax ||
				(!limit.LastIssuedAt.IsZero() && now.Before(limit.LastIssuedAt.Add(resend))) {
				return errors.Wrap(domain.ErrAuthRateLimited, 0)
			}
			limit.Issued++
			limit.LastIssuedAt = now
		} else {
			if limit.Verified >= verifyMax {
				return errors.Wrap(domain.ErrAuthRateLimited, 0)
			}
			limit.Verified++
		}
		limits = append(limits, limit)
	}
	for _, limit := range limits {
		if err := uc.Repo.StoreEmailAuthLimit(ctx, tx, limit); err != nil {
			return errors.Wrap(err, 0)
		}
	}
	return nil
}

func (uc *EmailAuthUseCase) resolveLogin(ctx context.Context, tx domain.Transaction, login string) (string, string, error) {
	login = strings.TrimSpace(login)
	if login == "" || len(login) > 320 || !utf8.ValidString(login) ||
		strings.ContainsFunc(
			login,
			unicode.IsControl,
		) {
		return "", "", errors.Wrap(domain.ErrInvalidData, 0)
	}
	if utf8.RuneCountInString(login) <= 64 {
		identity, err := uc.Repo.GetIdentityByUsername(ctx, tx, login)
		if err == nil {
			if identity.Email == "" {
				return "", "username:" + login, nil
			}
			email, err := domain.NormalizeEmail(identity.Email)
			if err != nil || email != identity.Email {
				return "", "", errors.Wrap(domain.ErrInvalidData, 0)
			}
			return email, email, nil
		}
		if !errors.Is(err, domain.ErrNotFound) {
			return "", "", errors.Wrap(err, 0)
		}
	}
	email, err := domain.NormalizeEmail(login)
	if err == nil {
		return email, email, nil
	}
	if utf8.RuneCountInString(login) <= 64 {
		return "", "username:" + login, nil
	}
	return "", "", errors.Wrap(domain.ErrInvalidData, 0)
}

func (uc *EmailAuthUseCase) RequestCode(ctx context.Context, login, initiatingContext string, ip netip.Addr) (domain.EmailChallenge, error) {
	contextHash, err := emailotp.ContextHash(initiatingContext)
	if err != nil {
		return domain.EmailChallenge{}, err
	}
	tx, err := uc.Repo.Begin()
	if err != nil {
		return domain.EmailChallenge{}, errors.Wrap(err, 0)
	}
	defer tx.Rollback()
	email, rateKey, err := uc.resolveLogin(ctx, tx, login)
	if err != nil {
		return domain.EmailChallenge{}, err
	}
	if err := uc.limits(ctx, tx, rateKey, ip, true); err != nil {
		return domain.EmailChallenge{}, err
	}
	code := emailotp.Code()
	now := time.Now().UTC().Truncate(time.Microsecond)
	challenge := domain.EmailChallenge{
		ID:             uuid.NewV4(),
		Email:          email,
		CodeHash:       [32]byte{},
		ContextHash:    contextHash,
		CreatedAt:      now,
		ExpiresAt:      now.Add(emailotp.Lifetime),
		FailedAttempts: 0,
		ConsumedAt:     time.Time{},
	}
	challenge.CodeHash = uc.Hasher.Hash("code", challenge.ID.String(), email, code)
	if err := uc.Repo.InsertEmailChallenge(ctx, tx, challenge); err != nil {
		return domain.EmailChallenge{}, errors.Wrap(err, 0)
	}
	if err := tx.Commit(); err != nil {
		return domain.EmailChallenge{}, errors.Wrap(err, 0)
	}
	if email != "" {
		if err := uc.Delivery.SendCode(ctx, email, code); err != nil {
			return domain.EmailChallenge{}, errors.Wrap(domain.ErrEmailDelivery, 0)
		}
	}
	return challenge, nil
}

func (uc *EmailAuthUseCase) VerifyCode(ctx context.Context, login string, id domain.IdentityID, code, initiatingContext, previousSecret string, ip netip.Addr) (domain.Session, string, error) {
	contextHash, contextErr := emailotp.ContextHash(initiatingContext)
	tx, err := uc.Repo.Begin()
	if err != nil {
		return domain.Session{}, "", errors.Wrap(err, 0)
	}
	defer tx.Rollback()
	email, rateKey, err := uc.resolveLogin(ctx, tx, login)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidData) {
			return domain.Session{}, "", errors.Wrap(domain.ErrInvalidOTP, 0)
		}
		return domain.Session{}, "", err
	}
	if err := uc.limits(ctx, tx, rateKey, ip, false); err != nil {
		return domain.Session{}, "", err
	}
	challenge, err := uc.Repo.GetEmailChallenge(ctx, tx, id)
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return domain.Session{}, "", errors.Wrap(err, 0)
	}
	if errors.Is(
		err,
		domain.ErrNotFound,
	) || email == "" || challenge.Email != email || !challenge.ConsumedAt.IsZero() || !time.Now().Before(challenge.ExpiresAt) || challenge.FailedAttempts >= emailotp.MaxFailedAttempts {
		return domain.Session{}, "", commitInvalidOTP(tx)
	}
	codeHash := uc.Hasher.Hash("code", challenge.ID.String(), email, code)
	if contextErr != nil || !hmac.Equal(
		contextHash[:],
		challenge.ContextHash[:],
	) || !emailotp.ValidCode(code) || !hmac.Equal(
		codeHash[:],
		challenge.CodeHash[:],
	) {
		challenge.FailedAttempts++
		if err := uc.Repo.UpdateEmailChallenge(ctx, tx, challenge); err != nil {
			return domain.Session{}, "", errors.Wrap(err, 0)
		}
		return domain.Session{}, "", commitInvalidOTP(tx)
	}
	identity, err := uc.Repo.GetIdentityByEmail(ctx, tx, email)
	if errors.Is(err, domain.ErrNotFound) {
		identity = domain.Identity{
			ID:        uuid.NewV4(),
			Email:     email,
			CreatedAt: time.Now().UTC().Truncate(time.Second),
		}
		if err := uc.Repo.InsertIdentity(ctx, tx, identity); err != nil {
			return domain.Session{}, "", errors.Wrap(err, 0)
		}
		organizer, err := uc.Repo.StoreOrganizer(
			ctx,
			tx,
			domain.Organizer{
				ID:        0,
				Ownership: domain.OwnershipData{},
				Name:      "My organizer",
			},
		)
		if err != nil {
			return domain.Session{}, "", errors.Wrap(err, 0)
		}
		if err := uc.Roles.Assign(
			ctx,
			tx,
			identity.ID,
			domain.OrganizerRole,
			domain.OrganizerResource(organizer.ID),
		); err != nil {
			return domain.Session{}, "", errors.Wrap(err, 0)
		}
	} else if err != nil {
		return domain.Session{}, "", errors.Wrap(err, 0)
	}
	challenge.ConsumedAt = time.Now().UTC()
	if err := uc.Repo.UpdateEmailChallenge(ctx, tx, challenge); err != nil {
		return domain.Session{}, "", errors.Wrap(err, 0)
	}
	session, secret, err := uc.Sessions.Establish(ctx, tx, identity, previousSecret)
	if err != nil {
		return domain.Session{}, "", errors.Wrap(err, 0)
	}
	if err := tx.Commit(); err != nil {
		return domain.Session{}, "", errors.Wrap(err, 0)
	}
	return session, secret, nil
}

func commitInvalidOTP(tx domain.Transaction) error {
	if err := tx.Commit(); err != nil {
		return errors.Wrap(err, 0)
	}
	return errors.Wrap(domain.ErrInvalidOTP, 0)
}
