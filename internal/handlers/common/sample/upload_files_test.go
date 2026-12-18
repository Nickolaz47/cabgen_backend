package sample_test

import (
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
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

func createFormFile(field, file string) (*bytes.Buffer, *multipart.Writer) {
	return createFormFileContent(field, file, "dummy")
}

func TestUploadFiles(t *testing.T) {
	testutils.SetupTestContext()
	mockUserID := uuid.New()

	t.Run("Success", func(t *testing.T) {
		buf, mw := createFormFile("fastq1", "reads_R1.fastq")
		dir := t.TempDir()

		svc := &mocks.MockSampleService{
			GetSampleForUploadFunc: func(_ context.Context,
				_ uuid.UUID) (*models.Sample, error) {
				sample := testmodels.CreateMockSample()
				sample.UserID = mockUserID
				return &sample, nil
			},
			PrepareSampleFolderFunc: func(_ context.Context, userID,
				sampleID uuid.UUID) (
				string, error) {
				assert.Equal(t, mockUserID, userID)
				return dir, nil
			},
			AttachFilesFunc: func(ctx context.Context, sampleID,
				userID uuid.UUID, input dtos.SampleAttachmentInput) error {
				assert.Equal(t, mockUserID, userID)
				return nil
			},
		}
		handler := sample.NewSampleHandler(svc, nil, sample.Config{})

		c, w := testutils.SetupGinMultipartContext(
			http.MethodPut,
			"/api/sample",
			buf,
			mw.FormDataContentType(),
			nil,
			gin.Params{{Key: "sampleId", Value: uuid.NewString()}},
		)
		c.Set(validations.UserTokenKey, &models.UserToken{ID: mockUserID})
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

	t.Run("Error - Collaborator cannot upload to another user's sample",
		func(t *testing.T) {
			buf, mw := createFormFile("fasta", "contigs.fasta")
			dir := t.TempDir()

			svc := &mocks.MockSampleService{
				GetSampleForUploadFunc: func(_ context.Context,
					_ uuid.UUID) (*models.Sample, error) {
					sample := testmodels.CreateMockSample()
					sample.UserID = uuid.New()
					return &sample, nil
				},
			}
			handler := sample.NewSampleHandler(svc, nil, sample.Config{})

			c, w := testutils.SetupGinMultipartContext(
				http.MethodPut,
				"/api/sample",
				buf,
				mw.FormDataContentType(),
				nil,
				gin.Params{{Key: "sampleId", Value: uuid.NewString()}},
			)
			c.Set(validations.UserTokenKey, &models.UserToken{ID: mockUserID})
			handler.UploadFiles(c)

			expected := testutils.ToJSON(map[string]string{
				"error": "Unauthorized. Please log in to continue.",
			})

			assert.Equal(t, http.StatusUnauthorized, w.Code)
			assert.Equal(t, expected, w.Body.String())

			entries, err := os.ReadDir(dir)

			assert.NoError(t, err)
			assert.Empty(t, entries, "no file should be written")
		})

	t.Run("Error - GetSampleForUpload Not Found", func(t *testing.T) {
		buf, mw := createFormFile("fastq1", "reads_R1.fastq")

		svc := &mocks.MockSampleService{
			GetSampleForUploadFunc: func(_ context.Context,
				_ uuid.UUID) (*models.Sample, error) {
				return nil, apperrors.ErrNotFound
			},
		}
		handler := sample.NewSampleHandler(svc, nil, sample.Config{})

		c, w := testutils.SetupGinMultipartContext(
			http.MethodPut,
			"/api/sample",
			buf,
			mw.FormDataContentType(),
			nil,
			gin.Params{{Key: "sampleId", Value: uuid.NewString()}},
		)
		c.Set(validations.UserTokenKey, &models.UserToken{ID: mockUserID})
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
		handler := sample.NewSampleHandler(svc, nil, sample.Config{})

		c, w := testutils.SetupGinMultipartContext(
			http.MethodPut,
			"/api/sample",
			buf,
			mw.FormDataContentType(),
			nil,
			gin.Params{{Key: "sampleId", Value: uuid.NewString()}},
		)
		c.Set(validations.UserTokenKey, &models.UserToken{ID: mockUserID})
		handler.UploadFiles(c)

		expected := testutils.ToJSON(map[string]string{
			"error": "There was a server error. Please try again.",
		})

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.Equal(t, expected, w.Body.String())
	})

	t.Run("Skip - Client disconnected during upload", func(t *testing.T) {
		buf := bytes.NewBuffer(nil)
		mw := multipart.NewWriter(buf)
		part, _ := mw.CreateFormFile("fastq1", "reads_R1.fastq")
		part.Write([]byte("dummy")) // no mw.Close(): body never completes
		contentType := mw.FormDataContentType()

		dir := t.TempDir()
		svc := &mocks.MockSampleService{
			GetSampleForUploadFunc: func(_ context.Context,
				_ uuid.UUID) (*models.Sample, error) {
				sample := testmodels.CreateMockSample()
				sample.UserID = mockUserID
				return &sample, nil
			},
			PrepareSampleFolderFunc: func(_ context.Context, userID,
				sampleID uuid.UUID) (string, error) {
				return dir, nil
			},
		}
		handler := sample.NewSampleHandler(svc, nil, sample.Config{})

		c, w := testutils.SetupGinMultipartContext(
			http.MethodPut,
			"/api/sample",
			buf,
			contentType,
			nil,
			gin.Params{{Key: "sampleId", Value: uuid.NewString()}},
		)
		c.Set(validations.UserTokenKey, &models.UserToken{ID: mockUserID})
		ctx, cancel := context.WithCancel(c.Request.Context())
		cancel()
		c.Request = c.Request.WithContext(ctx)

		handler.UploadFiles(c)

		assert.Empty(t, w.Body.String())

		entries, err := os.ReadDir(dir)
		assert.NoError(t, err)
		assert.Empty(t, entries, "partial file must be cleaned up")
	})

	t.Run("Error - Invalid ID", func(t *testing.T) {
		buf, mw := createFormFile("fastq1", "reads_R1.fastq")
		svc := &mocks.MockSampleService{}
		handler := sample.NewSampleHandler(svc, nil, sample.Config{})

		c, w := testutils.SetupGinMultipartContext(
			http.MethodPut,
			"/api/sample",
			buf,
			mw.FormDataContentType(),
			nil,
			nil,
		)
		c.Set(validations.UserTokenKey, &models.UserToken{ID: mockUserID})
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
				sample.UserID = mockUserID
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
		handler := sample.NewSampleHandler(svc, nil, sample.Config{})

		c, w := testutils.SetupGinMultipartContext(
			http.MethodPut,
			"/api/sample",
			buf,
			mw.FormDataContentType(),
			nil,
			gin.Params{{Key: "sampleId", Value: uuid.NewString()}},
		)
		c.Set(validations.UserTokenKey, &models.UserToken{ID: mockUserID})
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
		handler := sample.NewSampleHandler(svc, nil, sample.Config{})

		c, w := testutils.SetupGinMultipartContext(
			http.MethodPut,
			"/api/sample",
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
		handler := sample.NewSampleHandler(svc, nil, sample.Config{})

		c, w := testutils.SetupGinContext(
			http.MethodPut,
			"/api/sample",
			"",
			nil,
			gin.Params{{Key: "sampleId", Value: uuid.NewString()}},
		)
		c.Set(validations.UserTokenKey, &models.UserToken{ID: mockUserID})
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
				sample.UserID = mockUserID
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
		handler := sample.NewSampleHandler(svc, nil, sample.Config{})

		c, w := testutils.SetupGinMultipartContext(
			http.MethodPut,
			"/api/sample",
			buf,
			mw.FormDataContentType(),
			nil,
			gin.Params{{Key: "sampleId", Value: uuid.NewString()}},
		)
		c.Set(validations.UserTokenKey, &models.UserToken{ID: mockUserID})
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
				sample.UserID = mockUserID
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
		handler := sample.NewSampleHandler(svc, nil, sample.Config{})

		c, w := testutils.SetupGinMultipartContext(
			http.MethodPut,
			"/api/sample",
			buf,
			mw.FormDataContentType(),
			nil,
			gin.Params{{Key: "sampleId", Value: uuid.NewString()}},
		)
		c.Set(validations.UserTokenKey, &models.UserToken{ID: mockUserID})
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
				sample.UserID = mockUserID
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
		handler := sample.NewSampleHandler(svc, nil, sample.Config{})

		c, w := testutils.SetupGinMultipartContext(
			http.MethodPut,
			"/api/sample",
			buf,
			mw.FormDataContentType(),
			nil,
			gin.Params{{Key: "sampleId", Value: uuid.NewString()}},
		)
		c.Set(validations.UserTokenKey, &models.UserToken{ID: mockUserID})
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
				sample.UserID = mockUserID
				return &sample, nil
			},
			PrepareSampleFolderFunc: func(_ context.Context, userID,
				sampleID uuid.UUID) (
				string, error) {
				return dir, apperrors.ErrInternal
			},
		}
		handler := sample.NewSampleHandler(svc, nil, sample.Config{})

		c, w := testutils.SetupGinMultipartContext(
			http.MethodPut,
			"/api/sample",
			buf,
			mw.FormDataContentType(),
			nil,
			gin.Params{{Key: "sampleId", Value: uuid.NewString()}},
		)
		c.Set(validations.UserTokenKey, &models.UserToken{ID: mockUserID})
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
				sample.UserID = mockUserID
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
		handler := sample.NewSampleHandler(svc, nil, sample.Config{})

		c, w := testutils.SetupGinMultipartContext(
			http.MethodPut,
			"/api/sample",
			buf,
			mw.FormDataContentType(),
			nil,
			gin.Params{{Key: "sampleId", Value: uuid.NewString()}},
		)
		c.Set(validations.UserTokenKey, &models.UserToken{ID: mockUserID})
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

func createFormFileContent(field, file, content string) (*bytes.Buffer,
	*multipart.Writer) {
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)

	fw, _ := mw.CreateFormFile(field, file)
	io.WriteString(fw, content)

	mw.Close()
	return &buf, mw
}

func TestUploadFilesValidations(t *testing.T) {
	testutils.SetupTestContext()
	mockUserID := uuid.New()

	t.Run("Success - Unknown Form Field Ignored", func(t *testing.T) {
		var buf bytes.Buffer
		mw := multipart.NewWriter(&buf)

		fw, _ := mw.CreateFormFile("evil", "virus.exe")
		io.WriteString(fw, "dummy")
		fw, _ = mw.CreateFormFile("fasta", "contigs.fasta")
		io.WriteString(fw, "dummy")
		mw.Close()

		dir := t.TempDir()
		svc := &mocks.MockSampleService{
			GetSampleForUploadFunc: func(_ context.Context,
				_ uuid.UUID) (*models.Sample, error) {
				sample := testmodels.CreateMockSample()
				sample.UserID = mockUserID
				return &sample, nil
			},
			PrepareSampleFolderFunc: func(_ context.Context, userID,
				sampleID uuid.UUID) (string, error) {
				return dir, nil
			},
			AttachFilesFunc: func(ctx context.Context, sampleID,
				userID uuid.UUID, input dtos.SampleAttachmentInput) error {
				assert.NotNil(t, input.Fasta)
				assert.Nil(t, input.Fastq1)
				return nil
			},
		}
		handler := sample.NewSampleHandler(svc, nil, sample.Config{})

		c, w := testutils.SetupGinMultipartContext(
			http.MethodPut, "/api/sample", &buf, mw.FormDataContentType(),
			nil, gin.Params{{Key: "sampleId", Value: uuid.NewString()}},
		)
		c.Set(validations.UserTokenKey, &models.UserToken{ID: mockUserID})
		handler.UploadFiles(c)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.FileExists(t, filepath.Join(dir, "contigs.fasta"))
		assert.NoFileExists(t, filepath.Join(dir, "virus.exe"))
	})

	t.Run("Error - Unsupported Extension", func(t *testing.T) {
		buf, mw := createFormFile("fastq1", "virus.exe")
		dir := t.TempDir()

		svc := uploadMock(mockUserID, dir, nil)
		handler := sample.NewSampleHandler(svc, nil, sample.Config{})

		c, w := testutils.SetupGinMultipartContext(
			http.MethodPut, "/api/sample", buf, mw.FormDataContentType(),
			nil, gin.Params{{Key: "sampleId", Value: uuid.NewString()}},
		)
		c.Set(validations.UserTokenKey, &models.UserToken{ID: mockUserID})
		handler.UploadFiles(c)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, w.Body.String(), "File type not supported.")
		assert.NoFileExists(t, filepath.Join(dir, "virus.exe"))
	})

	t.Run("Error - Gzipped FASTA Rejected", func(t *testing.T) {
		buf, mw := createFormFile("fasta", "contigs.fasta.gz")
		dir := t.TempDir()

		svc := uploadMock(mockUserID, dir, nil)
		handler := sample.NewSampleHandler(svc, nil, sample.Config{})

		c, w := testutils.SetupGinMultipartContext(
			http.MethodPut, "/api/sample", buf, mw.FormDataContentType(),
			nil, gin.Params{{Key: "sampleId", Value: uuid.NewString()}},
		)
		c.Set(validations.UserTokenKey, &models.UserToken{ID: mockUserID})
		handler.UploadFiles(c)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, w.Body.String(), "File type not supported.")
		assert.NoFileExists(t, filepath.Join(dir, "contigs.fasta.gz"))
	})

	t.Run("Error - File Name Too Long", func(t *testing.T) {
		fileName := strings.Repeat("a", 260) + ".fastq"
		buf, mw := createFormFile("fastq1", fileName)
		dir := t.TempDir()

		svc := uploadMock(mockUserID, dir, nil)
		handler := sample.NewSampleHandler(svc, nil, sample.Config{})

		c, w := testutils.SetupGinMultipartContext(
			http.MethodPut, "/api/sample", buf, mw.FormDataContentType(),
			nil, gin.Params{{Key: "sampleId", Value: uuid.NewString()}},
		)
		c.Set(validations.UserTokenKey, &models.UserToken{ID: mockUserID})
		handler.UploadFiles(c)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, w.Body.String(), "File type not supported.")
	})

	t.Run("Error - Invalid Gzip Magic", func(t *testing.T) {
		buf, mw := createFormFile("fastq1", "reads_R1.fastq.gz")
		dir := t.TempDir()

		svc := uploadMock(mockUserID, dir, nil)
		handler := sample.NewSampleHandler(svc, nil, sample.Config{})

		c, w := testutils.SetupGinMultipartContext(
			http.MethodPut, "/api/sample", buf, mw.FormDataContentType(),
			nil, gin.Params{{Key: "sampleId", Value: uuid.NewString()}},
		)
		c.Set(validations.UserTokenKey, &models.UserToken{ID: mockUserID})
		handler.UploadFiles(c)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, w.Body.String(), "File type not supported.")
		assert.NoFileExists(t, filepath.Join(dir, "reads_R1.fastq.gz"))
	})

	t.Run("Success - Valid Gzip Magic", func(t *testing.T) {
		content := "\x1f\x8b" + "junk"
		buf, mw := createFormFileContent("fastq1", "reads_R1.fastq.gz",
			content)
		dir := t.TempDir()

		svc := uploadMock(mockUserID, dir, nil)
		handler := sample.NewSampleHandler(svc, nil, sample.Config{})

		c, w := testutils.SetupGinMultipartContext(
			http.MethodPut, "/api/sample", buf, mw.FormDataContentType(),
			nil, gin.Params{{Key: "sampleId", Value: uuid.NewString()}},
		)
		c.Set(validations.UserTokenKey, &models.UserToken{ID: mockUserID})
		handler.UploadFiles(c)

		assert.Equal(t, http.StatusOK, w.Code)
		fileContent, err := os.ReadFile(filepath.Join(dir, "reads_R1.fastq.gz"))

		assert.NoError(t, err)
		assert.Equal(t, content, string(fileContent))
	})

	t.Run("Error - Upload Exceeds Budget", func(t *testing.T) {
		buf, mw := createFormFile("fastq1", "reads_R1.fastq")
		dir := t.TempDir()

		svc := uploadMock(mockUserID, dir, nil)
		handler := sample.NewSampleHandler(svc, nil,
			sample.Config{MaxUploadSize: 1})

		c, w := testutils.SetupGinMultipartContext(
			http.MethodPut, "/api/sample", buf, mw.FormDataContentType(),
			nil, gin.Params{{Key: "sampleId", Value: uuid.NewString()}},
		)
		c.Set(validations.UserTokenKey, &models.UserToken{ID: mockUserID})
		handler.UploadFiles(c)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, w.Body.String(),
			fmt.Sprintf("The upload exceeds the maximum size of %dMB.",
				int64(1)>>20))
		assert.NoFileExists(t, filepath.Join(dir, "reads_R1.fastq"))
	})

	t.Run("Error - AttachFiles Failure Removes Files", func(t *testing.T) {
		buf, mw := createFormFile("fastq1", "reads_R1.fastq")
		dir := t.TempDir()

		svc := uploadMock(mockUserID, dir, apperrors.ErrMissingFiles)
		handler := sample.NewSampleHandler(svc, nil, sample.Config{})

		c, w := testutils.SetupGinMultipartContext(
			http.MethodPut, "/api/sample", buf, mw.FormDataContentType(),
			nil, gin.Params{{Key: "sampleId", Value: uuid.NewString()}},
		)
		c.Set(validations.UserTokenKey, &models.UserToken{ID: mockUserID})
		handler.UploadFiles(c)

		assert.Equal(t, http.StatusBadRequest, w.Code)

		entries, err := os.ReadDir(dir)

		assert.NoError(t, err)
		assert.Empty(t, entries, "saved files should be removed on failure")
	})

	t.Run("Error - Duplicate Fastq Filenames", func(t *testing.T) {
		var buf bytes.Buffer
		mw := multipart.NewWriter(&buf)
		fw1, _ := mw.CreateFormFile("fastq1", "same_R2.fastq")
		io.WriteString(fw1, "@r1\nATCG\n+\nIIII\n")
		fw2, _ := mw.CreateFormFile("fastq2", "same_R2.fastq")
		io.WriteString(fw2, "@r2\nGCTA\n+\nIIII\n")
		mw.Close()

		dir := t.TempDir()
		svc := uploadMock(mockUserID, dir, nil)
		handler := sample.NewSampleHandler(svc, nil, sample.Config{})

		c, w := testutils.SetupGinMultipartContext(
			http.MethodPut, "/api/sample", &buf, mw.FormDataContentType(),
			nil, gin.Params{{Key: "sampleId", Value: uuid.NewString()}},
		)
		c.Set(validations.UserTokenKey, &models.UserToken{ID: mockUserID})
		handler.UploadFiles(c)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, w.Body.String(), "Fastq1 and Fastq2 cannot be the same file.")
		entries, err := os.ReadDir(dir)
		assert.NoError(t, err)
		assert.Empty(t, entries)
	})

	t.Run("Error - Identical Fastq File Contents", func(t *testing.T) {
		var buf bytes.Buffer
		mw := multipart.NewWriter(&buf)
		fw1, _ := mw.CreateFormFile("fastq1", "copy_R1.fastq")
		io.WriteString(fw1, "@same\nATCG\n+\nIIII\n")
		fw2, _ := mw.CreateFormFile("fastq2", "copy_R2.fastq")
		io.WriteString(fw2, "@same\nATCG\n+\nIIII\n")
		mw.Close()

		dir := t.TempDir()
		svc := uploadMock(mockUserID, dir, nil)
		handler := sample.NewSampleHandler(svc, nil, sample.Config{})

		c, w := testutils.SetupGinMultipartContext(
			http.MethodPut, "/api/sample", &buf, mw.FormDataContentType(),
			nil, gin.Params{{Key: "sampleId", Value: uuid.NewString()}},
		)
		c.Set(validations.UserTokenKey, &models.UserToken{ID: mockUserID})
		handler.UploadFiles(c)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, w.Body.String(), "Fastq1 and Fastq2 cannot be the same file.")
		entries, err := os.ReadDir(dir)
		assert.NoError(t, err)
		assert.Empty(t, entries)
	})

	t.Run("Error - Failed Upload Preserves Existing File", func(t *testing.T) {
		dir := t.TempDir()
		existingPath := filepath.Join(dir, "reads_R1.fastq")
		err := os.WriteFile(existingPath, []byte("existing-r1-content"), 0o600)
		assert.NoError(t, err)

		buf, mw := createFormFile("fastq1", "reads_R1.fastq")
		svc := uploadMock(mockUserID, dir, apperrors.ErrMissingFastq2)
		handler := sample.NewSampleHandler(svc, nil, sample.Config{})

		c, w := testutils.SetupGinMultipartContext(
			http.MethodPut, "/api/sample", buf, mw.FormDataContentType(),
			nil, gin.Params{{Key: "sampleId", Value: uuid.NewString()}},
		)
		c.Set(validations.UserTokenKey, &models.UserToken{ID: mockUserID})
		handler.UploadFiles(c)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		content, err := os.ReadFile(existingPath)
		assert.NoError(t, err)
		assert.Equal(t, "existing-r1-content", string(content))

		entries, err := os.ReadDir(dir)
		assert.NoError(t, err)
		assert.Len(t, entries, 1)
		assert.Equal(t, "reads_R1.fastq", entries[0].Name())
	})

	t.Run("Error - Client Disconnected Returns 499", func(t *testing.T) {
		dir := t.TempDir()
		existingPath := filepath.Join(dir, "reads_R1.fastq")
		err := os.WriteFile(existingPath, []byte("existing-r1-content"), 0o600)
		assert.NoError(t, err)

		var truncated bytes.Buffer
		mw := multipart.NewWriter(&truncated)
		fw, _ := mw.CreateFormFile("fastq1", "reads_R1.fastq")
		_, _ = fw.Write([]byte("partial"))
		// Intentionally omit mw.Close() so NextPart returns unexpected EOF.

		svc := uploadMock(mockUserID, dir, nil)
		handler := sample.NewSampleHandler(svc, nil, sample.Config{})

		c, w := testutils.SetupGinMultipartContext(
			http.MethodPut, "/api/sample", &truncated, mw.FormDataContentType(),
			nil, gin.Params{{Key: "sampleId", Value: uuid.NewString()}},
		)
		ctx, cancel := context.WithCancel(c.Request.Context())
		cancel()
		c.Request = c.Request.WithContext(ctx)
		c.Set(validations.UserTokenKey, &models.UserToken{ID: mockUserID})

		handler.UploadFiles(c)

		assert.Equal(t, 499, w.Code)
		content, err := os.ReadFile(existingPath)
		assert.NoError(t, err)
		assert.Equal(t, "existing-r1-content", string(content))

		entries, err := os.ReadDir(dir)
		assert.NoError(t, err)
		assert.Len(t, entries, 1)
	})

	t.Run("Success - Sanitizes Spaces and Parentheses in Uploaded Filenames", func(t *testing.T) {
		var buf bytes.Buffer
		mw := multipart.NewWriter(&buf)

		writeGzip := func(field, file, content string) {
			fw, _ := mw.CreateFormFile(field, file)
			gz := gzip.NewWriter(fw)
			_, _ = io.WriteString(gz, content)
			_ = gz.Close()
		}
		writeGzip("fastq1", "B380.16 (CBAS1071)_R1.fastq.gz", "r1-content")
		writeGzip("fastq2", "B380.16 (CBAS1071)_R2.fastq.gz", "r2-content")
		mw.Close()

		dir := t.TempDir()
		var attached dtos.SampleAttachmentInput
		svc := &mocks.MockSampleService{
			GetSampleForUploadFunc: func(_ context.Context,
				_ uuid.UUID) (*models.Sample, error) {
				s := testmodels.CreateMockSample()
				s.UserID = mockUserID
				return &s, nil
			},
			PrepareSampleFolderFunc: func(_ context.Context, _,
				_ uuid.UUID) (string, error) {
				return dir, nil
			},
			AttachFilesFunc: func(_ context.Context, _,
				_ uuid.UUID, input dtos.SampleAttachmentInput) error {
				attached = input
				return nil
			},
		}
		handler := sample.NewSampleHandler(svc, nil, sample.Config{})

		c, w := testutils.SetupGinMultipartContext(
			http.MethodPut, "/api/sample", &buf, mw.FormDataContentType(),
			nil, gin.Params{{Key: "sampleId", Value: uuid.NewString()}},
		)
		c.Set(validations.UserTokenKey, &models.UserToken{ID: mockUserID})
		handler.UploadFiles(c)

		assert.Equal(t, http.StatusOK, w.Code)
		if assert.NotNil(t, attached.Fastq1) {
			assert.Equal(t, "B380.16_CBAS1071_R1.fastq.gz", *attached.Fastq1)
		}
		if assert.NotNil(t, attached.Fastq2) {
			assert.Equal(t, "B380.16_CBAS1071_R2.fastq.gz", *attached.Fastq2)
		}
		assert.FileExists(t, filepath.Join(dir, "B380.16_CBAS1071_R1.fastq.gz"))
		assert.FileExists(t, filepath.Join(dir, "B380.16_CBAS1071_R2.fastq.gz"))
	})

	t.Run("Success - Sanitizes FASTA Upload with Spaces and Parentheses", func(t *testing.T) {
		buf, mw := createFormFile("fasta", "B380.16 (CBAS1071).fasta")
		dir := t.TempDir()

		var attached dtos.SampleAttachmentInput
		svc := &mocks.MockSampleService{
			GetSampleForUploadFunc: func(_ context.Context,
				_ uuid.UUID) (*models.Sample, error) {
				s := testmodels.CreateMockSample()
				s.UserID = mockUserID
				return &s, nil
			},
			PrepareSampleFolderFunc: func(_ context.Context, _,
				_ uuid.UUID) (string, error) {
				return dir, nil
			},
			AttachFilesFunc: func(_ context.Context, _,
				_ uuid.UUID, input dtos.SampleAttachmentInput) error {
				attached = input
				return nil
			},
		}
		handler := sample.NewSampleHandler(svc, nil, sample.Config{})

		c, w := testutils.SetupGinMultipartContext(
			http.MethodPut, "/api/sample", buf, mw.FormDataContentType(),
			nil, gin.Params{{Key: "sampleId", Value: uuid.NewString()}},
		)
		c.Set(validations.UserTokenKey, &models.UserToken{ID: mockUserID})
		handler.UploadFiles(c)

		assert.Equal(t, http.StatusOK, w.Code)
		if assert.NotNil(t, attached.Fasta) {
			assert.Equal(t, "B380.16_CBAS1071.fasta", *attached.Fasta)
		}
		assert.FileExists(t, filepath.Join(dir, "B380.16_CBAS1071.fasta"))
	})

	t.Run("Error - Collision After Sanitization", func(t *testing.T) {
		var buf bytes.Buffer
		mw := multipart.NewWriter(&buf)

		fw, _ := mw.CreateFormFile("fastq1", "sample (1).fastq")
		_, _ = io.WriteString(fw, "r1")
		fw, _ = mw.CreateFormFile("fastq2", "sample_1.fastq")
		_, _ = io.WriteString(fw, "r2")
		mw.Close()

		dir := t.TempDir()
		svc := uploadMock(mockUserID, dir, nil)
		handler := sample.NewSampleHandler(svc, nil, sample.Config{})

		c, w := testutils.SetupGinMultipartContext(
			http.MethodPut, "/api/sample", &buf, mw.FormDataContentType(),
			nil, gin.Params{{Key: "sampleId", Value: uuid.NewString()}},
		)
		c.Set(validations.UserTokenKey, &models.UserToken{ID: mockUserID})
		handler.UploadFiles(c)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, w.Body.String(), "Fastq1 and Fastq2 cannot be the same file.")
		assert.NoFileExists(t, filepath.Join(dir, "sample_1.fastq"))
	})

	t.Run("Error - Bare Extension After Sanitization Rejected", func(t *testing.T) {
		buf, mw := createFormFile("fastq1", "().fastq")
		dir := t.TempDir()

		svc := uploadMock(mockUserID, dir, nil)
		handler := sample.NewSampleHandler(svc, nil, sample.Config{})

		c, w := testutils.SetupGinMultipartContext(
			http.MethodPut, "/api/sample", buf, mw.FormDataContentType(),
			nil, gin.Params{{Key: "sampleId", Value: uuid.NewString()}},
		)
		c.Set(validations.UserTokenKey, &models.UserToken{ID: mockUserID})
		handler.UploadFiles(c)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, w.Body.String(), "File type not supported.")
		assert.NoFileExists(t, filepath.Join(dir, ".fastq"))
	})
}

func uploadMock(userID uuid.UUID, dir string,
	attachErr error) *mocks.MockSampleService {
	return &mocks.MockSampleService{
		GetSampleForUploadFunc: func(_ context.Context,
			_ uuid.UUID) (*models.Sample, error) {
			sample := testmodels.CreateMockSample()
			sample.UserID = userID
			return &sample, nil
		},
		PrepareSampleFolderFunc: func(_ context.Context, _,
			_ uuid.UUID) (string, error) {
			return dir, nil
		},
		AttachFilesFunc: func(ctx context.Context, sampleID,
			uid uuid.UUID, input dtos.SampleAttachmentInput) error {
			return attachErr
		},
	}
}
