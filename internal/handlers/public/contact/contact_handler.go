package contact

import (
	"context"
	"net/http"
	"strings"

	"github.com/CABGenOrg/cabgen_backend/internal/dtos"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/handlererrors"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/presenters"
	"github.com/CABGenOrg/cabgen_backend/internal/responses"
	"github.com/CABGenOrg/cabgen_backend/internal/translation"
	"github.com/CABGenOrg/cabgen_backend/internal/validations"
	"github.com/gin-gonic/gin"
)

type TicketService interface {
	Create(ctx context.Context, input dtos.CreateTicketInput,
		language string) (*models.Ticket, error)
	FindByToken(ctx context.Context, rawToken string) (*models.Ticket, error)
	ReplyAsUser(ctx context.Context, rawToken string,
		input dtos.CreateTicketMessageInput) (*models.TicketMessage, string,
		error)
}

type TicketHandler struct {
	Service TicketService
}

func NewTicketHandler(svc TicketService) *TicketHandler {
	return &TicketHandler{
		Service: svc,
	}
}

func (h *TicketHandler) CreateTicket(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	language := translation.GetLanguageFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventContact, nil)

	var newTicket dtos.CreateTicketInput
	if errMsg, valid := validations.Validate(c, localizer, &newTicket); !valid {
		validations.SetAuditEvent(c, models.AuditEventContactFailed, nil)
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: errMsg,
		})
		return
	}

	ticket, err := h.Service.Create(c.Request.Context(), newTicket, language)

	if err != nil {
		validations.SetAuditEvent(c, models.AuditEventContactFailed, map[string]string{"auth_identity": newTicket.Email})
		code, errMsg := handlererrors.HandleTicketError(err)
		c.JSON(code, responses.APIResponse{
			Error: responses.GetResponse(localizer, errMsg),
		})
		return
	}

	validations.SetAuditEvent(c, models.AuditEventContact, map[string]string{"ticket_id": ticket.ID.String()})
	c.JSON(http.StatusCreated, responses.APIResponse{
		Message: responses.GetResponse(localizer, responses.TicketCreationSuccess),
		Data:    presenters.ToTicketResponse(ticket),
	})
}

func (h *TicketHandler) GetTicketByToken(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	language := translation.GetLanguageFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventContactTicketGet, nil)

	rawToken := strings.TrimSpace(c.Param("token"))
	if rawToken == "" {
		validations.SetAuditEvent(c, models.AuditEventContactTicketGetFailed,
			nil)
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer, responses.InvalidURLID),
		})
		return
	}

	ticket, err := h.Service.FindByToken(c.Request.Context(), rawToken)
	if err != nil {
		validations.SetAuditEvent(c, models.AuditEventContactTicketGetFailed,
			nil)
		code, errMsg := handlererrors.HandleTicketError(err)
		c.JSON(code, responses.APIResponse{
			Error: responses.GetResponse(localizer, errMsg),
		})
		return
	}

	validations.SetAuditEvent(c, models.AuditEventContactTicketGet,
		map[string]string{"ticket_id": ticket.ID.String()})
	c.JSON(http.StatusOK, responses.APIResponse{
		Data: presenters.ToPublicTicketResponse(ticket, language),
	})
}

func (h *TicketHandler) ReplyTicket(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	language := translation.GetLanguageFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventContactTicketReply, nil)

	rawToken := strings.TrimSpace(c.Param("token"))
	if rawToken == "" {
		validations.SetAuditEvent(c, models.AuditEventContactTicketReplyFailed,
			nil)
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer, responses.InvalidURLID),
		})
		return
	}

	var input dtos.CreateTicketMessageInput
	if errMsg, valid := validations.Validate(c, localizer, &input); !valid {
		validations.SetAuditEvent(c, models.AuditEventContactTicketReplyFailed,
			nil)
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: errMsg,
		})
		return
	}

	msg, ticketName, err := h.Service.ReplyAsUser(c.Request.Context(),
		rawToken, input)
	if err != nil {
		validations.SetAuditEvent(c, models.AuditEventContactTicketReplyFailed,
			nil)
		code, errMsg := handlererrors.HandleTicketError(err)
		c.JSON(code, responses.APIResponse{
			Error: responses.GetResponse(localizer, errMsg),
		})
		return
	}

	validations.SetAuditEvent(c, models.AuditEventContactTicketReply,
		map[string]string{"ticket_id": msg.TicketID.String()})
	c.JSON(http.StatusCreated, responses.APIResponse{
		Message: responses.GetResponse(localizer,
			responses.TicketMessageCreationSuccess),
		Data: presenters.ToPublicTicketMessageResponse(msg, ticketName,
			language),
	})
}
