package tests

import (
	"context"

	"github.com/safebucket/safebucket/internal/models"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"go.uber.org/zap"
)

type MockOpenIDBeginFunc struct {
	mock.Mock
}

func (m *MockOpenIDBeginFunc) OpenIDBegin(providerName, state, nonce, verifier string) (string, error) {
	args := m.Called(providerName, state, nonce, verifier)
	return args.String(0), args.Error(1)
}

type MockOpenIDCallbackFunc struct {
	mock.Mock
}

func (m *MockOpenIDCallbackFunc) OpenIDCallback(
	ctx context.Context,
	logger *zap.Logger,
	providerName,
	code,
	nonce,
	verifier string,
) (models.OIDCCallbackResult, error) {
	args := m.Called(ctx, logger, providerName, code, nonce, verifier)
	return args.Get(0).(models.OIDCCallbackResult), args.Error(1) //nolint:errcheck // test mock type assertion
}

type MockCreateFunc[In any, Out any] struct {
	mock.Mock
}

func (m *MockCreateFunc[In, Out]) Create(
	logger *zap.Logger,
	claims models.UserClaims,
	ids uuid.UUIDs,
	input In,
) (Out, error) {
	args := m.Called(logger, claims, ids, input)
	return args.Get(0).(Out), args.Error(1) //nolint:errcheck // test mock type assertion expected to succeed
}

type MockGetListFunc[Out any] struct {
	mock.Mock
}

func (m *MockGetListFunc[Out]) GetList(logger *zap.Logger, claims models.UserClaims, ids uuid.UUIDs) []Out {
	args := m.Called(logger, claims, ids)
	return args.Get(0).([]Out) //nolint:errcheck // test mock type assertion expected to succeed
}

type MockGetOneFunc[Out any] struct {
	mock.Mock
}

func (m *MockGetOneFunc[Out]) GetOne(logger *zap.Logger, claims models.UserClaims, ids uuid.UUIDs) (Out, error) {
	args := m.Called(logger, claims, ids)
	return args.Get(0).(Out), args.Error(1) //nolint:errcheck // test mock type assertion expected to succeed
}

type MockUpdateFunc[In any] struct {
	mock.Mock
}

func (m *MockUpdateFunc[In]) Update(logger *zap.Logger, claims models.UserClaims, ids uuid.UUIDs, input In) error {
	args := m.Called(logger, claims, ids, input)
	return args.Error(0)
}

type MockDeleteFunc struct {
	mock.Mock
}

func (m *MockDeleteFunc) Delete(logger *zap.Logger, claims models.UserClaims, ids uuid.UUIDs) error {
	args := m.Called(logger, claims, ids)
	return args.Error(0)
}
