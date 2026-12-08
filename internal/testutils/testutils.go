package testutils

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/CABGenOrg/cabgen_backend/internal/db"
	"github.com/CABGenOrg/cabgen_backend/internal/translation"
	"github.com/gin-gonic/gin"
	"github.com/pressly/goose/v3"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

type PostgresTestServer struct {
	container    *tcpostgres.PostgresContainer
	adminDB      db.Database
	baseConnStr  string
	templateName string
	dbCounter    atomic.Uint64
	mu           sync.Mutex
}

func replaceDBName(connStr, dbName string) (string, error) {
	u, err := url.Parse(connStr)
	if err != nil {
		return "", err
	}
	u.Path = "/" + dbName
	return u.String(), nil
}

func NewPostgresTestServer(ctx context.Context, migrationsDir string) (
	*PostgresTestServer, error) {
	container, err := tcpostgres.Run(ctx,
		"postgres:18-alpine",
		tcpostgres.WithDatabase("postgres"),
		tcpostgres.WithUsername("test"),
		tcpostgres.WithPassword("test"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(60*time.Second),
		),
	)
	if err != nil {
		return nil, err
	}

	cleanupContainer := func() {
		_ = container.Terminate(context.Background())
	}

	adminConnStr, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		cleanupContainer()
		return nil, err
	}

	adminDB, err := db.NewDatabase(ctx, "postgres", adminConnStr)
	if err != nil {
		cleanupContainer()
		return nil, err
	}

	templateName := "cabgen_template"
	if _, err := adminDB.DB().ExecContext(ctx,
		fmt.Sprintf("CREATE DATABASE %s", templateName)); err != nil {
		_ = adminDB.Close()
		cleanupContainer()
		return nil, err
	}

	templateConnStr, err := replaceDBName(adminConnStr, templateName)
	if err != nil {
		_ = adminDB.Close()
		cleanupContainer()
		return nil, err
	}

	templateDB, err := db.NewDatabase(ctx, "postgres", templateConnStr)
	if err != nil {
		_ = adminDB.Close()
		cleanupContainer()
		return nil, err
	}

	if err := goose.SetDialect("postgres"); err != nil {
		_ = templateDB.Close()
		_ = adminDB.Close()
		cleanupContainer()
		return nil, err
	}

	if err := goose.Up(templateDB.DB(), migrationsDir); err != nil {
		_ = templateDB.Close()
		_ = adminDB.Close()
		cleanupContainer()
		return nil, err
	}

	// Must close all connections to the template DB before cloning it.
	if err := templateDB.Close(); err != nil {
		_ = adminDB.Close()
		cleanupContainer()
		return nil, err
	}

	return &PostgresTestServer{
		container:    container,
		adminDB:      adminDB,
		baseConnStr:  adminConnStr,
		templateName: templateName,
	}, nil
}

func (s *PostgresTestServer) NewDatabase(t *testing.T) db.Database {
	t.Helper()

	ctx := context.Background()
	dbName := fmt.Sprintf("test_%d", s.dbCounter.Add(1))

	s.mu.Lock()
	_, err := s.adminDB.DB().ExecContext(ctx,
		fmt.Sprintf("CREATE DATABASE %s TEMPLATE %s", dbName, s.templateName))
	s.mu.Unlock()
	if err != nil {
		t.Fatalf("failed to create test database %s: %v", dbName, err)
	}

	dropTestDB := func() {
		_, _ = s.adminDB.DB().ExecContext(context.Background(),
			fmt.Sprintf("DROP DATABASE IF EXISTS %s WITH (FORCE)", dbName))
	}

	dsn, err := replaceDBName(s.baseConnStr, dbName)
	if err != nil {
		dropTestDB()
		t.Fatalf("failed to build test DSN: %v", err)
	}

	database, err := db.NewDatabase(ctx, "postgres", dsn)
	if err != nil {
		dropTestDB()
		t.Fatalf("failed to connect to test database %s: %v", dbName, err)
	}

	t.Cleanup(func() {
		_ = database.Close()
		dropTestDB()
	})

	return database
}

func (s *PostgresTestServer) Close() {
	if s.adminDB != nil {
		_ = s.adminDB.Close()
	}
	if s.container != nil {
		_ = s.container.Terminate(context.Background())
	}
}

func SetupGinContext(method, URL, body string, headers map[string]string,
	params gin.Params) (*gin.Context, *httptest.ResponseRecorder) {
	req := httptest.NewRequest(
		method,
		URL,
		bytes.NewBufferString(body),
	)

	req.Header.Set("Content-Type", "application/json")

	for k, v := range headers {
		req.Header.Set(k, v)
	}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req
	c.Params = params

	return c, w
}

func SetupGinMultipartContext(
	method, URL string,
	body *bytes.Buffer,
	contentType string,
	headers map[string]string,
	params gin.Params,
) (*gin.Context, *httptest.ResponseRecorder) {
	c, w := SetupGinContext(method, URL, "", nil, params)

	req := httptest.NewRequest(method, URL, body)

	for k, vals := range c.Request.Header {
		for _, v := range vals {
			req.Header.Set(k, v)
		}
	}

	req.Header.Set("Content-Type", contentType)

	for k, v := range headers {
		req.Header.Set(k, v)
	}

	c.Request = req
	return c, w
}
func SetupTestContext() {
	gin.SetMode(gin.TestMode)
	translation.LoadTranslation()
}

func CopyMap(original map[string]any) map[string]any {
	copy := make(map[string]any, len(original))
	maps.Copy(copy, original)
	return copy
}

func ToJSON(body any) string {
	jsonBytes, err := json.Marshal(body)
	if err != nil {
		log.Fatalf("Failed to convert body to JSON: %v", err)
	}
	return string(jsonBytes)
}

func SetupMiddlewareContext() (*httptest.ResponseRecorder, *gin.Engine) {
	return httptest.NewRecorder(), gin.New()
}

func AddMiddlewares(engine *gin.Engine, middlewares ...gin.HandlerFunc) {
	for _, m := range middlewares {
		engine.Use(m)
	}
}

func AddTestGetRoute(engine *gin.Engine, statusCode int) {
	engine.GET("/", func(c *gin.Context) {
		if statusCode <= 0 {
			c.Status(http.StatusOK)
		} else {
			c.Status(statusCode)
		}
	})
}

func DoGetRequest(r *gin.Engine, w *httptest.ResponseRecorder) {
	req, _ := http.NewRequest(http.MethodGet, "/", nil)
	r.ServeHTTP(w, req)
}

func BindFilter[T any](query string) (*T, error) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodGet, "/?"+query, nil)
	filter := new(T)
	err := c.ShouldBindQuery(filter)
	return filter, err
}

func WriteMockEnvFile(t *testing.T, envFilePath, envContent string) {
	if err := os.WriteFile(envFilePath, []byte(envContent), 0644); err != nil {
		t.Errorf("failed to write mock env file: %v", err)
	}
}

func NewMockLogger(level zapcore.Level) (*zap.Logger, *observer.ObservedLogs) {
	observedCore, logs := observer.New(level)
	return zap.New(observedCore), logs
}

func WriteMockFile(t *testing.T, filePath string, data []byte) {
	if err := os.WriteFile(filePath, data, 0644); err != nil {
		t.Error("failed to write mock file")
	}
}
