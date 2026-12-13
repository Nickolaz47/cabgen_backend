package sample_test

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/CABGenOrg/cabgen_backend/internal/dtos"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/common/sample"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils/mocks"
	testmodels "github.com/CABGenOrg/cabgen_backend/internal/testutils/models"
	"github.com/CABGenOrg/cabgen_backend/internal/validations"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestAdminUploadFiles(t *testing.T) {
	testutils.SetupTestContext()

	mockAdminUser := testmodels.NewAdminLoginUser()
	mockAdminUserToken := testmodels.NewUserToken(
		mockAdminUser.ID,
		mockAdminUser.Username,
		mockAdminUser.UserRole,
	)
	mockOwnerID := uuid.New()

	t.Run("Success", func(t *testing.T) {
		buf, mw := createFormFile("fastq1", "reads_R1.fastq")
		dir := t.TempDir()

		svc := &mocks.MockSampleService{
			GetSampleForUploadFunc: func(_ context.Context,
				_ uuid.UUID) (*models.Sample, error) {
				sample := testmodels.CreateMockSample()
				sample.UserID = mockOwnerID
				return &sample, nil
			},
			PrepareSampleFolderFunc: func(_ context.Context, userID,
				sampleID uuid.UUID) (
				string, error) {
				assert.Equal(t, mockOwnerID, userID)
				return dir, nil
			},
			AttachFilesFunc: func(ctx context.Context, sampleID,
				userID uuid.UUID, input dtos.SampleAttachmentInput) error {
				return nil
			},
		}
		handler := sample.NewAdminSampleHandler(svc, nil, sample.Config{})

		c, w := testutils.SetupGinMultipartContext(
			http.MethodPut,
			"/api/admin/sample",
			buf,
			mw.FormDataContentType(),
			nil,
			gin.Params{{Key: "sampleId", Value: uuid.NewString()}},
		)
		c.Set(validations.UserTokenKey, &mockAdminUserToken)
		handler.UploadFiles(c)

		expectedFilePath := filepath.Join(dir, "reads_R1.fastq")
		fileContent, err := os.ReadFile(expectedFilePath)

		assert.NoError(t, err)
		assert.Equal(t, "dummy", string(fileContent))

		expected := testutils.ToJSON(map[string]string{
			"message": "Sample files submitted successfully.",
		})

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, expected, w.Body.String())
	})

	t.Run("Success - Admin uploads to owner's sample", func(t *testing.T) {
		buf, mw := createFormFile("fasta", "contigs.fasta")
		dir := t.TempDir()

		svc := &mocks.MockSampleService{
			GetSampleForUploadFunc: func(_ context.Context,
				_ uuid.UUID) (*models.Sample, error) {
				sample := testmodels.CreateMockSample()
				sample.UserID = mockOwnerID
				return &sample, nil
			},
			PrepareSampleFolderFunc: func(_ context.Context, userID,
				sampleID uuid.UUID) (string, error) {
				assert.Equal(t, mockOwnerID, userID,
					"should use owner's ID, not admin's")
				return dir, nil
			},
			AttachFilesFunc: func(ctx context.Context, sampleID,
				userID uuid.UUID,
				input dtos.SampleAttachmentInput) error {
				assert.Equal(t, uuid.Nil, userID,
					"admin scope passes uuid.Nil")
				assert.NotNil(t, input.Fasta)
				return nil
			},
		}
		handler := sample.NewAdminSampleHandler(svc, nil, sample.Config{})

		c, w := testutils.SetupGinMultipartContext(
			http.MethodPut,
			"/api/admin/sample",
			buf,
			mw.FormDataContentType(),
			nil,
			gin.Params{{Key: "sampleId", Value: uuid.NewString()}},
		)
		c.Set(validations.UserTokenKey, &mockAdminUserToken)
		handler.UploadFiles(c)

		expectedFilePath := filepath.Join(dir, "contigs.fasta")
		fileContent, err := os.ReadFile(expectedFilePath)

		assert.NoError(t, err)
		assert.Equal(t, "dummy", string(fileContent))

		expected := testutils.ToJSON(map[string]string{
			"message": "Sample files submitted successfully.",
		})

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, expected, w.Body.String())
	})

	t.Run("Error - GetSampleForUpload Not Found", func(t *testing.T) {
		buf, mw := createFormFile("fastq1", "reads_R1.fastq")

		svc := &mocks.MockSampleService{
			GetSampleForUploadFunc: func(_ context.Context,
				_ uuid.UUID) (*models.Sample, error) {
				return nil, apperrors.ErrNotFound
			},
		}
		handler := sample.NewAdminSampleHandler(svc, nil, sample.Config{})

		c, w := testutils.SetupGinMultipartContext(
			http.MethodPut,
			"/api/admin/sample",
			buf,
			mw.FormDataContentType(),
			nil,
			gin.Params{{Key: "sampleId", Value: uuid.NewString()}},
		)
		c.Set(validations.UserTokenKey, &mockAdminUserToken)
		handler.UploadFiles(c)

		expected := testutils.ToJSON(map[string]string{
			"error": "Sample not found.",
		})

		assert.Equal(t, http.StatusNotFound, w.Code)
		assert.Equal(t, expected, w.Body.String())
	})

	t.Run("Error - GetSampleForUpload Internal Error", func(t *testing.T) {
		buf, mw := createFormFile("fastq1", "reads_R1.fastq")

		svc := &mocks.MockSampleService{
			GetSampleForUploadFunc: func(_ context.Context,
				_ uuid.UUID) (*models.Sample, error) {
				return nil, apperrors.ErrInternal
			},
		}
		handler := sample.NewAdminSampleHandler(svc, nil, sample.Config{})

		c, w := testutils.SetupGinMultipartContext(
			http.MethodPut,
			"/api/admin/sample",
			buf,
			mw.FormDataContentType(),
			nil,
			gin.Params{{Key: "sampleId", Value: uuid.NewString()}},
		)
		c.Set(validations.UserTokenKey, &mockAdminUserToken)
		handler.UploadFiles(c)

		expected := testutils.ToJSON(map[string]string{
			"error": "There was a server error. Please try again.",
		})

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.Equal(t, expected, w.Body.String())
	})

	t.Run("Error - Invalid ID", func(t *testing.T) {
		buf, mw := createFormFile("fastq1", "reads_R1.fastq")
		svc := &mocks.MockSampleService{}
		handler := sample.NewAdminSampleHandler(svc, nil, sample.Config{})

		c, w := testutils.SetupGinMultipartContext(
			http.MethodPut,
			"/api/admin/sample",
			buf,
			mw.FormDataContentType(),
			nil,
			nil,
		)
		c.Set(validations.UserTokenKey, &mockAdminUserToken)
		handler.UploadFiles(c)

		expected := testutils.ToJSON(
			map[string]string{"error": "The URL ID is invalid."})

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Equal(t, expected, w.Body.String())
	})

	t.Run("Error - Not Found", func(t *testing.T) {
		dir := t.TempDir()
		buf, mw := createFormFile("fastq1", "reads_R1.fastq")

		svc := &mocks.MockSampleService{
			GetSampleForUploadFunc: func(_ context.Context,
				_ uuid.UUID) (*models.Sample, error) {
				sample := testmodels.CreateMockSample()
				sample.UserID = mockOwnerID
				return &sample, nil
			},
			PrepareSampleFolderFunc: func(_ context.Context, userID,
				sampleID uuid.UUID) (
				string, error) {
				return dir, nil
			},
			AttachFilesFunc: func(ctx context.Context, sampleID,
				userID uuid.UUID, input dtos.SampleAttachmentInput) error {
				return apperrors.ErrNotFound
			},
		}
		handler := sample.NewAdminSampleHandler(svc, nil, sample.Config{})

		c, w := testutils.SetupGinMultipartContext(
			http.MethodPut,
			"/api/admin/sample",
			buf,
			mw.FormDataContentType(),
			nil,
			gin.Params{{Key: "sampleId", Value: uuid.NewString()}},
		)
		c.Set(validations.UserTokenKey, &mockAdminUserToken)
		handler.UploadFiles(c)

		expected := testutils.ToJSON(map[string]string{
			"error": "Sample not found.",
		})

		assert.Equal(t, http.StatusNotFound, w.Code)
		assert.Equal(t, expected, w.Body.String())
	})

	t.Run("Error - Unauthorized", func(t *testing.T) {
		dir := t.TempDir()
		buf, mw := createFormFile("fastq1", "reads_R1.fastq")

		svc := &mocks.MockSampleService{
			PrepareSampleFolderFunc: func(_ context.Context, userID,
				sampleID uuid.UUID) (
				string, error) {
				return dir, nil
			},
			AttachFilesFunc: func(ctx context.Context, sampleID,
				userID uuid.UUID, input dtos.SampleAttachmentInput) error {
				return apperrors.ErrNotFound
			},
		}
		handler := sample.NewAdminSampleHandler(svc, nil, sample.Config{})

		c, w := testutils.SetupGinMultipartContext(
			http.MethodPut,
			"/api/admin/sample",
			buf,
			mw.FormDataContentType(),
			nil,
			gin.Params{{Key: "sampleId", Value: uuid.NewString()}},
		)
		handler.UploadFiles(c)

		expected := testutils.ToJSON(map[string]string{
			"error": "Unauthorized. Please log in to continue.",
		})

		assert.Equal(t, http.StatusUnauthorized, w.Code)
		assert.Equal(t, expected, w.Body.String())
	})

	t.Run("Error - Invalid Content-Type", func(t *testing.T) {
		svc := &mocks.MockSampleService{
			AttachFilesFunc: func(ctx context.Context, sampleID,
				userID uuid.UUID, input dtos.SampleAttachmentInput) error {
				return apperrors.ErrNotFound
			},
		}
		handler := sample.NewAdminSampleHandler(svc, nil, sample.Config{})

		c, w := testutils.SetupGinContext(
			http.MethodPut,
			"/api/admin/sample",
			"",
			nil,
			gin.Params{{Key: "sampleId", Value: uuid.NewString()}},
		)
		c.Set(validations.UserTokenKey, &mockAdminUserToken)
		handler.UploadFiles(c)

		expected := testutils.ToJSON(map[string]string{
			"error": "The request must be multipart/form-data.",
		})

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Equal(t, expected, w.Body.String())
	})

	t.Run("Error - AttachFiles Missing Fastq1", func(t *testing.T) {
		dir := t.TempDir()
		buf, mw := createFormFile("fastq2", "reads_R2.fastq")

		svc := &mocks.MockSampleService{
			GetSampleForUploadFunc: func(_ context.Context,
				_ uuid.UUID) (*models.Sample, error) {
				sample := testmodels.CreateMockSample()
				sample.UserID = mockOwnerID
				return &sample, nil
			},
			PrepareSampleFolderFunc: func(_ context.Context, userID,
				sampleID uuid.UUID) (string, error) {
				return dir, nil
			},
			AttachFilesFunc: func(ctx context.Context, sampleID,
				userID uuid.UUID, input dtos.SampleAttachmentInput) error {
				return apperrors.ErrMissingFastq1
			},
		}
		handler := sample.NewAdminSampleHandler(svc, nil, sample.Config{})

		c, w := testutils.SetupGinMultipartContext(
			http.MethodPut,
			"/api/admin/sample",
			buf,
			mw.FormDataContentType(),
			nil,
			gin.Params{{Key: "sampleId", Value: uuid.NewString()}},
		)
		c.Set(validations.UserTokenKey, &mockAdminUserToken)
		handler.UploadFiles(c)

		expected := testutils.ToJSON(
			map[string]string{
				"error": "The Fastq1 file was not sent.",
			},
		)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Equal(t, expected, w.Body.String())
	})

	t.Run("Error - AttachFiles Missing Fastq2", func(t *testing.T) {
		dir := t.TempDir()
		buf, mw := createFormFile("fastq1", "reads_R1.fastq")

		svc := &mocks.MockSampleService{
			GetSampleForUploadFunc: func(_ context.Context,
				_ uuid.UUID) (*models.Sample, error) {
				sample := testmodels.CreateMockSample()
				sample.UserID = mockOwnerID
				return &sample, nil
			},
			PrepareSampleFolderFunc: func(_ context.Context, userID,
				sampleID uuid.UUID) (string, error) {
				return dir, nil
			},
			AttachFilesFunc: func(ctx context.Context, sampleID,
				userID uuid.UUID, input dtos.SampleAttachmentInput) error {
				return apperrors.ErrMissingFastq2
			},
		}
		handler := sample.NewAdminSampleHandler(svc, nil, sample.Config{})

		c, w := testutils.SetupGinMultipartContext(
			http.MethodPut,
			"/api/admin/sample",
			buf,
			mw.FormDataContentType(),
			nil,
			gin.Params{{Key: "sampleId", Value: uuid.NewString()}},
		)
		c.Set(validations.UserTokenKey, &mockAdminUserToken)
		handler.UploadFiles(c)

		expected := testutils.ToJSON(
			map[string]string{
				"error": "The Fastq2 file was not sent.",
			},
		)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Equal(t, expected, w.Body.String())
	})

	t.Run("Error - AttachFiles Missing Files", func(t *testing.T) {
		dir := t.TempDir()
		buf, mw := createFormFile("", "")

		svc := &mocks.MockSampleService{
			GetSampleForUploadFunc: func(_ context.Context,
				_ uuid.UUID) (*models.Sample, error) {
				sample := testmodels.CreateMockSample()
				sample.UserID = mockOwnerID
				return &sample, nil
			},
			PrepareSampleFolderFunc: func(_ context.Context, userID,
				sampleID uuid.UUID) (string, error) {
				return dir, nil
			},
			AttachFilesFunc: func(ctx context.Context, sampleID,
				userID uuid.UUID, input dtos.SampleAttachmentInput) error {
				return apperrors.ErrMissingFiles
			},
		}
		handler := sample.NewAdminSampleHandler(svc, nil, sample.Config{})

		c, w := testutils.SetupGinMultipartContext(
			http.MethodPut,
			"/api/admin/sample",
			buf,
			mw.FormDataContentType(),
			nil,
			gin.Params{{Key: "sampleId", Value: uuid.NewString()}},
		)
		c.Set(validations.UserTokenKey, &mockAdminUserToken)
		handler.UploadFiles(c)

		expected := testutils.ToJSON(
			map[string]string{
				"error": "No files were sent for upload.",
			},
		)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Equal(t, expected, w.Body.String())
	})

	t.Run("Error - PrepareSampleFolder Internal Error", func(t *testing.T) {
		dir := t.TempDir()
		buf, mw := createFormFile("fastq1", "reads_R1.fastq")

		svc := &mocks.MockSampleService{
			GetSampleForUploadFunc: func(_ context.Context,
				_ uuid.UUID) (*models.Sample, error) {
				sample := testmodels.CreateMockSample()
				sample.UserID = mockOwnerID
				return &sample, nil
			},
			PrepareSampleFolderFunc: func(_ context.Context, userID,
				sampleID uuid.UUID) (
				string, error) {
				return dir, apperrors.ErrInternal
			},
		}
		handler := sample.NewAdminSampleHandler(svc, nil, sample.Config{})

		c, w := testutils.SetupGinMultipartContext(
			http.MethodPut,
			"/api/admin/sample",
			buf,
			mw.FormDataContentType(),
			nil,
			gin.Params{{Key: "sampleId", Value: uuid.NewString()}},
		)
		c.Set(validations.UserTokenKey, &mockAdminUserToken)
		handler.UploadFiles(c)

		expected := testutils.ToJSON(
			map[string]string{
				"error": "There was a server error. Please try again.",
			},
		)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.Equal(t, expected, w.Body.String())
	})

	t.Run("Error - AttachFiles Internal Error", func(t *testing.T) {
		dir := t.TempDir()
		buf, mw := createFormFile("fastq1", "reads_R1.fastq")

		svc := &mocks.MockSampleService{
			GetSampleForUploadFunc: func(_ context.Context,
				_ uuid.UUID) (*models.Sample, error) {
				sample := testmodels.CreateMockSample()
				sample.UserID = mockOwnerID
				return &sample, nil
			},
			PrepareSampleFolderFunc: func(_ context.Context, userID,
				sampleID uuid.UUID) (
				string, error) {
				return dir, nil
			},
			AttachFilesFunc: func(ctx context.Context, sampleID,
				userID uuid.UUID, input dtos.SampleAttachmentInput) error {
				return apperrors.ErrInternal
			},
		}
		handler := sample.NewAdminSampleHandler(svc, nil, sample.Config{})

		c, w := testutils.SetupGinMultipartContext(
			http.MethodPut,
			"/api/admin/sample",
			buf,
			mw.FormDataContentType(),
			nil,
			gin.Params{{Key: "sampleId", Value: uuid.NewString()}},
		)
		c.Set(validations.UserTokenKey, &mockAdminUserToken)
		handler.UploadFiles(c)

		expected := testutils.ToJSON(
			map[string]string{
				"error": "There was a server error. Please try again.",
			},
		)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.Equal(t, expected, w.Body.String())
	})
}
