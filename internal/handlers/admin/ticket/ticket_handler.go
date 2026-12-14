package ticket

import (
	"context"
	"net/http"

	"github.com/CABGenOrg/cabgen_backend/internal/dtos"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/handlererrors"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/presenters"
	"github.com/CABGenOrg/cabgen_backend/internal/responses"
	"github.com/CABGenOrg/cabgen_backend/internal/translation"
	"github.com/CABGenOrg/cabgen_backend/internal/validations"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type TicketService interface {
	FindAll(ctx context.Context, filter dtos.TicketFilter) (
		[]models.Ticket, error)
	FindByID(ctx context.Context, ID uuid.UUID) (*models.Ticket, error)
	Assign(ctx context.Context, ticketID, adminID uuid.UUID) (
		*models.Ticket, error)
	Resolve(ctx context.Context, ticketID uuid.UUID) (
		*models.Ticket, error)
	Delete(ctx context.Context, ticketID uuid.UUID) error
	FindMessagesByTicketID(ctx context.Context, ticketID uuid.UUID) (
		[]models.TicketMessage, error)
	ReplyAsAdmin(ctx context.Context, ticketID, adminID uuid.UUID,
		input dtos.CreateTicketMessageInput) (*models.TicketMessage, error)
}

type AdminTicketHandler struct {
	Service TicketService
}

func NewAdminTicketHandler(svc TicketService) *AdminTicketHandler {
	return &AdminTicketHandler{
		Service: svc,
	}
}

func (h *AdminTicketHandler) GetTickets(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAdminTicketsGet, nil)
	var filter dtos.TicketFilter

	if err := c.ShouldBindQuery(&filter); err != nil {
		validations.SetAuditEvent(c, models.AuditEventAdminTicketsGetFailed, nil)
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer,
				responses.InvalidQueryParamError),
		})
		return
	}

	tickets, err := h.Service.FindAll(c.Request.Context(), filter)
	if err != nil {
		validations.SetAuditEvent(c, models.AuditEventAdminTicketsGetFailed, nil)
		code, errMsg := handlererrors.HandleTicketError(err)
		c.JSON(code, responses.APIResponse{
			Error: responses.GetResponse(localizer, errMsg),
		})
		return
	}

	c.JSON(http.StatusOK, responses.APIResponse{
		Data: presenters.ToTicketResponses(tickets),
	})
}

func (h *AdminTicketHandler) GetTicketByID(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAdminTicketsGetByID, nil)
	rawID := c.Param("ticketId")

	id, err := uuid.Parse(rawID)
	if err != nil {
		validations.SetAuditEvent(c, models.AuditEventAdminTicketsGetByIDFailed, nil)
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer, responses.InvalidURLID),
		})
		return
	}

	ticket, err := h.Service.FindByID(c.Request.Context(), id)
	if err != nil {
		validations.SetAuditEvent(c, models.AuditEventAdminTicketsGetByIDFailed, nil)
		code, errMsg := handlererrors.HandleTicketError(err)
		c.JSON(code, responses.APIResponse{
			Error: responses.GetResponse(localizer, errMsg),
		})
		return
	}

	validations.SetAuditEvent(c, models.AuditEventAdminTicketsGetByID, map[string]string{"ticket_id": rawID})

	c.JSON(http.StatusOK, responses.APIResponse{
		Data: presenters.ToTicketResponse(ticket),
	})
}

func (h *AdminTicketHandler) Assign(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAdminTicketsAssign, nil)
	rawID := c.Param("ticketId")

	id, err := uuid.Parse(rawID)
	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminTicketsAssignFailed,
			map[string]string{"ticket_id": rawID})
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer, responses.InvalidURLID),
		})
		return
	}

	userToken, ok := validations.GetUserTokenFromContext(c)
	if !ok {
		validations.SetAuditEvent(c,
			models.AuditEventAdminTicketsAssignFailed,
			map[string]string{"ticket_id": rawID})
		c.JSON(http.StatusUnauthorized, responses.APIResponse{
			Error: responses.GetResponse(localizer, responses.UnauthorizedError),
		})
		return
	}

	ticket, err := h.Service.Assign(c.Request.Context(), id, userToken.ID)
	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminTicketsAssignFailed,
			map[string]string{"ticket_id": rawID})
		code, errMsg := handlererrors.HandleTicketError(err)
		c.JSON(code, responses.APIResponse{
			Error: responses.GetResponse(localizer, errMsg),
		})
		return
	}

	c.JSON(http.StatusOK, responses.APIResponse{
		Data: presenters.ToTicketResponse(ticket),
	})
}

func (h *AdminTicketHandler) Resolve(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAdminTicketsResolve, nil)
	rawID := c.Param("ticketId")

	id, err := uuid.Parse(rawID)
	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminTicketsResolveFailed,
			map[string]string{"ticket_id": rawID})
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer, responses.InvalidURLID),
		})
		return
	}

	ticket, err := h.Service.Resolve(c.Request.Context(), id)
	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminTicketsResolveFailed,
			map[string]string{"ticket_id": rawID})
		code, errMsg := handlererrors.HandleTicketError(err)
		c.JSON(code, responses.APIResponse{
			Error: responses.GetResponse(localizer, errMsg),
		})
		return
	}

	c.JSON(http.StatusOK, responses.APIResponse{
		Data: presenters.ToTicketResponse(ticket),
	})
}

func (h *AdminTicketHandler) DeleteTicket(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAdminTicketsDelete, nil)
	rawID := c.Param("ticketId")

	id, err := uuid.Parse(rawID)
	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminTicketsDeleteFailed,
			map[string]string{"ticket_id": rawID})
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer, responses.InvalidURLID),
		})
		return
	}

	if err = h.Service.Delete(c.Request.Context(), id); err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminTicketsDeleteFailed,
			map[string]string{"ticket_id": rawID})
		code, errMsg := handlererrors.HandleTicketError(err)
		c.JSON(code, responses.APIResponse{
			Error: responses.GetResponse(localizer, errMsg),
		})
		return
	}

	validations.SetAuditEvent(c, models.AuditEventAdminTicketsDelete, map[string]string{"ticket_id": rawID})

	c.JSON(http.StatusOK, responses.APIResponse{
		Message: responses.GetResponse(localizer, responses.TicketDelete),
	})
}

func (h *AdminTicketHandler) GetMessages(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAdminTicketsGetMessages, nil)
	rawID := c.Param("ticketId")

	id, err := uuid.Parse(rawID)
	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminTicketsGetMessagesFailed,
			map[string]string{"ticket_id": rawID})
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer, responses.InvalidURLID),
		})
		return
	}

	msgs, err := h.Service.FindMessagesByTicketID(c.Request.Context(), id)
	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminTicketsGetMessagesFailed,
			map[string]string{"ticket_id": rawID})
		code, errMsg := handlererrors.HandleTicketError(err)
		c.JSON(code, responses.APIResponse{
			Error: responses.GetResponse(localizer, errMsg),
		})
		return
	}

	validations.SetAuditEvent(c, models.AuditEventAdminTicketsGetMessages,
		map[string]string{"ticket_id": rawID})

	c.JSON(http.StatusOK, responses.APIResponse{
		Data: presenters.ToTicketMessageResponses(msgs),
	})
}

func (h *AdminTicketHandler) Reply(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAdminTicketsReply, nil)
	rawID := c.Param("ticketId")

	id, err := uuid.Parse(rawID)
	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminTicketsReplyFailed,
			map[string]string{"ticket_id": rawID})
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer, responses.InvalidURLID),
		})
		return
	}

	userToken, ok := validations.GetUserTokenFromContext(c)
	if !ok {
		validations.SetAuditEvent(c,
			models.AuditEventAdminTicketsReplyFailed,
			map[string]string{"ticket_id": rawID})
		c.JSON(http.StatusUnauthorized, responses.APIResponse{
			Error: responses.GetResponse(localizer, responses.UnauthorizedError),
		})
		return
	}

	var input dtos.CreateTicketMessageInput
	if errMsg, valid := validations.Validate(c, localizer, &input); !valid {
		validations.SetAuditEvent(c,
			models.AuditEventAdminTicketsReplyFailed,
			map[string]string{"ticket_id": rawID})
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: errMsg,
		})
		return
	}

	msg, err := h.Service.ReplyAsAdmin(c.Request.Context(), id,
		userToken.ID, input)
	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminTicketsReplyFailed,
			map[string]string{"ticket_id": rawID})
		code, errMsg := handlererrors.HandleTicketError(err)
		c.JSON(code, responses.APIResponse{
			Error: responses.GetResponse(localizer, errMsg),
		})
		return
	}

	validations.SetAuditEvent(c, models.AuditEventAdminTicketsReply,
		map[string]string{"ticket_id": rawID})

	c.JSON(http.StatusCreated, responses.APIResponse{
		Message: responses.GetResponse(localizer,
			responses.TicketMessageCreationSuccess),
		Data: presenters.ToTicketMessageResponse(msg),
	})
}
