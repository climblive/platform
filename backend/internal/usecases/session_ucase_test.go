package usecases_test

import (
	"context"
	"testing"
	"uuid"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/climblive/platform/backend/internal/usecases"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestSignInCognitoBindsTrustedUsernameAndSubject(t *testing.T) {
	repo, decoder, issuer, tx := new(sessionRepositoryMock), new(cognitoDecoderMock), new(sessionIssuerMock), new(transactionMock)
	identity := domain.Identity{ID: uuid.NewV4(), Email: "Alice@example.com"}
	claims := domain.CognitoClaims{Username: "retained-username", Subject: uuid.NewV4().String()}
	fresh := domain.Session{ID: uuid.NewV4(), IdentityID: identity.ID}
	decoder.On("Decode", "signed-token").Return(claims, nil)
	repo.On("Begin").Return(tx, nil)
	tx.On("Rollback").Return()
	repo.On(
		"GetIdentityByCognitoUsername",
		mock.Anything,
		tx,
		claims.Username,
	).Return(
		domain.CognitoIdentity{
			Identity: identity,
			Username: claims.Username,
		},
		nil,
	)
	bound := repo.On(
		"BindCognitoSubject",
		mock.Anything,
		tx,
		claims.Username,
		claims.Subject,
	).Return(nil).Once()
	issued := issuer.On(
		"Establish",
		mock.Anything,
		tx,
		identity,
		"previous-secret",
	).Return(
		fresh,
		"fresh-secret",
		nil,
	).NotBefore(bound)
	tx.On("Commit").Return(nil).NotBefore(issued)
	uc := usecases.SessionUseCase{Repo: repo, Decoder: decoder, Sessions: issuer}
	session, secret, err := uc.SignInCognito(t.Context(), "signed-token", "previous-secret")
	require.NoError(t, err)
	assert.Equal(t, fresh, session)
	assert.Equal(t, "fresh-secret", secret)
	repo.AssertExpectations(t)
	issuer.AssertExpectations(t)
	tx.AssertExpectations(t)
}

func TestSignInCognitoReusesPermanentIdentityWithoutRebinding(t *testing.T) {
	repo, decoder, issuer, tx := new(sessionRepositoryMock), new(cognitoDecoderMock), new(sessionIssuerMock), new(transactionMock)
	identity := domain.Identity{ID: uuid.NewV4(), Email: "Alice@example.com"}
	claims := domain.CognitoClaims{Username: "retained-username", Subject: uuid.NewV4().String()}
	decoder.On("Decode", "signed-token").Return(claims, nil)
	repo.On("Begin").Return(tx, nil)
	tx.On("Rollback").Return()
	tx.On("Commit").Return(nil)
	repo.On(
		"GetIdentityByCognitoUsername",
		mock.Anything,
		tx,
		claims.Username,
	).Return(
		domain.CognitoIdentity{
			Identity: identity,
			Username: claims.Username,
			Subject:  claims.Subject,
		},
		nil,
	)
	issuer.On(
		"Establish",
		mock.Anything,
		tx,
		identity,
		"",
	).Return(
		domain.Session{IdentityID: identity.ID},
		"fresh-secret",
		nil,
	)
	uc := usecases.SessionUseCase{Repo: repo, Decoder: decoder, Sessions: issuer}
	session, _, err := uc.SignInCognito(t.Context(), "signed-token", "")
	require.NoError(t, err)
	assert.Equal(t, identity.ID, session.IdentityID)
	repo.AssertNotCalled(
		t,
		"BindCognitoSubject",
		mock.Anything,
		mock.Anything,
		mock.Anything,
		mock.Anything,
	)
}

func TestSignInCognitoMissingVerifiedImportFailsClosed(t *testing.T) {
	repo, decoder, issuer, tx := new(sessionRepositoryMock), new(cognitoDecoderMock), new(sessionIssuerMock), new(transactionMock)
	decoder.On(
		"Decode",
		"signed-token",
	).Return(
		domain.CognitoClaims{
			Username: "retained-username",
			Subject:  uuid.NewV4().String(),
		},
		nil,
	)
	repo.On("Begin").Return(tx, nil)
	tx.On("Rollback").Return()
	repo.On(
		"GetIdentityByCognitoUsername",
		mock.Anything,
		tx,
		"retained-username",
	).Return(
		domain.CognitoIdentity{
			Identity: domain.Identity{ID: uuid.NewV4()},
			Username: "retained-username",
		},
		nil,
	)
	uc := usecases.SessionUseCase{Repo: repo, Decoder: decoder, Sessions: issuer}
	_, secret, err := uc.SignInCognito(t.Context(), "signed-token", "")
	assert.ErrorIs(t, err, domain.ErrIdentityImportRequired)
	assert.Empty(t, secret)
	issuer.AssertNotCalled(t, "Establish", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
	tx.AssertNotCalled(t, "Commit")
}

func TestSignInCognitoUnknownUsernameCannotMatchByEmail(t *testing.T) {
	repo, decoder, issuer, tx := new(sessionRepositoryMock), new(cognitoDecoderMock), new(sessionIssuerMock), new(transactionMock)
	decoder.On(
		"Decode",
		"signed-token",
	).Return(
		domain.CognitoClaims{
			Username: "different-username",
			Subject:  uuid.NewV4().String(),
		},
		nil,
	)
	repo.On("Begin").Return(tx, nil)
	tx.On("Rollback").Return()
	repo.On(
		"GetIdentityByCognitoUsername",
		mock.Anything,
		tx,
		"different-username",
	).Return(
		domain.CognitoIdentity{},
		domain.ErrNotFound,
	)
	uc := usecases.SessionUseCase{Repo: repo, Decoder: decoder, Sessions: issuer}
	_, _, err := uc.SignInCognito(t.Context(), "signed-token", "")
	assert.ErrorIs(t, err, domain.ErrIdentityImportRequired)
	tx.AssertNotCalled(t, "Commit")
}

func TestSignInCognitoWrongSubjectDenied(t *testing.T) {
	repo, decoder, issuer, tx := new(sessionRepositoryMock), new(cognitoDecoderMock), new(sessionIssuerMock), new(transactionMock)
	decoder.On(
		"Decode",
		"signed-token",
	).Return(
		domain.CognitoClaims{
			Username: "retained-username",
			Subject:  uuid.NewV4().String(),
		},
		nil,
	)
	repo.On("Begin").Return(tx, nil)
	tx.On("Rollback").Return()
	repo.On(
		"GetIdentityByCognitoUsername",
		mock.Anything,
		tx,
		"retained-username",
	).Return(
		domain.CognitoIdentity{
			Identity: domain.Identity{
				ID:    uuid.NewV4(),
				Email: "Alice@example.com",
			},
			Username: "retained-username",
			Subject:  uuid.NewV4().String(),
		},
		nil,
	)
	uc := usecases.SessionUseCase{Repo: repo, Decoder: decoder, Sessions: issuer}
	_, _, err := uc.SignInCognito(t.Context(), "signed-token", "")
	assert.ErrorIs(t, err, domain.ErrNotAuthenticated)
	tx.AssertNotCalled(t, "Commit")
}

func TestSignInCognitoInvalidTokenDeniedBeforeLookup(t *testing.T) {
	repo, decoder, issuer := new(sessionRepositoryMock), new(cognitoDecoderMock), new(sessionIssuerMock)
	decoder.On("Decode", "bad-token").Return(domain.CognitoClaims{}, domain.ErrNotAuthenticated)
	uc := usecases.SessionUseCase{Repo: repo, Decoder: decoder, Sessions: issuer}
	_, _, err := uc.SignInCognito(t.Context(), "bad-token", "")
	assert.ErrorIs(t, err, domain.ErrNotAuthenticated)
	repo.AssertNotCalled(t, "Begin")
}

type sessionRepositoryMock struct{ mock.Mock }

func (m *sessionRepositoryMock) Begin() (domain.Transaction, error) {
	args := m.Called()
	return args.Get(0).(domain.Transaction), args.Error(1)
}
func (m *sessionRepositoryMock) GetIdentityByCognitoUsername(ctx context.Context, tx domain.Transaction, username string) (domain.CognitoIdentity, error) {
	args := m.Called(ctx, tx, username)
	return args.Get(0).(domain.CognitoIdentity), args.Error(1)
}
func (m *sessionRepositoryMock) BindCognitoSubject(ctx context.Context, tx domain.Transaction, username, subject string) error {
	return m.Called(ctx, tx, username, subject).Error(0)
}

type cognitoDecoderMock struct{ mock.Mock }

func (m *cognitoDecoderMock) Decode(token string) (domain.CognitoClaims, error) {
	args := m.Called(token)
	return args.Get(0).(domain.CognitoClaims), args.Error(1)
}

type sessionIssuerMock struct{ mock.Mock }

func (m *sessionIssuerMock) Establish(ctx context.Context, tx domain.Transaction, identity domain.Identity, previousSecret string) (domain.Session, string, error) {
	args := m.Called(ctx, tx, identity, previousSecret)
	return args.Get(0).(domain.Session), args.String(1), args.Error(2)
}
