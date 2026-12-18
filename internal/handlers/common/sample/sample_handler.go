package sample

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"hash"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/CABGenOrg/cabgen_backend/internal/dtos"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/handlererrors"
	"github.com/CABGenOrg/cabgen_backend/internal/logging"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/presenters"
	"github.com/CABGenOrg/cabgen_backend/internal/responses"
	"github.com/CABGenOrg/cabgen_backend/internal/translation"
	"github.com/CABGenOrg/cabgen_backend/internal/utils"
	"github.com/CABGenOrg/cabgen_backend/internal/validations"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/xuri/excelize/v2"
)

type SampleService interface {
	PrepareSampleFolder(ctx context.Context, userID,
		sampleID uuid.UUID) (string, error)
	GetSampleForUpload(ctx context.Context,
		sampleID uuid.UUID) (*models.Sample, error)
	FindAll(ctx context.Context, input string, userID uuid.UUID,
		offset int) ([]models.Sample, int, error)
	FindByID(ctx context.Context, sampleID,
		userID uuid.UUID) (*models.Sample, error)
	Create(ctx context.Context, input dtos.SampleCreateDTO) (*models.Sample, error)
	CreateMany(ctx context.Context, inputs []dtos.SampleCreateDTO) (int, error)
	AttachFiles(ctx context.Context, sampleID, userID uuid.UUID,
		input dtos.SampleAttachmentInput) error
	Update(ctx context.Context, sampleID, userID uuid.UUID,
		input dtos.SampleUpdateDTO) (*models.Sample, error)
	Delete(ctx context.Context, sampleID, userID uuid.UUID) error
}

type TemplateService interface {
	CreateTemplateTable(ctx context.Context,
		language string) (*excelize.File, error)
	ValidateTemplateTable(ctx context.Context, language string,
		file *excelize.File) ([]dtos.SampleCreateInput, error)
}

type Scope int

const (
	ScopeSelf Scope = iota // filters by userID
	ScopeAll               // no filter, returns all data
)

const statusClientClosedRequest = 499
const defaultMaxUploadSize int64 = 10240 << 20

type stagedUpload struct {
	tmpPath  string
	dstPath  string
	promoted bool
}

type Config struct {
	MaxUploadSize int64
}

type SampleHandler struct {
	Service         SampleService
	TemplateService TemplateService
	Scope           Scope
	Config          Config
}

func NewSampleHandler(svc SampleService,
	templateSvc TemplateService, cfg Config) *SampleHandler {
	if cfg.MaxUploadSize <= 0 {
		cfg.MaxUploadSize = defaultMaxUploadSize
	}
	return &SampleHandler{
		Service:         svc,
		TemplateService: templateSvc,
		Scope:           ScopeSelf,
		Config:          cfg,
	}
}

func NewAdminSampleHandler(svc SampleService,
	templateSvc TemplateService, cfg Config) *SampleHandler {
	if cfg.MaxUploadSize <= 0 {
		cfg.MaxUploadSize = defaultMaxUploadSize
	}
	return &SampleHandler{
		Service:         svc,
		TemplateService: templateSvc,
		Scope:           ScopeAll,
		Config:          cfg,
	}
}

func (h *SampleHandler) DownloadSampleTemplate(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	language := translation.GetLanguageFromContext(c)
	event, failedEvent := models.AuditEventSamplesDownloadTemplate,
		models.AuditEventSamplesDownloadTemplateFailed
	if h.Scope == ScopeAll {
		event, failedEvent = models.AuditEventAdminSamplesDownloadTemplate,
			models.AuditEventAdminSamplesDownloadTemplateFailed
	}
	validations.SetAuditEvent(c, event, nil)

	f, err := h.TemplateService.CreateTemplateTable(c.Request.Context(),
		language)
	if err != nil {
		validations.SetAuditEvent(c, failedEvent, nil)
		c.JSON(http.StatusInternalServerError, responses.APIResponse{
			Error: responses.GetResponse(localizer,
				responses.GenericInternalServerError),
		})
		return
	}
	defer f.Close()

	buf, err := f.WriteToBuffer()
	if err != nil {
		validations.SetAuditEvent(c, failedEvent, nil)
		c.JSON(http.StatusInternalServerError, responses.APIResponse{
			Error: responses.GetResponse(localizer,
				responses.GenericInternalServerError),
		})
		return
	}

	c.Header("Content-Disposition",
		"attachment; filename=cabgen_samples_template.xlsx")
	c.Data(http.StatusOK,
		"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
		buf.Bytes())
}

func (h *SampleHandler) getUserID(userToken *models.UserToken) uuid.UUID {
	if h.Scope == ScopeAll {
		return uuid.Nil
	}
	return userToken.ID
}

func (h *SampleHandler) GetSamples(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	language := translation.GetLanguageFromContext(c)
	input := utils.SanitizeQuery(c.Query("input"))
	event, failedEvent := models.AuditEventSamplesGet,
		models.AuditEventSamplesGetFailed
	if h.Scope == ScopeAll {
		event, failedEvent = models.AuditEventAdminSamplesGet,
			models.AuditEventAdminSamplesGetFailed
	}
	validations.SetAuditEvent(c, event, nil)

	userToken, ok := validations.GetUserTokenFromContext(c)
	if !ok {
		validations.SetAuditEvent(c, failedEvent, nil)
		c.JSON(http.StatusUnauthorized,
			responses.APIResponse{Error: responses.GetResponse(localizer,
				responses.UnauthorizedError)})
		return
	}

	page, ok := validations.GetPage(c)
	if !ok {
		validations.SetAuditEvent(c, failedEvent, nil)
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer,
				responses.InvalidQueryParamError),
		})
		return
	}

	offset := (page - 1) * validations.ListPageLimit

	samples, pages, err := h.Service.FindAll(c.Request.Context(), input,
		h.getUserID(userToken), offset)
	if err != nil {
		validations.SetAuditEvent(c, failedEvent, nil)
		code, errMsg := handlererrors.HandleSampleError(err)
		c.JSON(code, responses.APIResponse{
			Error: responses.GetResponse(localizer, errMsg),
		})
		return
	}

	c.JSON(http.StatusOK, responses.APIResponse{
		Data: presenters.ToSampleResponses(samples, language), TotalPages: &pages})
}

func (h *SampleHandler) GetSampleByID(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	language := translation.GetLanguageFromContext(c)
	rawID := c.Param("sampleId")
	event, failedEvent := models.AuditEventSamplesGetByID,
		models.AuditEventSamplesGetByIDFailed
	if h.Scope == ScopeAll {
		event, failedEvent = models.AuditEventAdminSamplesGetByID,
			models.AuditEventAdminSamplesGetByIDFailed
	}
	validations.SetAuditEvent(c, event, nil)

	id, err := uuid.Parse(rawID)
	if err != nil {
		validations.SetAuditEvent(c, failedEvent, nil)
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer, responses.InvalidURLID),
		})
		return
	}

	userToken, ok := validations.GetUserTokenFromContext(c)
	if !ok {
		validations.SetAuditEvent(c, failedEvent, nil)
		c.JSON(http.StatusUnauthorized,
			responses.APIResponse{Error: responses.GetResponse(localizer,
				responses.UnauthorizedError)})
		return
	}

	sample, err := h.Service.FindByID(c.Request.Context(), id,
		h.getUserID(userToken))
	if err != nil {
		validations.SetAuditEvent(c, failedEvent, nil)
		code, errMsg := handlererrors.HandleSampleError(err)
		c.JSON(
			code,
			responses.APIResponse{
				Error: responses.GetResponse(localizer, errMsg),
			},
		)
		return
	}

	c.JSON(http.StatusOK, responses.APIResponse{
		Data: presenters.ToSampleResponse(sample, language),
	})
}

func (h *SampleHandler) CreateSample(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	language := translation.GetLanguageFromContext(c)
	event, failedEvent := models.AuditEventSamplesCreate,
		models.AuditEventSamplesCreateFailed
	if h.Scope == ScopeAll {
		event, failedEvent = models.AuditEventAdminSamplesCreate,
			models.AuditEventAdminSamplesCreateFailed
	}
	validations.SetAuditEvent(c, event, nil)

	userToken, ok := validations.GetUserTokenFromContext(c)
	if !ok {
		validations.SetAuditEvent(c, failedEvent, nil)
		c.JSON(http.StatusUnauthorized,
			responses.APIResponse{Error: responses.GetResponse(localizer,
				responses.UnauthorizedError)})
		return
	}

	var payload dtos.SampleCreateDTO
	if h.Scope == ScopeAll {
		var newSample dtos.AdminSampleCreateInput
		if errMsg, valid := validations.Validate(c, localizer, &newSample); !valid {
			validations.SetAuditEvent(c, failedEvent, nil)
			c.JSON(http.StatusBadRequest, responses.APIResponse{Error: errMsg})
			return
		}

		if newSample.Gender != nil && !newSample.Gender.IsValid() {
			validations.SetAuditEvent(c, failedEvent, nil)
			c.JSON(http.StatusBadRequest,
				responses.APIResponse{
					Error: responses.GetResponse(localizer,
						responses.SampleInvalidGender),
				})
			return
		}

		payload = dtos.SampleCreateDTO(newSample)
	} else {
		var newSample dtos.SampleCreateInput
		if errMsg, valid := validations.Validate(c, localizer, &newSample); !valid {
			validations.SetAuditEvent(c, failedEvent, nil)
			c.JSON(http.StatusBadRequest, responses.APIResponse{Error: errMsg})
			return
		}

		if newSample.Gender != nil && !newSample.Gender.IsValid() {
			validations.SetAuditEvent(c, failedEvent, nil)
			c.JSON(http.StatusBadRequest,
				responses.APIResponse{
					Error: responses.GetResponse(localizer,
						responses.SampleInvalidGender),
				})
			return
		}

		payload = dtos.SampleCreateInputToDTO(newSample, userToken.ID)
	}

	sample, err := h.Service.Create(c.Request.Context(), payload)

	if err != nil {
		validations.SetAuditEvent(c, failedEvent, nil)
		code, errMsg := handlererrors.HandleSampleError(err)
		c.JSON(code,
			responses.APIResponse{
				Error: responses.GetResponse(localizer, errMsg),
			})
		return
	}

	validations.SetAuditEvent(c, event, map[string]string{"sample_id": sample.ID.String()})
	c.JSON(http.StatusCreated, responses.APIResponse{
		Data: presenters.ToSampleResponse(sample, language),
		Message: responses.GetResponse(localizer,
			responses.SampleCreationSuccess),
	})
}

func (h *SampleHandler) CreateSamplesFromTable(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	language := translation.GetLanguageFromContext(c)
	event, failedEvent := models.AuditEventSamplesCreateFromTable,
		models.AuditEventSamplesCreateFromTableFailed
	if h.Scope == ScopeAll {
		event, failedEvent = models.AuditEventAdminSamplesCreateFromTable,
			models.AuditEventAdminSamplesCreateFromTableFailed
	}
	validations.SetAuditEvent(c, event, nil)

	userToken, ok := validations.GetUserTokenFromContext(c)
	if !ok {
		validations.SetAuditEvent(c, failedEvent, nil)
		c.JSON(http.StatusUnauthorized,
			responses.APIResponse{Error: responses.GetResponse(localizer,
				responses.UnauthorizedError)})
		return
	}

	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body,
		validations.MaxTableSize+(1<<20))
	err := c.Request.ParseMultipartForm(validations.MaxTableSize)
	if err != nil {
		validations.SetAuditEvent(c, failedEvent, nil)
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			c.JSON(http.StatusBadRequest, responses.APIResponse{
				Error: responses.GetResponseWithData(localizer,
					responses.SampleTableTooLargeError,
					map[string]any{
						"Param": validations.MaxTableSize >> 20}),
			})
			return
		}
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer,
				responses.SampleTableReadError),
		})
		return
	}

	ownerID := userToken.ID
	if h.Scope == ScopeAll {
		rawUserID := c.PostForm("user_id")
		parsedUserID, err := uuid.Parse(rawUserID)
		if rawUserID == "" || err != nil {
			validations.SetAuditEvent(c, failedEvent, nil)
			c.JSON(http.StatusBadRequest, responses.APIResponse{
				Error: responses.GetResponse(localizer,
					responses.ValidationGeneric),
			})
			return
		}
		ownerID = parsedUserID
	}

	file, header, err := c.Request.FormFile("table")
	if err != nil {
		validations.SetAuditEvent(c, failedEvent, nil)
		errMsg := responses.SampleTableReadError
		if errors.Is(err, http.ErrMissingFile) {
			errMsg = responses.SampleTableMissingError
		}
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer, errMsg),
		})
		return
	}
	defer file.Close()

	if !validations.IsAllowedTableFile(header.Filename) {
		validations.SetAuditEvent(c, failedEvent, nil)
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer,
				responses.SampleTableUnsupportedError),
		})
		return
	}

	content, err := validations.ReadTablePart(file)
	if err != nil {
		validations.SetAuditEvent(c, failedEvent, nil)
		if errors.Is(err, validations.ErrTableTooLarge) {
			c.JSON(http.StatusBadRequest, responses.APIResponse{
				Error: responses.GetResponseWithData(localizer,
					responses.SampleTableTooLargeError,
					map[string]any{
						"Param": validations.MaxTableSize >> 20}),
			})
			return
		}
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer,
				responses.SampleTableReadError),
		})
		return
	}

	excFile, err := excelize.OpenReader(bytes.NewReader(content))
	if err != nil {
		validations.SetAuditEvent(c, failedEvent, nil)
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer,
				responses.SampleTableReadError),
		})
		return
	}
	defer excFile.Close()

	inputs, err := h.TemplateService.ValidateTemplateTable(
		c.Request.Context(), language, excFile)
	if err != nil {
		validations.SetAuditEvent(c, failedEvent, nil)
		code, errMsg, data := handlererrors.HandleTableError(err)
		c.JSON(code, responses.APIResponse{
			Error: responses.GetResponseWithData(localizer, errMsg, data),
		})
		return
	}

	if len(inputs) == 0 {
		validations.SetAuditEvent(c, failedEvent, nil)
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer,
				responses.SampleTableEmptyError),
		})
		return
	}

	sampleDTOs := make([]dtos.SampleCreateDTO, 0, len(inputs))
	for i := range inputs {
		if errMsg, valid := validations.ValidateStruct(localizer,
			&inputs[i]); !valid {
			validations.SetAuditEvent(c, failedEvent, nil)
			c.JSON(http.StatusBadRequest,
				responses.APIResponse{Error: errMsg})
			return
		}

		sampleDTOs = append(sampleDTOs,
			dtos.SampleCreateInputToDTO(inputs[i], ownerID))
	}

	count, err := h.Service.CreateMany(c.Request.Context(), sampleDTOs)
	if err != nil {
		validations.SetAuditEvent(c, failedEvent, nil)
		code, errMsg := handlererrors.HandleSampleError(err)
		c.JSON(code, responses.APIResponse{
			Error: responses.GetResponse(localizer, errMsg),
		})
		return
	}

	auditMeta := map[string]string{"count": strconv.Itoa(count)}
	if h.Scope == ScopeAll {
		auditMeta["user_id"] = ownerID.String()
	}
	validations.SetAuditEvent(c, event, auditMeta)
	c.JSON(http.StatusCreated, responses.APIResponse{
		Message: responses.GetResponseWithData(localizer,
			responses.SampleTableCreationSuccess,
			map[string]any{"Param": count}),
	})
}

func (h *SampleHandler) UploadFiles(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	rawID := c.Param("sampleId")
	event, failedEvent := models.AuditEventSamplesUpload,
		models.AuditEventSamplesUploadFailed
	if h.Scope == ScopeAll {
		event, failedEvent = models.AuditEventAdminSamplesUpload,
			models.AuditEventAdminSamplesUploadFailed
	}
	validations.SetAuditEvent(c, event, nil)

	id, err := uuid.Parse(rawID)
	if err != nil {
		validations.SetAuditEvent(c, failedEvent, map[string]string{"sample_id": rawID})
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer, responses.InvalidURLID),
		})
		return
	}

	userToken, ok := validations.GetUserTokenFromContext(c)
	if !ok {
		validations.SetAuditEvent(c, failedEvent, map[string]string{"sample_id": rawID})
		c.JSON(http.StatusUnauthorized,
			responses.APIResponse{Error: responses.GetResponse(localizer,
				responses.UnauthorizedError)})
		return
	}

	reader, err := c.Request.MultipartReader()
	if err != nil {
		validations.SetAuditEvent(c, failedEvent, map[string]string{"sample_id": rawID})
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer,
				responses.SampleContentTypeError),
		})
		return
	}

	sample, err := h.Service.GetSampleForUpload(c.Request.Context(), id)
	if err != nil {
		validations.SetAuditEvent(c, failedEvent, map[string]string{"sample_id": rawID})
		code, errMsg := handlererrors.HandleSampleError(err)
		c.JSON(code, responses.APIResponse{
			Error: responses.GetResponse(localizer, errMsg),
		})
		return
	}

	scopeID := h.getUserID(userToken)
	if scopeID != uuid.Nil && scopeID != sample.UserID {
		validations.SetAuditEvent(c, failedEvent, map[string]string{"sample_id": rawID})
		c.JSON(http.StatusUnauthorized,
			responses.APIResponse{Error: responses.GetResponse(localizer,
				responses.UnauthorizedError)})
		return
	}

	uploadDir, err := h.Service.PrepareSampleFolder(c.Request.Context(),
		sample.UserID, id)
	if err != nil {
		validations.SetAuditEvent(c, failedEvent, map[string]string{"sample_id": rawID})
		c.JSON(http.StatusInternalServerError,
			responses.APIResponse{Error: responses.GetResponse(localizer,
				responses.GenericInternalServerError)})
		return
	}

	var attachmentInput dtos.SampleAttachmentInput
	var staged []stagedUpload
	seenFastqFiles := make(map[string]struct{}, 2)
	var fastq1Hash, fastq2Hash [sha256.Size]byte
	var hasFastq1Hash, hasFastq2Hash bool
	budget := h.Config.MaxUploadSize

	// Remove only unpromoted temp files so aborted/concurrent uploads cannot
	// delete committed files.
	cleanup := func() {
		pending := make([]string, 0, len(staged))
		for _, s := range staged {
			if !s.promoted {
				pending = append(pending, s.tmpPath)
			}
		}
		if err := utils.CleanupFiles(pending); err != nil &&
			logging.ConsoleLogger != nil {
			logging.ConsoleLogger.Sugar().
				Warnf("upload cleanup failed: %v", err)
		}
	}

	for {
		part, err := reader.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			cleanup()
			if c.Request.Context().Err() != nil {
				validations.SetAuditEvent(c, failedEvent,
					map[string]string{
						"sample_id":  rawID,
						"error_type": "client_disconnected",
					})
				c.AbortWithStatus(statusClientClosedRequest)
				return
			}
			validations.SetAuditEvent(c, failedEvent, map[string]string{"sample_id": rawID})
			c.JSON(http.StatusInternalServerError, responses.APIResponse{
				Error: responses.GetResponse(localizer,
					responses.GenericInternalServerError),
			})
			return
		}

		formName := part.FormName()
		fileName := utils.SanitizeFilename(filepath.Base(part.FileName()))

		if fileName == "" || fileName == "." {
			continue
		}

		if !validations.IsUploadField(formName) {
			continue
		}

		if !validations.IsAllowedUploadFile(formName, fileName) {
			cleanup()
			validations.SetAuditEvent(c, failedEvent, map[string]string{"sample_id": rawID})
			c.JSON(http.StatusBadRequest, responses.APIResponse{
				Error: responses.GetResponse(localizer,
					responses.SampleUnsupportedFile),
			})
			return
		}

		// Reject duplicate R1/R2 filenames before creating/overwriting on disk.
		if formName == "fastq1" || formName == "fastq2" {
			if _, exists := seenFastqFiles[fileName]; exists {
				cleanup()
				validations.SetAuditEvent(c, failedEvent, map[string]string{"sample_id": rawID})
				c.JSON(http.StatusBadRequest, responses.APIResponse{
					Error: responses.GetResponse(localizer,
						responses.SampleDuplicateFastqFiles),
				})
				return
			}
			seenFastqFiles[fileName] = struct{}{}
		}

		out, err := os.CreateTemp(uploadDir, ".upload-*")
		if err != nil {
			cleanup()
			validations.SetAuditEvent(c, failedEvent, map[string]string{"sample_id": rawID})
			c.JSON(http.StatusInternalServerError, responses.APIResponse{
				Error: responses.GetResponse(
					localizer, responses.GenericInternalServerError,
				),
			})
			return
		}
		dstPath := filepath.Join(uploadDir, fileName)
		staged = append(staged, stagedUpload{tmpPath: out.Name(), dstPath: dstPath})

		content := io.Reader(part)
		if strings.HasSuffix(strings.ToLower(fileName), ".gz") {
			gzipped, ok := utils.IsGzip(part)
			if !ok {
				out.Close()
				cleanup()
				validations.SetAuditEvent(c, failedEvent, map[string]string{"sample_id": rawID})
				c.JSON(http.StatusBadRequest, responses.APIResponse{
					Error: responses.GetResponse(localizer,
						responses.SampleUnsupportedFile),
				})
				return
			}
			content = gzipped
		}

		// Stream-hash FASTQ uploads to detect identical content without re-reading disk.
		dst := io.Writer(out)
		var hasher hash.Hash
		if formName == "fastq1" || formName == "fastq2" {
			hasher = sha256.New()
			dst = io.MultiWriter(out, hasher)
		}

		n, err := io.Copy(dst, io.LimitReader(content, budget+1))
		out.Close()

		if err != nil {
			cleanup()
			if c.Request.Context().Err() != nil {
				validations.SetAuditEvent(c, failedEvent,
					map[string]string{
						"sample_id":  rawID,
						"error_type": "client_disconnected",
					})
				c.AbortWithStatus(statusClientClosedRequest)
				return
			}
			validations.SetAuditEvent(c, failedEvent, map[string]string{"sample_id": rawID})
			c.JSON(http.StatusInternalServerError, responses.APIResponse{
				Error: responses.GetResponse(localizer,
					responses.GenericInternalServerError),
			})
			return
		}
		if n > budget {
			cleanup()
			validations.SetAuditEvent(c, failedEvent, map[string]string{"sample_id": rawID})
			c.JSON(http.StatusBadRequest, responses.APIResponse{
				Error: responses.GetResponseWithData(localizer,
					responses.SampleFileTooLarge,
					map[string]any{"Param": h.Config.MaxUploadSize >> 20}),
			})
			return
		}
		budget -= n

		switch formName {
		case "fastq1":
			attachmentInput.Fastq1 = &fileName
			if hasher != nil {
				copy(fastq1Hash[:], hasher.Sum(nil))
				hasFastq1Hash = true
			}
		case "fastq2":
			attachmentInput.Fastq2 = &fileName
			if hasher != nil {
				copy(fastq2Hash[:], hasher.Sum(nil))
				hasFastq2Hash = true
			}
		case "fasta":
			attachmentInput.Fasta = &fileName
		}
	}

	// Catch identical R1/R2 contents even when uploaded under different filenames.
	if hasFastq1Hash && hasFastq2Hash && fastq1Hash == fastq2Hash {
		cleanup()
		validations.SetAuditEvent(c, failedEvent, map[string]string{"sample_id": rawID})
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer,
				responses.SampleDuplicateFastqFiles),
		})
		return
	}

	if err := h.Service.AttachFiles(c.Request.Context(),
		id, h.getUserID(userToken), attachmentInput); err != nil {
		cleanup()
		validations.SetAuditEvent(c, failedEvent, map[string]string{"sample_id": rawID})
		code, errMsg := handlererrors.HandleSampleError(err)
		c.JSON(code, responses.APIResponse{
			Error: responses.GetResponse(localizer, errMsg),
		})
		return
	}

	// Promote staged temp files to final paths only after AttachFiles
	// validates and persists metadata.
	for i := range staged {
		if err := os.Rename(staged[i].tmpPath, staged[i].dstPath); err != nil {
			cleanup()
			validations.SetAuditEvent(c, failedEvent, map[string]string{"sample_id": rawID})
			c.JSON(http.StatusInternalServerError, responses.APIResponse{
				Error: responses.GetResponse(localizer,
					responses.GenericInternalServerError),
			})
			return
		}
		staged[i].promoted = true
	}

	validations.SetAuditEvent(c, event, map[string]string{"sample_id": rawID})
	c.JSON(http.StatusOK, responses.APIResponse{
		Message: responses.GetResponse(localizer,
			responses.SampleUploadSuccess),
	})
}

func (h *SampleHandler) UpdateSample(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	language := translation.GetLanguageFromContext(c)
	rawID := c.Param("sampleId")
	event, failedEvent := models.AuditEventSamplesUpdate,
		models.AuditEventSamplesUpdateFailed
	if h.Scope == ScopeAll {
		event, failedEvent = models.AuditEventAdminSamplesUpdate,
			models.AuditEventAdminSamplesUpdateFailed
	}
	validations.SetAuditEvent(c, event, nil)

	id, err := uuid.Parse(rawID)
	if err != nil {
		validations.SetAuditEvent(c, failedEvent, map[string]string{"sample_id": rawID})
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer, responses.InvalidURLID),
		})
		return
	}

	userToken, ok := validations.GetUserTokenFromContext(c)
	if !ok {
		validations.SetAuditEvent(c, failedEvent, map[string]string{"sample_id": rawID})
		c.JSON(http.StatusUnauthorized,
			responses.APIResponse{Error: responses.GetResponse(localizer,
				responses.UnauthorizedError)})
		return
	}

	var payload dtos.SampleUpdateDTO
	if h.Scope == ScopeAll {
		var sampleUpdateInput dtos.AdminSampleUpdateInput
		errMsg, ok := validations.Validate(c, localizer, &sampleUpdateInput)
		if !ok {
			validations.SetAuditEvent(c, failedEvent, map[string]string{"sample_id": rawID})
			c.JSON(http.StatusBadRequest,
				responses.APIResponse{
					Error: errMsg,
				})
			return
		}

		if sampleUpdateInput.Gender != nil &&
			!sampleUpdateInput.Gender.IsValid() {
			validations.SetAuditEvent(c, failedEvent, map[string]string{"sample_id": rawID})
			c.JSON(http.StatusBadRequest, responses.APIResponse{
				Error: responses.GetResponse(localizer,
					responses.SampleInvalidGender),
			})
			return
		}

		payload = dtos.SampleUpdateDTO(sampleUpdateInput)
	} else {
		var sampleUpdateInput dtos.SampleUpdateInput
		errMsg, ok := validations.Validate(c, localizer, &sampleUpdateInput)
		if !ok {
			validations.SetAuditEvent(c, failedEvent, map[string]string{"sample_id": rawID})
			c.JSON(http.StatusBadRequest,
				responses.APIResponse{
					Error: errMsg,
				})
			return
		}

		if sampleUpdateInput.Gender != nil &&
			!sampleUpdateInput.Gender.IsValid() {
			validations.SetAuditEvent(c, failedEvent, map[string]string{"sample_id": rawID})
			c.JSON(http.StatusBadRequest, responses.APIResponse{
				Error: responses.GetResponse(localizer,
					responses.SampleInvalidGender),
			})
			return
		}

		payload = dtos.SampleUpdateInputToDTO(sampleUpdateInput,
			userToken.ID)
	}

	sampleUpdated, err := h.Service.Update(c.Request.Context(), id,
		h.getUserID(userToken), payload)
	if err != nil {
		validations.SetAuditEvent(c, failedEvent, map[string]string{"sample_id": rawID})
		code, errMsg := handlererrors.HandleSampleError(err)
		c.JSON(code, responses.APIResponse{
			Error: responses.GetResponse(localizer, errMsg),
		})
		return
	}

	validations.SetAuditEvent(c, event, map[string]string{"sample_id": rawID})
	c.JSON(http.StatusOK, responses.APIResponse{
		Data: presenters.ToSampleResponse(sampleUpdated, language),
	})
}

func (h *SampleHandler) DeleteSample(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	rawID := c.Param("sampleId")
	event, failedEvent := models.AuditEventSamplesDelete,
		models.AuditEventSamplesDeleteFailed
	if h.Scope == ScopeAll {
		event, failedEvent = models.AuditEventAdminSamplesDelete,
			models.AuditEventAdminSamplesDeleteFailed
	}
	validations.SetAuditEvent(c, event, nil)

	id, err := uuid.Parse(rawID)
	if err != nil {
		validations.SetAuditEvent(c, failedEvent,
			map[string]string{"sample_id": rawID})
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer, responses.InvalidURLID),
		})
		return
	}

	userToken, ok := validations.GetUserTokenFromContext(c)
	if !ok {
		validations.SetAuditEvent(c, failedEvent,
			map[string]string{"sample_id": rawID})
		c.JSON(http.StatusUnauthorized,
			responses.APIResponse{Error: responses.GetResponse(localizer,
				responses.UnauthorizedError)})
		return
	}

	if err = h.Service.Delete(c.Request.Context(), id,
		h.getUserID(userToken)); err != nil {
		validations.SetAuditEvent(c, failedEvent,
			map[string]string{"sample_id": rawID})
		code, errMsg := handlererrors.HandleSampleError(err)
		c.JSON(
			code,
			responses.APIResponse{
				Error: responses.GetResponse(localizer, errMsg),
			})
		return
	}

	validations.SetAuditEvent(c, event, map[string]string{"sample_id": rawID})

	c.JSON(
		http.StatusOK,
		responses.APIResponse{Message: responses.GetResponse(
			localizer, responses.SampleDeleted,
		)},
	)
}
