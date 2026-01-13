package services

import (
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type HealthCheckService interface {
	GormCheck() error
	Mem() error
}
type healthCheckService struct {
	Log *logrus.Logger
	DB  *gorm.DB
}

func (s *healthCheckService) GormCheck() error {
	sqlDB, errDB := s.DB.DB()
	if errDB != nil {
		s.Log.Errorf("failed to access the database connection pool: %v", errDB)
		return errDB
	}

	if err := sqlDB.Ping(); err != nil {
		s.Log.Errorf("failed to ping the database: %v", err)
		return err
	}

	s.Log.Info("Database health check passed")
	return nil
}

func (s *healthCheckService) Mem() error {
	// TODO: Implement memory check if needed
	s.Log.Info("Memory health check called")
	return nil
}

func NewHealthCheckService(log *logrus.Logger, db *gorm.DB) HealthCheckService {
	return &healthCheckService{
		Log: log,
		DB:  db,
	}
}
