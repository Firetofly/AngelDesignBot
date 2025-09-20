package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var Logger *zap.SugaredLogger

func InitLogger(production bool) {
	var config zap.Config

	if production {
		// Конфигурация для продакшена
		config = zap.NewProductionConfig()
		config.OutputPaths = []string{"stdout", "/log/app.log"}
		config.ErrorOutputPaths = []string{"stderr", "/log/error.log"}
	} else {
		// Конфигурация для разработки
		config = zap.NewDevelopmentConfig()
		config.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	}

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error with processing enviroment files")
	}

	// Настройка уровня логирования из переменной окружения
	logLevel, _ := os.LookupEnv("LOG_LEVEL")
	if logLevel != "" {
		var level zapcore.Level
		if err := level.UnmarshalText([]byte(logLevel)); err == nil {
			config.Level = zap.NewAtomicLevelAt(level)
		}
	}

	// Создание логгера
	baseLogger, err := config.Build()
	if err != nil {
		panic(err)
	}

	defer baseLogger.Sync()
	Logger = baseLogger.Sugar()
}
