package postgres

import (
	"UrlShortener/internal/domain/url"
	"fmt"
	"log/slog"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Storage struct {
	db *gorm.DB
}

func New(databaseURL string, log *slog.Logger) (*Storage, error) {
	const op = "storage.postgres.New"

	db, err := gorm.Open(postgres.Open(databaseURL), &gorm.Config{})
	if err != nil {
		log.Error("failed to connect to database", slog.String("database_url", databaseURL), slog.String("error", err.Error()))
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	err = db.AutoMigrate(&url.URL{})
	if err != nil {
		log.Error("failed to migrate database", slog.String("database_url", databaseURL), slog.String("error", err.Error()))
		return nil, fmt.Errorf("%s: migrate: %w", op, err)
	}

	log.Info("connected to database successfully")

	return &Storage{db: db}, nil
}

// SaveURL сохраняет URL в базу
func (s *Storage) SaveURL(alias string, originalURL string) (int64, error) {
	const op = "storage.postgres.SaveURL"

	urlModel := url.URL{
		Alias:      alias,
		Url:        originalURL,
		ClickCount: 0,
	}

	result := s.db.Create(&urlModel)
	if result.Error != nil {
		return 0, fmt.Errorf("%s: %w", op, result.Error)
	}

	return int64(urlModel.ID), nil
}

// GetURL возвращает оригинальный URL по алиасу
func (s *Storage) GetURL(alias string) (string, error) {
	const op = "storage.postgres.GetURL"

	var urlModel url.URL
	result := s.db.Where("alias = ?", alias).First(&urlModel)
	if result.Error != nil {
		return "", fmt.Errorf("%s: %w", op, result.Error)
	}

	// Увеличиваем счетчик кликов
	s.db.Model(&urlModel).Update("click_count", gorm.Expr("click_count + ?", 1))

	return urlModel.Url, nil
}

// GetURLByID возвращает URL по ID
func (s *Storage) GetURLByID(id int64) (*url.URL, error) {
	const op = "storage.postgres.GetURLByID"

	var urlModel url.URL
	result := s.db.First(&urlModel, id)
	if result.Error != nil {
		return nil, fmt.Errorf("%s: %w", op, result.Error)
	}

	return &urlModel, nil
}

// DeleteURL удаляет URL по алиасу
func (s *Storage) DeleteURL(alias string) error {
	const op = "storage.postgres.DeleteURL"

	result := s.db.Where("alias = ?", alias).Delete(&url.URL{})
	if result.Error != nil {
		return fmt.Errorf("%s: %w", op, result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("%s: url not found", op)
	}

	return nil
}
