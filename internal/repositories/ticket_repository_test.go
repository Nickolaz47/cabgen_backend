package repositories_test

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/CABGenOrg/cabgen_backend/internal/db"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/repositories"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils"
	testmodels "github.com/CABGenOrg/cabgen_backend/internal/testutils/models"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

const ticketsMigrationsDir = "../migrations"

func newTicketTestDB(t *testing.T) db.Database {
	t.Helper()

	database, cleanup, err := testutils.NewMockPostgresDB(
		context.Background(), ticketsMigrationsDir)
	if err != nil {
		t.Fatalf("failed to start test database: %v", err)
	}
	t.Cleanup(cleanup)

	return database
}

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

	_, err := database.SQLDB().ExecContext(context.Background(),
		`INSERT INTO tickets (
			id, name, email, institution, subject, message, status,
			language, admin_id, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7,
			$8, $9, $10, $10
		)`,
		ticket.ID, ticket.Name, ticket.Email, ticket.Institution,
		ticket.Subject, ticket.Message, ticket.Status,
		lang, adminID, createdAt)
	if err != nil {
		t.Fatalf("failed to seed ticket: %v", err)
	}
}

func dropTicketsTable(t *testing.T, database db.Database) {
	t.Helper()

	_, err := database.SQLDB().ExecContext(context.Background(),
		"DROP TABLE IF EXISTS tickets CASCADE")
	if err != nil {
		t.Fatalf("failed to drop tickets table: %v", err)
	}
}

func TestNewTicketRepo(t *testing.T) {
	database := newTicketTestDB(t)
	ticketRepo := repositories.NewTicketRepo(database)

	assert.NotEmpty(t, ticketRepo)
}

func TestGetTickets(t *testing.T) {
	ctx := context.Background()

	setupTickets := func(t *testing.T) (db.Database, repositories.TicketRepository,
		models.User, models.User, models.Ticket, models.Ticket, models.Ticket) {
		t.Helper()

		database := newTicketTestDB(t)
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

		tickets, err := ticketRepo.GetTickets(ctx, models.TicketFilter{})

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

		tickets, err := ticketRepo.GetTickets(ctx, models.TicketFilter{
			Status: models.TicketStatusResolved,
		})

		assert.NoError(t, err)
		assert.Len(t, tickets, 1)
		assert.Equal(t, ticket2.ID, tickets[0].ID)
		assert.Equal(t, models.TicketStatusResolved, tickets[0].Status)
	})

	t.Run("Success - Filter By AdminID", func(t *testing.T) {
		_, ticketRepo, admin1, _, ticket1, _, _ := setupTickets(t)

		tickets, err := ticketRepo.GetTickets(ctx, models.TicketFilter{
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
		database := newTicketTestDB(t)
		ticketRepo := repositories.NewTicketRepo(database)
		dropTicketsTable(t, database)

		tickets, err := ticketRepo.GetTickets(ctx, models.TicketFilter{})

		assert.Empty(t, tickets)
		assert.Error(t, err)
	})
}

func TestGetTicketByID(t *testing.T) {
	ctx := context.Background()

	t.Run("Success - With Admin", func(t *testing.T) {
		database := newTicketTestDB(t)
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
		database := newTicketTestDB(t)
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
		database := newTicketTestDB(t)
		ticketRepo := repositories.NewTicketRepo(database)

		result, err := ticketRepo.GetTicketByID(ctx, uuid.New())

		assert.ErrorIs(t, err, repositories.ErrNotFound)
		assert.Nil(t, result)
	})

	t.Run("Error", func(t *testing.T) {
		database := newTicketTestDB(t)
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
		database := newTicketTestDB(t)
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
		err = database.SQLDB().QueryRowContext(ctx,
			`SELECT name, status, language, admin_id::text FROM tickets WHERE id = $1`,
			ticket.ID).Scan(&name, &status, &lang, &adminID)
		assert.NoError(t, err)
		assert.Equal(t, ticket.Name, name)
		assert.Equal(t, models.TicketStatusOpen, status)
		assert.Equal(t, "pt", lang)
		assert.False(t, adminID.Valid)
	})

	t.Run("Success - Auto-Generated UUIDv7", func(t *testing.T) {
		database := newTicketTestDB(t)
		ticketRepo := repositories.NewTicketRepo(database)

		ticket := models.Ticket{
			Name:        "Maria",
			Email:       "maria@mail.com",
			Institution: "INCA",
			Subject:     "New account",
			Message:     "Please create my account.",
			Status:      models.TicketStatusOpen,
			Language:    "en",
		}

		err := ticketRepo.CreateTicket(ctx, &ticket)
		assert.NoError(t, err)
		assert.NotEqual(t, uuid.Nil, ticket.ID)
		assert.False(t, ticket.CreatedAt.IsZero())
		assert.False(t, ticket.UpdatedAt.IsZero())
	})

	t.Run("Success - With Admin", func(t *testing.T) {
		database := newTicketTestDB(t)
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
		err = database.SQLDB().QueryRowContext(ctx,
			`SELECT admin_id FROM tickets WHERE id = $1`,
			ticket.ID).Scan(&adminID)
		assert.NoError(t, err)
		assert.Equal(t, admin.ID, adminID)
	})

	t.Run("Error", func(t *testing.T) {
		database := newTicketTestDB(t)
		ticketRepo := repositories.NewTicketRepo(database)
		dropTicketsTable(t, database)

		err := ticketRepo.CreateTicket(ctx, &models.Ticket{})

		assert.Error(t, err)
	})
}

func TestUpdateTicket(t *testing.T) {
	ctx := context.Background()

	t.Run("Success", func(t *testing.T) {
		database := newTicketTestDB(t)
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
		err = database.SQLDB().QueryRowContext(ctx,
			`SELECT status, admin_id FROM tickets WHERE id = $1`,
			ticket.ID).Scan(&status, &savedAdminID)
		assert.NoError(t, err)
		assert.Equal(t, models.TicketStatusInProgress, status)
		assert.Equal(t, admin.ID, savedAdminID)
	})

	t.Run("Error - Not Found", func(t *testing.T) {
		database := newTicketTestDB(t)
		ticketRepo := repositories.NewTicketRepo(database)

		err := ticketRepo.UpdateTicket(ctx, &models.Ticket{
			ID:       uuid.New(),
			Status:   models.TicketStatusResolved,
			Language: "en",
		})

		assert.ErrorIs(t, err, repositories.ErrNotFound)
	})

	t.Run("Error", func(t *testing.T) {
		database := newTicketTestDB(t)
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
		database := newTicketTestDB(t)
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
		assert.ErrorIs(t, err, repositories.ErrNotFound)
		assert.Nil(t, result)
	})

	t.Run("Error - Not Found", func(t *testing.T) {
		database := newTicketTestDB(t)
		ticketRepo := repositories.NewTicketRepo(database)

		err := ticketRepo.DeleteTicket(ctx, &models.Ticket{ID: uuid.New()})

		assert.ErrorIs(t, err, repositories.ErrNotFound)
	})

	t.Run("Error", func(t *testing.T) {
		database := newTicketTestDB(t)
		ticketRepo := repositories.NewTicketRepo(database)
		dropTicketsTable(t, database)

		err := ticketRepo.DeleteTicket(ctx, &models.Ticket{ID: uuid.New()})

		assert.Error(t, err)
	})
}

func TestUnassignTicketsByAdminID(t *testing.T) {
	ctx := context.Background()

	t.Run("Success", func(t *testing.T) {
		database := newTicketTestDB(t)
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
		database := newTicketTestDB(t)
		ticketRepo := repositories.NewTicketRepo(database)
		dropTicketsTable(t, database)

		err := ticketRepo.UnassignTicketsByAdminID(ctx, uuid.New())

		assert.Error(t, err)
	})
}

func TestDeleteUserTicketAdminSetNull(t *testing.T) {
	ctx := context.Background()

	t.Run("Success", func(t *testing.T) {
		database := newTicketTestDB(t)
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
