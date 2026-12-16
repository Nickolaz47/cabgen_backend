package repositories_test

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/CABGenOrg/cabgen_backend/internal/db"
	"github.com/CABGenOrg/cabgen_backend/internal/dtos"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/repositories"
	testmodels "github.com/CABGenOrg/cabgen_backend/internal/testutils/models"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func seedTicketAdmin(t *testing.T, database db.Database,
	admin models.User, countryCode string) models.User {
	t.Helper()

	countryID := seedCountry(t, database, countryCode, map[string]string{
		"en": "Country " + countryCode,
	})
	admin.CountryID = countryID
	seedUser(t, database, admin)

	return admin
}

func seedTicket(t *testing.T, database db.Database, ticket models.Ticket,
	createdAt time.Time) {
	t.Helper()

	var adminID any
	if ticket.AdminID != nil {
		adminID = *ticket.AdminID
	}

	lang := ticket.Language
	if lang == "" {
		lang = "en"
	}

	token := ticket.AccessToken
	if token == "" {
		token = "seed-token-" + ticket.ID.String()
	}

	_, err := database.DB().ExecContext(context.Background(),
		`INSERT INTO tickets (
			id, name, email, institution, subject, message, status,
			language, admin_id, access_token, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7,
			$8, $9, $10, $11, $11
		)`,
		ticket.ID, ticket.Name, ticket.Email, ticket.Institution,
		ticket.Subject, ticket.Message, ticket.Status,
		lang, adminID, token, createdAt)
	if err != nil {
		t.Fatalf("failed to seed ticket: %v", err)
	}
}

func dropTicketsTable(t *testing.T, database db.Database) {
	t.Helper()

	_, err := database.DB().ExecContext(context.Background(),
		"DROP TABLE IF EXISTS tickets CASCADE")
	if err != nil {
		t.Fatalf("failed to drop tickets table: %v", err)
	}
}

func TestNewTicketRepo(t *testing.T) {
	database := newTestDB(t)
	ticketRepo := repositories.NewTicketRepo(database)

	assert.NotEmpty(t, ticketRepo)
}

func TestGetTickets(t *testing.T) {
	ctx := context.Background()

	setupTickets := func(t *testing.T) (db.Database, *repositories.TicketRepository,
		models.User, models.User, models.Ticket, models.Ticket, models.Ticket) {
		t.Helper()

		database := newTestDB(t)
		ticketRepo := repositories.NewTicketRepo(database)

		admin1 := seedTicketAdmin(t, database, testmodels.NewAdminLoginUser(), "BR")

		admin2 := testmodels.NewAdminLoginUser()
		admin2.ID = uuid.Must(uuid.NewV7())
		admin2.Username = "admin2"
		admin2.Email = "admin2@mail.com"
		admin2 = seedTicketAdmin(t, database, admin2, "US")

		t1ID := uuid.Must(uuid.NewV7())
		t2ID := uuid.Must(uuid.NewV7())
		t3ID := uuid.Must(uuid.NewV7())

		ticket1 := testmodels.NewTicket(
			t1ID.String(),
			"Jão",
			"jao@mail.com",
			"Fiocruz",
			"Wrong password",
			"Cannot access my account.",
			&admin1,
		)
		ticket2 := testmodels.NewTicket(
			t2ID.String(),
			"Maria",
			"maria@mail.com",
			"INCA",
			"Wrong username",
			"Forgot my username.",
			&admin2,
		)
		ticket2.Status = models.TicketStatusResolved

		ticket3 := testmodels.NewTicket(
			t3ID.String(),
			"Carlos",
			"carlos@mail.com",
			"USP",
			"Account activation",
			"Need account activation.",
			nil,
		)

		baseTime := time.Now().UTC().Add(-time.Hour).Truncate(time.Microsecond)
		seedTicket(t, database, ticket1, baseTime)
		seedTicket(t, database, ticket2, baseTime.Add(time.Minute))
		seedTicket(t, database, ticket3, baseTime.Add(2*time.Minute))

		return database, ticketRepo, admin1, admin2, ticket1, ticket2, ticket3
	}

	t.Run("Success - Without Filter", func(t *testing.T) {
		_, ticketRepo, admin1, admin2, ticket1, ticket2, ticket3 := setupTickets(t)

		tickets, err := ticketRepo.GetTickets(ctx, dtos.TicketFilter{})

		assert.NoError(t, err)
		assert.Len(t, tickets, 3)

		assert.Equal(t, ticket1.ID, tickets[0].ID)
		assert.Equal(t, ticket1.Status, tickets[0].Status)
		assert.NotNil(t, tickets[0].AdminID)
		assert.Equal(t, admin1.ID, *tickets[0].AdminID)
		if assert.NotNil(t, tickets[0].Admin) {
			assert.Equal(t, admin1.ID, tickets[0].Admin.ID)
			assert.Equal(t, admin1.Username, tickets[0].Admin.Username)
		}

		assert.Equal(t, ticket2.ID, tickets[1].ID)
		assert.Equal(t, ticket2.Status, tickets[1].Status)
		assert.NotNil(t, tickets[1].AdminID)
		assert.Equal(t, admin2.ID, *tickets[1].AdminID)
		if assert.NotNil(t, tickets[1].Admin) {
			assert.Equal(t, admin2.ID, tickets[1].Admin.ID)
			assert.Equal(t, admin2.Username, tickets[1].Admin.Username)
		}

		assert.Equal(t, ticket3.ID, tickets[2].ID)
		assert.Equal(t, ticket3.Status, tickets[2].Status)
		assert.Nil(t, tickets[2].AdminID)
		assert.Nil(t, tickets[2].Admin)
	})

	t.Run("Success - Filter By Status", func(t *testing.T) {
		_, ticketRepo, _, _, _, ticket2, _ := setupTickets(t)

		tickets, err := ticketRepo.GetTickets(ctx, dtos.TicketFilter{
			Status: models.TicketStatusResolved,
		})

		assert.NoError(t, err)
		assert.Len(t, tickets, 1)
		assert.Equal(t, ticket2.ID, tickets[0].ID)
		assert.Equal(t, models.TicketStatusResolved, tickets[0].Status)
	})

	t.Run("Success - Filter By AdminID", func(t *testing.T) {
		_, ticketRepo, admin1, _, ticket1, _, _ := setupTickets(t)

		tickets, err := ticketRepo.GetTickets(ctx, dtos.TicketFilter{
			AdminID: &admin1.ID,
		})

		assert.NoError(t, err)
		assert.Len(t, tickets, 1)
		assert.Equal(t, ticket1.ID, tickets[0].ID)
		if assert.NotNil(t, tickets[0].AdminID) {
			assert.Equal(t, admin1.ID, *tickets[0].AdminID)
		}
	})

	t.Run("Error", func(t *testing.T) {
		database := newTestDB(t)
		ticketRepo := repositories.NewTicketRepo(database)
		dropTicketsTable(t, database)

		tickets, err := ticketRepo.GetTickets(ctx, dtos.TicketFilter{})

		assert.Empty(t, tickets)
		assert.Error(t, err)
	})
}

func TestGetTicketByID(t *testing.T) {
	ctx := context.Background()

	t.Run("Success - With Admin", func(t *testing.T) {
		database := newTestDB(t)
		ticketRepo := repositories.NewTicketRepo(database)
		admin := seedTicketAdmin(t, database, testmodels.NewAdminLoginUser(), "BR")

		ticket := testmodels.NewTicket(
			uuid.Must(uuid.NewV7()).String(),
			"Jão",
			"jao@mail.com",
			"Fiocruz",
			"Wrong password",
			"Cannot access my account.",
			&admin,
		)
		seedTicket(t, database, ticket, time.Now().UTC())

		result, err := ticketRepo.GetTicketByID(ctx, ticket.ID)

		assert.NoError(t, err)
		if assert.NotNil(t, result) {
			assert.Equal(t, ticket.ID, result.ID)
			assert.Equal(t, ticket.Name, result.Name)
			assert.Equal(t, ticket.Email, result.Email)
			assert.Equal(t, ticket.Status, result.Status)
			if assert.NotNil(t, result.AdminID) {
				assert.Equal(t, admin.ID, *result.AdminID)
			}
			if assert.NotNil(t, result.Admin) {
				assert.Equal(t, admin.ID, result.Admin.ID)
				assert.Equal(t, admin.Username, result.Admin.Username)
			}
		}
	})

	t.Run("Success - Without Admin", func(t *testing.T) {
		database := newTestDB(t)
		ticketRepo := repositories.NewTicketRepo(database)

		ticket := testmodels.NewTicket(
			uuid.Must(uuid.NewV7()).String(),
			"Maria",
			"maria@mail.com",
			"INCA",
			"Registration",
			"Need registration help.",
			nil,
		)
		seedTicket(t, database, ticket, time.Now().UTC())

		result, err := ticketRepo.GetTicketByID(ctx, ticket.ID)

		assert.NoError(t, err)
		if assert.NotNil(t, result) {
			assert.Equal(t, ticket.ID, result.ID)
			assert.Nil(t, result.AdminID)
			assert.Nil(t, result.Admin)
		}
	})

	t.Run("Error - Not Found", func(t *testing.T) {
		database := newTestDB(t)
		ticketRepo := repositories.NewTicketRepo(database)

		result, err := ticketRepo.GetTicketByID(ctx, uuid.New())

		assert.ErrorIs(t, err, apperrors.ErrNotFound)
		assert.Nil(t, result)
	})

	t.Run("Error", func(t *testing.T) {
		database := newTestDB(t)
		ticketRepo := repositories.NewTicketRepo(database)
		dropTicketsTable(t, database)

		result, err := ticketRepo.GetTicketByID(ctx, uuid.New())

		assert.Error(t, err)
		assert.Nil(t, result)
	})
}

func TestCreateTicket(t *testing.T) {
	ctx := context.Background()

	t.Run("Success - Pre-Generated UUIDv7 Without Admin", func(t *testing.T) {
		database := newTestDB(t)
		ticketRepo := repositories.NewTicketRepo(database)

		preID := uuid.Must(uuid.NewV7())
		ticket := testmodels.NewTicket(
			preID.String(),
			"Jão",
			"jao@mail.com",
			"Fiocruz",
			"Wrong password",
			"Cannot access my account.",
			nil,
		)
		ticket.Language = "pt"

		err := ticketRepo.CreateTicket(ctx, &ticket)
		assert.NoError(t, err)
		assert.Equal(t, preID, ticket.ID)
		assert.False(t, ticket.CreatedAt.IsZero())
		assert.False(t, ticket.UpdatedAt.IsZero())

		var name, status, lang string
		var adminID sql.NullString
		err = database.DB().QueryRowContext(ctx,
			`SELECT name, status, language, admin_id::text FROM tickets WHERE id = $1`,
			ticket.ID).Scan(&name, &status, &lang, &adminID)
		assert.NoError(t, err)
		assert.Equal(t, ticket.Name, name)
		assert.Equal(t, models.TicketStatusOpen, status)
		assert.Equal(t, "pt", lang)
		assert.False(t, adminID.Valid)
	})

	t.Run("Success - Auto-Generated UUIDv7", func(t *testing.T) {
		database := newTestDB(t)
		ticketRepo := repositories.NewTicketRepo(database)

		ticket := models.Ticket{
			Name:        "Maria",
			Email:       "maria@mail.com",
			Institution: "INCA",
			Subject:     "New account",
			Message:     "Please create my account.",
			Status:      models.TicketStatusOpen,
			Language:    "en",
			AccessToken: "auto-gen-token-1",
		}

		err := ticketRepo.CreateTicket(ctx, &ticket)
		assert.NoError(t, err)
		assert.NotEqual(t, uuid.Nil, ticket.ID)
		assert.False(t, ticket.CreatedAt.IsZero())
		assert.False(t, ticket.UpdatedAt.IsZero())
	})

	t.Run("Success - With Admin", func(t *testing.T) {
		database := newTestDB(t)
		ticketRepo := repositories.NewTicketRepo(database)
		admin := seedTicketAdmin(t, database, testmodels.NewAdminLoginUser(), "BR")

		ticket := testmodels.NewTicket(
			uuid.Must(uuid.NewV7()).String(),
			"Carlos",
			"carlos@mail.com",
			"USP",
			"Access issue",
			"Cannot open dashboard.",
			&admin,
		)
		ticket.Language = "en"

		err := ticketRepo.CreateTicket(ctx, &ticket)
		assert.NoError(t, err)

		var adminID uuid.UUID
		err = database.DB().QueryRowContext(ctx,
			`SELECT admin_id FROM tickets WHERE id = $1`,
			ticket.ID).Scan(&adminID)
		assert.NoError(t, err)
		assert.Equal(t, admin.ID, adminID)
	})

	t.Run("Error", func(t *testing.T) {
		database := newTestDB(t)
		ticketRepo := repositories.NewTicketRepo(database)
		dropTicketsTable(t, database)

		err := ticketRepo.CreateTicket(ctx, &models.Ticket{})

		assert.Error(t, err)
	})
}

func TestUpdateTicket(t *testing.T) {
	ctx := context.Background()

	t.Run("Success", func(t *testing.T) {
		database := newTestDB(t)
		ticketRepo := repositories.NewTicketRepo(database)
		admin := seedTicketAdmin(t, database, testmodels.NewAdminLoginUser(), "BR")

		ticket := testmodels.NewTicket(
			uuid.Must(uuid.NewV7()).String(),
			"Jão",
			"jao@mail.com",
			"Fiocruz",
			"Wrong password",
			"Cannot access my account.",
			nil,
		)
		ticket.Language = "en"
		seedTicket(t, database, ticket, time.Now().UTC())

		ticket.AdminID = &admin.ID
		ticket.Status = models.TicketStatusInProgress

		err := ticketRepo.UpdateTicket(ctx, &ticket)
		assert.NoError(t, err)

		var status string
		var savedAdminID uuid.UUID
		err = database.DB().QueryRowContext(ctx,
			`SELECT status, admin_id FROM tickets WHERE id = $1`,
			ticket.ID).Scan(&status, &savedAdminID)
		assert.NoError(t, err)
		assert.Equal(t, models.TicketStatusInProgress, status)
		assert.Equal(t, admin.ID, savedAdminID)
	})

	t.Run("Error - Not Found", func(t *testing.T) {
		database := newTestDB(t)
		ticketRepo := repositories.NewTicketRepo(database)

		err := ticketRepo.UpdateTicket(ctx, &models.Ticket{
			ID:       uuid.New(),
			Status:   models.TicketStatusResolved,
			Language: "en",
		})

		assert.ErrorIs(t, err, apperrors.ErrNotFound)
	})

	t.Run("Error", func(t *testing.T) {
		database := newTestDB(t)
		ticketRepo := repositories.NewTicketRepo(database)
		dropTicketsTable(t, database)

		err := ticketRepo.UpdateTicket(ctx, &models.Ticket{
			ID:       uuid.New(),
			Language: "en",
		})

		assert.Error(t, err)
	})
}

func TestDeleteTicket(t *testing.T) {
	ctx := context.Background()

	t.Run("Success", func(t *testing.T) {
		database := newTestDB(t)
		ticketRepo := repositories.NewTicketRepo(database)
		admin := seedTicketAdmin(t, database, testmodels.NewAdminLoginUser(), "BR")

		ticket := testmodels.NewTicket(
			uuid.Must(uuid.NewV7()).String(),
			"Jão",
			"jao@mail.com",
			"Fiocruz",
			"Wrong password",
			"Cannot access my account.",
			&admin,
		)
		seedTicket(t, database, ticket, time.Now().UTC())

		err := ticketRepo.DeleteTicket(ctx, &ticket)
		assert.NoError(t, err)

		result, err := ticketRepo.GetTicketByID(ctx, ticket.ID)
		assert.ErrorIs(t, err, apperrors.ErrNotFound)
		assert.Nil(t, result)
	})

	t.Run("Error - Not Found", func(t *testing.T) {
		database := newTestDB(t)
		ticketRepo := repositories.NewTicketRepo(database)

		err := ticketRepo.DeleteTicket(ctx, &models.Ticket{ID: uuid.New()})

		assert.ErrorIs(t, err, apperrors.ErrNotFound)
	})

	t.Run("Error", func(t *testing.T) {
		database := newTestDB(t)
		ticketRepo := repositories.NewTicketRepo(database)
		dropTicketsTable(t, database)

		err := ticketRepo.DeleteTicket(ctx, &models.Ticket{ID: uuid.New()})

		assert.Error(t, err)
	})
}

func TestUnassignTicketsByAdminID(t *testing.T) {
	ctx := context.Background()

	t.Run("Success", func(t *testing.T) {
		database := newTestDB(t)
		ticketRepo := repositories.NewTicketRepo(database)

		admin1 := seedTicketAdmin(t, database, testmodels.NewAdminLoginUser(), "BR")

		admin2 := testmodels.NewAdminLoginUser()
		admin2.ID = uuid.Must(uuid.NewV7())
		admin2.Username = "admin2"
		admin2.Email = "admin2@mail.com"
		admin2 = seedTicketAdmin(t, database, admin2, "US")

		assignedToAdmin1 := testmodels.NewTicket(
			uuid.Must(uuid.NewV7()).String(), "Jão", "jao@mail.com", "Fiocruz",
			"Wrong password", "Cannot access my account.", &admin1,
		)
		assignedToAdmin1.Status = models.TicketStatusInProgress

		assignedToAdmin2 := testmodels.NewTicket(
			uuid.Must(uuid.NewV7()).String(), "Pedro", "pedro@mail.com", "UFRJ",
			"Login error", "Cannot log in.", &admin2,
		)
		assignedToAdmin2.Status = models.TicketStatusInProgress

		unassigned := testmodels.NewTicket(
			uuid.Must(uuid.NewV7()).String(), "Maria", "maria@mail.com", "INCA",
			"Wrong username", "Cannot access my account.", nil,
		)

		now := time.Now().UTC()
		seedTicket(t, database, assignedToAdmin1, now)
		seedTicket(t, database, assignedToAdmin2, now.Add(time.Second))
		seedTicket(t, database, unassigned, now.Add(2*time.Second))

		err := ticketRepo.UnassignTicketsByAdminID(ctx, admin1.ID)
		assert.NoError(t, err)

		res1, err := ticketRepo.GetTicketByID(ctx, assignedToAdmin1.ID)
		assert.NoError(t, err)
		assert.Nil(t, res1.AdminID)
		assert.Nil(t, res1.Admin)
		assert.Equal(t, models.TicketStatusOpen, res1.Status)

		res2, err := ticketRepo.GetTicketByID(ctx, assignedToAdmin2.ID)
		assert.NoError(t, err)
		if assert.NotNil(t, res2.AdminID) {
			assert.Equal(t, admin2.ID, *res2.AdminID)
		}
		assert.Equal(t, models.TicketStatusInProgress, res2.Status)

		res3, err := ticketRepo.GetTicketByID(ctx, unassigned.ID)
		assert.NoError(t, err)
		assert.Nil(t, res3.AdminID)
		assert.Equal(t, models.TicketStatusOpen, res3.Status)
	})

	t.Run("Error", func(t *testing.T) {
		database := newTestDB(t)
		ticketRepo := repositories.NewTicketRepo(database)
		dropTicketsTable(t, database)

		err := ticketRepo.UnassignTicketsByAdminID(ctx, uuid.New())

		assert.Error(t, err)
	})
}

func TestDeleteUserTicketAdminSetNull(t *testing.T) {
	ctx := context.Background()

	t.Run("Success", func(t *testing.T) {
		database := newTestDB(t)
		ticketRepo := repositories.NewTicketRepo(database)
		userRepo := repositories.NewUserRepo(database)

		admin := seedTicketAdmin(t, database, testmodels.NewAdminLoginUser(), "BR")

		ticket := testmodels.NewTicket(
			uuid.Must(uuid.NewV7()).String(), "Jão", "jao@mail.com", "Fiocruz",
			"Wrong password", "Cannot access my account.", &admin,
		)
		ticket.Status = models.TicketStatusInProgress
		seedTicket(t, database, ticket, time.Now().UTC())

		err := userRepo.DeleteUser(ctx, &admin)
		assert.NoError(t, err)

		result, err := ticketRepo.GetTicketByID(ctx, ticket.ID)
		assert.NoError(t, err)
		assert.Nil(t, result.AdminID)
		assert.Nil(t, result.Admin)
		assert.Equal(t, models.TicketStatusInProgress, result.Status)
	})
}

func TestGetTicketByToken(t *testing.T) {
	ctx := context.Background()

	t.Run("Success", func(t *testing.T) {
		database := newTestDB(t)
		ticketRepo := repositories.NewTicketRepo(database)

		admin := seedTicketAdmin(t, database, testmodels.NewAdminLoginUser(), "BR")
		ticket := testmodels.NewTicket(
			uuid.Must(uuid.NewV7()).String(),
			"Jão", "jao@mail.com", "Fiocruz",
			"Wrong password", "Cannot access my account.", &admin,
		)
		ticket.AccessToken = "unique-token-1"
		seedTicket(t, database, ticket, time.Now().UTC())

		res, err := ticketRepo.GetTicketByToken(ctx, "unique-token-1")

		assert.NoError(t, err)
		if assert.NotNil(t, res) {
			assert.Equal(t, ticket.ID, res.ID)
			assert.Equal(t, ticket.AccessToken, res.AccessToken)
			if assert.NotNil(t, res.Admin) {
				assert.Equal(t, admin.ID, res.Admin.ID)
				assert.Equal(t, admin.Language, res.Admin.Language)
			}
		}
	})

	t.Run("Error - Not Found", func(t *testing.T) {
		database := newTestDB(t)
		ticketRepo := repositories.NewTicketRepo(database)

		res, err := ticketRepo.GetTicketByToken(ctx, "missing-token")

		assert.ErrorIs(t, err, apperrors.ErrNotFound)
		assert.Nil(t, res)
	})

	t.Run("Error", func(t *testing.T) {
		database := newTestDB(t)
		ticketRepo := repositories.NewTicketRepo(database)
		dropTicketsTable(t, database)

		res, err := ticketRepo.GetTicketByToken(ctx, "any-token")

		assert.Error(t, err)
		assert.Nil(t, res)
	})
}

func seedTicketMessage(t *testing.T, database db.Database,
	msg models.TicketMessage, createdAt time.Time) {
	t.Helper()

	var adminID any
	if msg.AdminID != nil {
		adminID = *msg.AdminID
	}

	_, err := database.DB().ExecContext(context.Background(),
		`INSERT INTO ticket_messages (id, ticket_id, sender_type, admin_id, message, created_at)
         VALUES ($1, $2, $3, $4, $5, $6)`,
		msg.ID, msg.TicketID, msg.SenderType, adminID, msg.Message, createdAt)
	if err != nil {
		t.Fatalf("failed to seed ticket message: %v", err)
	}
}

func dropTicketMessagesTable(t *testing.T, database db.Database) {
	t.Helper()

	_, err := database.DB().ExecContext(context.Background(),
		"DROP TABLE IF EXISTS ticket_messages CASCADE")
	if err != nil {
		t.Fatalf("failed to drop ticket_messages table: %v", err)
	}
}

func TestCreateTicketMessage(t *testing.T) {
	ctx := context.Background()

	t.Run("Success - Pre-Generated UUIDv7 With Admin", func(t *testing.T) {
		database := newTestDB(t)
		ticketRepo := repositories.NewTicketRepo(database)

		admin := seedTicketAdmin(t, database, testmodels.NewAdminLoginUser(), "BR")
		ticket := testmodels.NewTicket(
			uuid.Must(uuid.NewV7()).String(),
			"Jão", "jao@mail.com", "Fiocruz",
			"Wrong password", "Cannot access my account.", &admin,
		)
		seedTicket(t, database, ticket, time.Now().UTC())

		msgID := uuid.Must(uuid.NewV7())
		msg := models.TicketMessage{
			ID:         msgID,
			TicketID:   ticket.ID,
			SenderType: models.TicketMessageSenderAdmin,
			AdminID:    &admin.ID,
			Message:    "Hello, please try resetting your password.",
		}

		err := ticketRepo.CreateTicketMessage(ctx, &msg)

		assert.NoError(t, err)
		assert.Equal(t, msgID, msg.ID)
		assert.False(t, msg.CreatedAt.IsZero())
	})

	t.Run("Success - Auto-Generated UUIDv7 Collaborator", func(t *testing.T) {
		database := newTestDB(t)
		ticketRepo := repositories.NewTicketRepo(database)

		ticket := testmodels.NewTicket(
			uuid.Must(uuid.NewV7()).String(),
			"Maria", "maria@mail.com", "INCA",
			"Login issue", "Cannot log in.", nil,
		)
		seedTicket(t, database, ticket, time.Now().UTC())

		msg := models.TicketMessage{
			TicketID:   ticket.ID,
			SenderType: models.TicketMessageSenderCollaborator,
			Message:    "I tried, still failing.",
		}

		err := ticketRepo.CreateTicketMessage(ctx, &msg)

		assert.NoError(t, err)
		assert.NotEqual(t, uuid.Nil, msg.ID)
		assert.False(t, msg.CreatedAt.IsZero())
	})

	t.Run("Error", func(t *testing.T) {
		database := newTestDB(t)
		ticketRepo := repositories.NewTicketRepo(database)
		dropTicketMessagesTable(t, database)

		err := ticketRepo.CreateTicketMessage(ctx, &models.TicketMessage{
			TicketID:   uuid.New(),
			SenderType: models.TicketMessageSenderCollaborator,
			Message:    "hi",
		})

		assert.Error(t, err)
	})
}

func TestGetTicketMessagesByTicketID(t *testing.T) {
	ctx := context.Background()

	t.Run("Success", func(t *testing.T) {
		database := newTestDB(t)
		ticketRepo := repositories.NewTicketRepo(database)

		admin := seedTicketAdmin(t, database, testmodels.NewAdminLoginUser(), "BR")
		ticket := testmodels.NewTicket(
			uuid.Must(uuid.NewV7()).String(),
			"Jão", "jao@mail.com", "Fiocruz",
			"Wrong password", "Cannot access my account.", &admin,
		)
		seedTicket(t, database, ticket, time.Now().UTC())

		baseTime := time.Now().UTC().Add(-time.Hour).Truncate(time.Microsecond)
		msg1 := models.TicketMessage{
			ID:         uuid.Must(uuid.NewV7()),
			TicketID:   ticket.ID,
			SenderType: models.TicketMessageSenderAdmin,
			AdminID:    &admin.ID,
			Message:    "Hello, please try resetting your password.",
		}
		msg2 := models.TicketMessage{
			ID:         uuid.Must(uuid.NewV7()),
			TicketID:   ticket.ID,
			SenderType: models.TicketMessageSenderCollaborator,
			Message:    "I tried, still failing.",
		}
		seedTicketMessage(t, database, msg1, baseTime)
		seedTicketMessage(t, database, msg2, baseTime.Add(time.Minute))

		msgs, err := ticketRepo.GetTicketMessagesByTicketID(ctx, ticket.ID)

		assert.NoError(t, err)
		assert.Len(t, msgs, 2)
		assert.Equal(t, msg1.ID, msgs[0].ID)
		assert.Equal(t, models.TicketMessageSenderAdmin, msgs[0].SenderType)
		if assert.NotNil(t, msgs[0].Admin) {
			assert.Equal(t, admin.ID, msgs[0].Admin.ID)
			assert.Equal(t, admin.Name, msgs[0].Admin.Name)
		}
		assert.Equal(t, msg2.ID, msgs[1].ID)
		assert.Equal(t, models.TicketMessageSenderCollaborator, msgs[1].SenderType)
		assert.Nil(t, msgs[1].Admin)
	})

	t.Run("Error", func(t *testing.T) {
		database := newTestDB(t)
		ticketRepo := repositories.NewTicketRepo(database)
		dropTicketMessagesTable(t, database)

		msgs, err := ticketRepo.GetTicketMessagesByTicketID(ctx, uuid.New())

		assert.Error(t, err)
		assert.Nil(t, msgs)
	})
}

func TestGetTicketMessageByID(t *testing.T) {
	ctx := context.Background()

	t.Run("Success", func(t *testing.T) {
		database := newTestDB(t)
		ticketRepo := repositories.NewTicketRepo(database)

		admin := seedTicketAdmin(t, database, testmodels.NewAdminLoginUser(), "BR")
		ticket := testmodels.NewTicket(
			uuid.Must(uuid.NewV7()).String(),
			"Jão", "jao@mail.com", "Fiocruz",
			"Wrong password", "Cannot access my account.", &admin,
		)
		seedTicket(t, database, ticket, time.Now().UTC())

		msg := models.TicketMessage{
			ID:         uuid.Must(uuid.NewV7()),
			TicketID:   ticket.ID,
			SenderType: models.TicketMessageSenderAdmin,
			AdminID:    &admin.ID,
			Message:    "Hello, please try resetting your password.",
		}
		seedTicketMessage(t, database, msg, time.Now().UTC())

		fetched, err := ticketRepo.GetTicketMessageByID(ctx, msg.ID)

		assert.NoError(t, err)
		if assert.NotNil(t, fetched) {
			assert.Equal(t, msg.ID, fetched.ID)
			assert.Equal(t, ticket.ID, fetched.TicketID)
			assert.Equal(t, msg.Message, fetched.Message)
			if assert.NotNil(t, fetched.Admin) {
				assert.Equal(t, admin.Username, fetched.Admin.Username)
			}
		}
	})

	t.Run("Error - Not Found", func(t *testing.T) {
		database := newTestDB(t)
		ticketRepo := repositories.NewTicketRepo(database)

		fetched, err := ticketRepo.GetTicketMessageByID(ctx, uuid.New())

		assert.ErrorIs(t, err, apperrors.ErrNotFound)
		assert.Nil(t, fetched)
	})

	t.Run("Error", func(t *testing.T) {
		database := newTestDB(t)
		ticketRepo := repositories.NewTicketRepo(database)
		dropTicketMessagesTable(t, database)

		fetched, err := ticketRepo.GetTicketMessageByID(ctx, uuid.New())

		assert.Error(t, err)
		assert.Nil(t, fetched)
	})
}
