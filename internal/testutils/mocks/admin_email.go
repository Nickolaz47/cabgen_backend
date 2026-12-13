package mocks

import (
	"context"
	"github.com/CABGenOrg/cabgen_backend/internal/dtos"

	"github.com/google/uuid"
)

type MockAdminEmailService struct {
	SendToUserFunc func(ctx context.Context, userID uuid.UUID,
		input dtos.AdminSendEmailInput) error
	SendToAllUsersFunc func(ctx context.Context,
		input dtos.AdminSendEmailInput) error
	SendDirectFunc func(ctx context.Context,
		input dtos.AdminDirectEmailInput, language string) error
}

func (m *MockAdminEmailService) SendToUser(ctx context.Context,
	userID uuid.UUID, input dtos.AdminSendEmailInput) error {
	if m.SendToUserFunc != nil {
		return m.SendToUserFunc(ctx, userID, input)
	}
	return nil
}

func (m *MockAdminEmailService) SendToAllUsers(ctx context.Context,
	input dtos.AdminSendEmailInput) error {
	if m.SendToAllUsersFunc != nil {
		return m.SendToAllUsersFunc(ctx, input)
	}
	return nil
}

func (m *MockAdminEmailService) SendDirect(ctx context.Context,
	input dtos.AdminDirectEmailInput, language string) error {
	if m.SendDirectFunc != nil {
		return m.SendDirectFunc(ctx, input, language)
	}
	return nil
}
