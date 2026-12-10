package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/joho/godotenv"
)

type AllEnvVariables struct {
	AppRoot                  string
	DatabaseConnectionString string
	AccessKey                []byte
	RefreshKey               []byte
	Port                     int
	AdminPassword            string
	Environment              string
	APIHost                  string
	SenderEmail              string
	SenderLogin              string
	SenderPassword           string
	SMTPHost                 string
	SMTPPort                 int
	RedisURL                 string
	FrontendURL              string
	PlatformStatus           models.PlatformStatus
	FastQCPath               string
	AbricatePath             string
	MlstPath                 string
	CheckMPath               string
	CheckMDataPath           string
	Kraken2Path              string
	KrakenDBPath             string
	BaktaDBPath              string
	UnicyclerPath            string
	FastaniPath              string
	SpadesPath               string
	ResfinderDBPath          string
	PoliDbPseudo             string
	PoliDbKleb               string
	PoliDbEntero             string
	PoliDbAcineto            string
	OtherDbPseudo            string
	OtherDbKleb              string
	OtherDbEntero            string
	OtherDbAcineto           string
	FastaniListKleb          string
	FastaniListEntero        string
	FastaniListAcineto       string
	AnalysisConcurrency      int
	MaxUploadSize            int64
}

/*
LoadEnvVariables loads environment variables from a .env file (or the process
environment when the file is absent) and returns an AllEnvVariables struct.
*/
func LoadEnvVariables(envFile string) (AllEnvVariables, error) {
	var cfg AllEnvVariables
	var err error

	if envFile != "" {
		godotenv.Overload(envFile)
	} else {
		godotenv.Overload()
	}

	portStr := os.Getenv("PORT")
	if portStr == "" {
		return AllEnvVariables{}, fmt.Errorf("port variable is missing")
	}

	cfg.Port, err = strconv.Atoi(portStr)
	if err != nil {
		return AllEnvVariables{}, err
	}

	cfg.SMTPPort, err = strconv.Atoi(os.Getenv("SMTP_PORT"))
	if err != nil {
		return AllEnvVariables{},
			fmt.Errorf("SMTP_PORT must be a valid integer: %w", err)
	}

	if acStr := os.Getenv("ANALYSIS_CONCURRENCY"); acStr != "" {
		cfg.AnalysisConcurrency, err = strconv.Atoi(acStr)
		if err != nil {
			return AllEnvVariables{}, fmt.Errorf(
				"ANALYSIS_CONCURRENCY must be a valid integer: %w", err)
		}
	} else {
		cfg.AnalysisConcurrency = 1
	}

	cfg.MaxUploadSize = 10240 << 20
	if musStr := os.Getenv("MAX_UPLOAD_SIZE_MB"); musStr != "" {
		mus, parseErr := strconv.Atoi(musStr)
		if parseErr != nil {
			return AllEnvVariables{}, fmt.Errorf(
				"MAX_UPLOAD_SIZE_MB must be a valid integer: %w", parseErr)
		}
		cfg.MaxUploadSize = int64(mus) << 20
	}

	sslMode := os.Getenv("DB_SSLMODE")
	if sslMode == "" {
		sslMode = "disable"
	}

	cfg.DatabaseConnectionString = fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=5432 sslmode=%s",
		os.Getenv("DB_HOST"), os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"), os.Getenv("DB_NAME"), sslMode)

	cfg.Environment = os.Getenv("ENVIRONMENT")
	cfg.AppRoot = os.Getenv("APP_ROOT")
	if cfg.AppRoot == "" {
		cfg.AppRoot, err = resolveAppRoot()
		if err != nil {
			return AllEnvVariables{}, err
		}
	}
	cfg.AccessKey = []byte(os.Getenv("SECRET_ACCESS_KEY"))
	cfg.RefreshKey = []byte(os.Getenv("SECRET_REFRESH_KEY"))
	cfg.AdminPassword = os.Getenv("ADMIN_PASSWORD")
	cfg.APIHost = os.Getenv("API_HOST")
	cfg.SenderEmail = os.Getenv("SENDER_EMAIL")
	cfg.SenderLogin = os.Getenv("SENDER_LOGIN")
	cfg.SenderPassword = os.Getenv("SENDER_PASSWORD")
	cfg.SMTPHost = os.Getenv("SMTP_HOST")
	cfg.RedisURL = os.Getenv("REDIS_URL")
	cfg.FrontendURL = os.Getenv("FRONTEND_URL")
	cfg.PlatformStatus = models.ParsePlatformStatus(os.Getenv("PLATFORM_STATUS"))

	if cfg.Environment != "dev" && cfg.Environment != "" {
		for name, secret := range map[string]string{
			"SECRET_ACCESS_KEY":  string(cfg.AccessKey),
			"SECRET_REFRESH_KEY": string(cfg.RefreshKey),
			"ADMIN_PASSWORD":     cfg.AdminPassword,
			"SENDER_PASSWORD":    cfg.SenderPassword,
		} {
			if secret == "" {
				return AllEnvVariables{}, fmt.Errorf(
					"%s is required when ENVIRONMENT is not dev", name)
			}
		}
	}

	cfg.FastQCPath = os.Getenv("FASTQC_PATH")
	cfg.AbricatePath = os.Getenv("ABRICATE_PATH")
	cfg.MlstPath = os.Getenv("MLST_PATH")
	cfg.CheckMPath = os.Getenv("CHECKM_PATH")
	cfg.CheckMDataPath = os.Getenv("CHECKM_DATA_PATH")
	cfg.Kraken2Path = os.Getenv("KRAKEN2_PATH")
	cfg.KrakenDBPath = os.Getenv("KRAKEN_DB_PATH")
	cfg.BaktaDBPath = os.Getenv("BAKTA_DB_PATH")
	cfg.UnicyclerPath = os.Getenv("UNICYCLER_PATH")
	cfg.FastaniPath = os.Getenv("FASTANI_PATH")
	cfg.SpadesPath = os.Getenv("SPADES_PATH")
	cfg.ResfinderDBPath = os.Getenv("RESFINDER_DB_PATH")
	cfg.PoliDbPseudo = os.Getenv("POLI_DB_PSEUDO")
	cfg.PoliDbKleb = os.Getenv("POLI_DB_KLEB")
	cfg.PoliDbEntero = os.Getenv("POLI_DB_ENTERO")
	cfg.PoliDbAcineto = os.Getenv("POLI_DB_ACINETO")
	cfg.OtherDbPseudo = os.Getenv("OTHER_DB_PSEUDO")
	cfg.OtherDbKleb = os.Getenv("OTHER_DB_KLEB")
	cfg.OtherDbEntero = os.Getenv("OTHER_DB_ENTERO")
	cfg.OtherDbAcineto = os.Getenv("OTHER_DB_ACINETO")
	cfg.FastaniListKleb = os.Getenv("FASTANI_LIST_KLEB")
	cfg.FastaniListEntero = os.Getenv("FASTANI_LIST_ENTERO")
	cfg.FastaniListAcineto = os.Getenv("FASTANI_LIST_ACINETO")

	return cfg, nil
}

func resolveAppRoot() (string, error) {
	if cwd, err := os.Getwd(); err == nil {
		current := cwd
		for {
			if _, err := os.Stat(
				filepath.Join(current, "go.mod")); err == nil {
				return current, nil
			}

			parent := filepath.Dir(current)
			if parent == current {
				break
			}
			current = parent
		}
	}

	return os.Getwd()
}
