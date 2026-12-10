package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/CABGenOrg/cabgen_backend/internal/config"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils"

	"github.com/stretchr/testify/assert"
)

func TestLoadEnvVariables(t *testing.T) {
	t.Run("Success - Corrected Env file", func(t *testing.T) {
		os.Unsetenv("PORT")
		defer os.Unsetenv("PORT")

		envContent := `
			APP_ROOT=/app
			DB_HOST=localhost
			DB_USER=user
			DB_PASSWORD=password
			DB_NAME=name
			DB_SSLMODE=require
			FRONTEND_URL=http://frontend.com
			PORT=8080
			ACCESS_SECRET_KEY=access_secret
			REFRESH_SECRET_KEY=refresh_secret
			ADMIN_PASSWORD=adminpass
			ENVIRONMENT=dev
			API_HOST=localhost
			SENDER_EMAIL=test@gmail.com
			SENDER_PASSWORD=sender_password
			SMTP_HOST=smtp.gmail.com
			SMTP_PORT=587
			REDIS_URL=redis:6379/0
			FASTQC_PATH=/usr/bin/fastqc
			ABRICATE_PATH=/usr/bin/abricate
			MLST_PATH=/usr/bin/mlst
			CHECKM_PATH=/usr/bin/checkm2
			CHECKM_DATA_PATH=/usr/lib/checkm2/database.dmnd
			KRAKEN2_PATH=/usr/bin/kraken2
			KRAKEN_DB_PATH=/data/kraken_db
			BAKTA_DB_PATH=/data/bakta_db
			UNICYCLER_PATH=/usr/bin/unicycler
			FASTANI_PATH=/usr/bin/fastani
			SPADES_PATH=/usr/bin/spades
			RESFINDER_DB_PATH=/data/resfinder_db
			POLI_DB_PSEUDO=/dbs/poli/proteins_pseudo_poli.fasta
			POLI_DB_KLEB=/dbs/poli/proteins_kleb_poli.fasta
			POLI_DB_ENTERO=/dbs/poli/proteins_Ecloacae_poli.fasta
			POLI_DB_ACINETO=/dbs/poli/proteins_acineto_poli.fasta
			OTHER_DB_PSEUDO=/dbs/other/proteins_outrasMut_pseudo.fasta
			OTHER_DB_KLEB=/dbs/other/proteins_outrasMut_kleb.fasta
			OTHER_DB_ENTERO=/dbs/other/proteins_outrasMut_Ecloacae.fasta
			OTHER_DB_ACINETO=/dbs/other/proteins_outrasMut_acineto.fasta
			FASTANI_LIST_KLEB=/dbs/fastani/kleb_database/lista-kleb
			FASTANI_LIST_ENTERO=/dbs/fastani/fastANI/list_entero
			FASTANI_LIST_ACINETO=/dbs/fastani/fastANI_acineto/list-acineto
			ANALYSIS_CONCURRENCY=4
		`
		expectedAppRoot := "/app"
		expectedDbHost := "localhost"
		expectedUser := "user"
		expectedPassword := "password"
		expectedDbName := "name"
		expectedFrontendUrl := "http://frontend.com"
		expectedPort := 8080
		expectedAccessSecret := "access_secret"
		expectedRefreshSecret := "refresh_secret"
		expectedAdminPassword := "adminpass"
		expectedEnvironment := "dev"
		expectedAPIHost := "localhost"
		expectedSenderEmail := "test@gmail.com"
		expectedSenderPassword := "sender_password"
		expectedSMTPHost := "smtp.gmail.com"
		expectedSMTPPort := 587
		expectedRedisURL := "redis:6379/0"
		expectedFastQCPath := "/usr/bin/fastqc"
		expectedAbricatePath := "/usr/bin/abricate"
		expectedMlstPath := "/usr/bin/mlst"
		expectedCheckMPath := "/usr/bin/checkm2"
		expectedCheckMDataPath := "/usr/lib/checkm2/database.dmnd"
		expectedKraken2Path := "/usr/bin/kraken2"
		expectedKrakenDBPath := "/data/kraken_db"
		expectedBaktaDBPath := "/data/bakta_db"
		expectedUnicyclerPath := "/usr/bin/unicycler"
		expectedFastaniPath := "/usr/bin/fastani"
		expectedSpadesPath := "/usr/bin/spades"
		expectedResfinderDBPath := "/data/resfinder_db"
		expectedPoliDbPseudo := "/dbs/poli/proteins_pseudo_poli.fasta"
		expectedPoliDbKleb := "/dbs/poli/proteins_kleb_poli.fasta"
		expectedPoliDbEntero := "/dbs/poli/proteins_Ecloacae_poli.fasta"
		expectedPoliDbAcineto := "/dbs/poli/proteins_acineto_poli.fasta"
		expectedOtherDbPseudo := "/dbs/other/proteins_outrasMut_pseudo.fasta"
		expectedOtherDbKleb := "/dbs/other/proteins_outrasMut_kleb.fasta"
		expectedOtherDbEntero := "/dbs/other/proteins_outrasMut_Ecloacae.fasta"
		expectedOtherDbAcineto := "/dbs/other/proteins_outrasMut_acineto.fasta"
		expectedFastaniListKleb := "/dbs/fastani/kleb_database/lista-kleb"
		expectedFastaniListEntero := "/dbs/fastani/fastANI/list_entero"
		expectedFastaniListAcineto := "/dbs/fastani/fastANI_acineto/list-acineto"
		expectedAnalysisConcurrency := 4

		tempDir := t.TempDir()
		testEnvFile := filepath.Join(tempDir, "test.env")

		testutils.WriteMockEnvFile(t, testEnvFile, envContent)

		cfg, err := config.LoadEnvVariables(testEnvFile)
		assert.NoError(t, err)

		assert.Contains(t, cfg.DatabaseConnectionString, "sslmode=require")
		assert.Equal(t, expectedAppRoot, cfg.AppRoot, "expected app roots to be equal")
		assert.Equal(t, expectedDbHost, os.Getenv("DB_HOST"), "expected db hosts to be equal")
		assert.Equal(t, expectedUser, os.Getenv("DB_USER"), "expected users to be equal")
		assert.Equal(t, expectedPassword, os.Getenv("DB_PASSWORD"), "expected passwords to be equal")
		assert.Equal(t, expectedDbName, os.Getenv("DB_NAME"), "expected database names to be equal")
		assert.Equal(t, expectedFrontendUrl, cfg.FrontendURL, "expected URLs to be equal")
		assert.Equal(t, expectedAccessSecret, os.Getenv("ACCESS_SECRET_KEY"), "expected secrets to be equal")
		assert.Equal(t, expectedRefreshSecret, os.Getenv("REFRESH_SECRET_KEY"), "expected secrets to be equal")
		assert.Equal(t, expectedAdminPassword, cfg.AdminPassword, "expected passwords to be equal")
		assert.Equal(t, expectedEnvironment, cfg.Environment, "expected environments to be equal")
		assert.Equal(t, expectedAPIHost, cfg.APIHost, "expected hosts to be equal")
		assert.Equal(t, expectedSenderEmail, cfg.SenderEmail, "expected sender emails to be equal")
		assert.Equal(t, expectedSenderPassword, cfg.SenderPassword, "expected sender passwords to be equal")
		assert.Equal(t, expectedSMTPHost, cfg.SMTPHost, "expected smtp hosts to be equal")
		assert.Equal(t, expectedRedisURL, cfg.RedisURL, "expected redis urls to be equal")
		assert.Equal(t, expectedFastQCPath, cfg.FastQCPath, "expected fastqc paths to be equal")
		assert.Equal(t, expectedAbricatePath, cfg.AbricatePath, "expected abricate paths to be equal")
		assert.Equal(t, expectedMlstPath, cfg.MlstPath, "expected mlst paths to be equal")
		assert.Equal(t, expectedCheckMPath, cfg.CheckMPath, "expected checkm paths to be equal")
		assert.Equal(t, expectedCheckMDataPath, cfg.CheckMDataPath, "expected checkm data paths to be equal")
		assert.Equal(t, expectedKraken2Path, cfg.Kraken2Path, "expected kraken2 paths to be equal")
		assert.Equal(t, expectedKrakenDBPath, cfg.KrakenDBPath, "expected kraken db paths to be equal")
		assert.Equal(t, expectedBaktaDBPath, cfg.BaktaDBPath, "expected bakta db paths to be equal")
		assert.Equal(t, expectedUnicyclerPath, cfg.UnicyclerPath, "expected unicycler paths to be equal")
		assert.Equal(t, expectedFastaniPath, cfg.FastaniPath, "expected fastani paths to be equal")
		assert.Equal(t, expectedSpadesPath, cfg.SpadesPath, "expected spades paths to be equal")
		assert.Equal(t, expectedResfinderDBPath, cfg.ResfinderDBPath, "expected resfinder db paths to be equal")
		assert.Equal(t, expectedPoliDbPseudo, cfg.PoliDbPseudo, "expected poli db pseudo to be equal")
		assert.Equal(t, expectedPoliDbKleb, cfg.PoliDbKleb, "expected poli db kleb to be equal")
		assert.Equal(t, expectedPoliDbEntero, cfg.PoliDbEntero, "expected poli db entero to be equal")
		assert.Equal(t, expectedPoliDbAcineto, cfg.PoliDbAcineto, "expected poli db acineto to be equal")
		assert.Equal(t, expectedOtherDbPseudo, cfg.OtherDbPseudo, "expected other db pseudo to be equal")
		assert.Equal(t, expectedOtherDbKleb, cfg.OtherDbKleb, "expected other db kleb to be equal")
		assert.Equal(t, expectedOtherDbEntero, cfg.OtherDbEntero, "expected other db entero to be equal")
		assert.Equal(t, expectedOtherDbAcineto, cfg.OtherDbAcineto, "expected other db acineto to be equal")
		assert.Equal(t, expectedFastaniListKleb, cfg.FastaniListKleb, "expected fastani list kleb to be equal")
		assert.Equal(t, expectedFastaniListEntero, cfg.FastaniListEntero, "expected fastani list entero to be equal")
		assert.Equal(t, expectedFastaniListAcineto, cfg.FastaniListAcineto, "expected fastani list acineto to be equal")
		assert.Equal(t, expectedAnalysisConcurrency, cfg.AnalysisConcurrency, "expected analysis concurrency to be equal")
		assert.Equal(t, expectedPort, cfg.Port, "expected ports to be equal")
		assert.Equal(t, expectedSMTPPort, cfg.SMTPPort, "expected ports to be equal")
	})

	t.Run("Error - No default env file", func(t *testing.T) {
		_, err := config.LoadEnvVariables("")
		assert.Error(t, err)
	})

	t.Run("Error - Missing secrets in production", func(t *testing.T) {
		os.Unsetenv("PORT")
		os.Unsetenv("SECRET_ACCESS_KEY")
		os.Unsetenv("ENVIRONMENT")
		defer func() {
			os.Unsetenv("PORT")
			os.Unsetenv("ENVIRONMENT")
		}()

		envContent := `
			PORT=8080
			SMTP_PORT=587
			ENVIRONMENT=prod
			DB_HOST=localhost
			DB_USER=user
			DB_PASSWORD=password
			DB_NAME=name
			SECRET_REFRESH_KEY=refresh_secret
			ADMIN_PASSWORD=adminpass
			SENDER_PASSWORD=sender_password
		`
		tempDir := t.TempDir()
		testEnvFile := filepath.Join(tempDir, "test.env")

		testutils.WriteMockEnvFile(t, testEnvFile, envContent)

		_, err := config.LoadEnvVariables(testEnvFile)

		assert.Error(t, err)
		assert.ErrorContains(t, err, "SECRET_ACCESS_KEY")
	})

	t.Run("Success - Dev allows empty secrets", func(t *testing.T) {
		os.Unsetenv("PORT")
		os.Unsetenv("SECRET_ACCESS_KEY")
		os.Unsetenv("DB_SSLMODE")
		os.Unsetenv("ENVIRONMENT")
		defer func() {
			os.Unsetenv("PORT")
			os.Unsetenv("DB_SSLMODE")
			os.Unsetenv("ENVIRONMENT")
		}()

		envContent := `
			PORT=8080
			SMTP_PORT=587
			ENVIRONMENT=dev
			DB_HOST=localhost
			DB_USER=user
			DB_PASSWORD=password
			DB_NAME=name
		`
		tempDir := t.TempDir()
		testEnvFile := filepath.Join(tempDir, "test.env")

		testutils.WriteMockEnvFile(t, testEnvFile, envContent)

		cfg, err := config.LoadEnvVariables(testEnvFile)

		assert.NoError(t, err)
		assert.Contains(t, cfg.DatabaseConnectionString, "sslmode=disable")
	})

	t.Run("Success - Max upload size set", func(t *testing.T) {
		os.Unsetenv("PORT")
		defer os.Unsetenv("PORT")
		os.Unsetenv("MAX_UPLOAD_SIZE_MB")
		defer os.Unsetenv("MAX_UPLOAD_SIZE_MB")

		envContent := `
			PORT=8080
			SMTP_PORT=587
			MAX_UPLOAD_SIZE_MB=2048
		`
		tempDir := t.TempDir()
		testEnvFile := filepath.Join(tempDir, "test.env")

		testutils.WriteMockEnvFile(t, testEnvFile, envContent)

		cfg, err := config.LoadEnvVariables(testEnvFile)

		assert.NoError(t, err)
		assert.Equal(t, int64(2048)<<20, cfg.MaxUploadSize)
	})

	t.Run("Success - Max upload size default", func(t *testing.T) {
		os.Unsetenv("PORT")
		defer os.Unsetenv("PORT")
		os.Unsetenv("MAX_UPLOAD_SIZE_MB")
		defer os.Unsetenv("MAX_UPLOAD_SIZE_MB")

		envContent := `
			PORT=8080
			SMTP_PORT=587
		`
		tempDir := t.TempDir()
		testEnvFile := filepath.Join(tempDir, "test.env")

		testutils.WriteMockEnvFile(t, testEnvFile, envContent)

		cfg, err := config.LoadEnvVariables(testEnvFile)

		assert.NoError(t, err)
		assert.Equal(t, int64(10240)<<20, cfg.MaxUploadSize)
	})

	t.Run("Error - Invalid max upload size", func(t *testing.T) {
		os.Unsetenv("PORT")
		defer os.Unsetenv("PORT")
		os.Unsetenv("MAX_UPLOAD_SIZE_MB")
		defer os.Unsetenv("MAX_UPLOAD_SIZE_MB")

		envContent := `
			PORT=8080
			SMTP_PORT=587
			MAX_UPLOAD_SIZE_MB=abc
		`
		tempDir := t.TempDir()
		testEnvFile := filepath.Join(tempDir, "test.env")

		testutils.WriteMockEnvFile(t, testEnvFile, envContent)

		_, err := config.LoadEnvVariables(testEnvFile)

		assert.Error(t, err)
		assert.ErrorContains(t, err, "MAX_UPLOAD_SIZE_MB")
	})

	t.Run("Error - No customized env file", func(t *testing.T) {
		tempDir := t.TempDir()
		testEnvFile := filepath.Join(tempDir, "test.env")

		_, err := config.LoadEnvVariables(testEnvFile)
		assert.Error(t, err)
	})

	t.Run("Error - Invalid port number", func(t *testing.T) {
		os.Unsetenv("PORT")
		defer os.Unsetenv("PORT")

		envContent := `
			DB_USER=user
			DB_PASSWORD=password
			DB_NAME=name
			FRONTEND_URL=http://frontend.com
			PORT=:8080
			ACCESS_SECRET_KEY=access_secret
			REFRESH_SECRET_KEY=refresh_secret
			ADMIN_PASSWORD=adminpass
			ENVIRONMENT=dev
			API_HOST=localhost
			SENDER_EMAIL=test@gmail.com
			SENDER_PASSWORD=sender_password
			SMTP_HOST=smtp.gmail.com
			SMTP_PORT=587
		`
		tempDir := t.TempDir()
		testEnvFile := filepath.Join(tempDir, "test.env")

		testutils.WriteMockEnvFile(t, testEnvFile, envContent)

		_, err := config.LoadEnvVariables(testEnvFile)
		assert.Error(t, err)
	})

	t.Run("Error - Invalid SMTP port number", func(t *testing.T) {
		os.Unsetenv("PORT")
		os.Unsetenv("SMTP_PORT")
		defer os.Unsetenv("PORT")
		defer os.Unsetenv("SMTP_PORT")

		envContent := `
			DB_USER=user
			DB_PASSWORD=password
			DB_NAME=name
			FRONTEND_URL=http://frontend.com
			PORT=8080
			ACCESS_SECRET_KEY=access_secret
			REFRESH_SECRET_KEY=refresh_secret
			ADMIN_PASSWORD=adminpass
			ENVIRONMENT=dev
			API_HOST=localhost
			SENDER_EMAIL=test@gmail.com
			SENDER_PASSWORD=sender_password
			SMTP_HOST=smtp.gmail.com
			SMTP_PORT=:587
		`
		tempDir := t.TempDir()
		testEnvFile := filepath.Join(tempDir, "test.env")

		testutils.WriteMockEnvFile(t, testEnvFile, envContent)

		_, err := config.LoadEnvVariables(testEnvFile)
		assert.Error(t, err)
	})

	t.Run("Success - AppRoot falls back to project root when APP_ROOT is empty", func(t *testing.T) {
		os.Unsetenv("PORT")
		os.Unsetenv("SMTP_PORT")
		os.Unsetenv("APP_ROOT")
		defer func() {
			os.Unsetenv("PORT")
			os.Unsetenv("SMTP_PORT")
			os.Unsetenv("APP_ROOT")
		}()

		envContent := `
			PORT=8080
			SMTP_PORT=587
		`
		tempDir := t.TempDir()
		testEnvFile := filepath.Join(tempDir, "test.env")

		testutils.WriteMockEnvFile(t, testEnvFile, envContent)

		cfg, err := config.LoadEnvVariables(testEnvFile)
		assert.NoError(t, err)
		assert.NotEmpty(t, cfg.AppRoot)
		assert.DirExists(t, cfg.AppRoot)
	})
}
