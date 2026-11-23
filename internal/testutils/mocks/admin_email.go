package mocks

import (
	"context"

	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/google/uuid"
)

type MockAdminEmailService struct {
	SendToUserFunc func(ctx context.Context, userID uuid.UUID,
		input models.AdminSendEmailInput) error
	SendToAllUsersFunc func(ctx context.Context,
		input models.AdminSendEmailInput) error
	SendDirectFunc func(ctx context.Context,
		input models.AdminDirectEmailInput, language string) error
}

func (m *MockAdminEmailService) SendToUser(ctx context.Context,
	userID uuid.UUID, input models.AdminSendEmailInput) error {
	if m.SendToUserFunc != nil {
		return m.SendToUserFunc(ctx, userID, input)
	}
	return nil
}

func (m *MockAdminEmailService) SendToAllUsers(ctx context.Context,
	input models.AdminSendEmailInput) error {
	if m.SendToAllUsersFunc != nil {
		return m.SendToAllUsersFunc(ctx, input)
	}
	return nil
}

func (m *MockAdminEmailService) SendDirect(ctx context.Context,
	input models.AdminDirectEmailInput, language string) error {
	if m.SendDirectFunc != nil {
		return m.SendDirectFunc(ctx, input, language)
	}
	return nil
}
