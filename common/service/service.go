package service

import (
	"log/slog"

	"gorm.io/gorm"
)

type Service struct {
	Orm *gorm.DB
	Log *slog.Logger
}
