package db

import (
	"CrocsClub/pkg/config"
	"CrocsClub/pkg/domain"
	"fmt"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func ConnectDatabase(cfg config.Config) (*gorm.DB, error) {
	psqlInfo := fmt.Sprintf("host=%s user=%s dbname=%s port=%s password=%s", cfg.DBHost, cfg.DBUser, cfg.DBName, cfg.DBPort, cfg.DBPassword)
	db, err := gorm.Open(postgres.Open(psqlInfo), &gorm.Config{SkipDefaultTransaction: true})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %v", err)
	}

	// Perform all migrations
	if err := db.AutoMigrate(
		&domain.Users{},
		&domain.Admin{},
		
	); err != nil {
		return nil, fmt.Errorf("failed to auto-migrate: %v", err)
	}

	if err := CheckAndCreateAdmin(db); err != nil {
		return nil, fmt.Errorf("failed to create admin: %v", err)
	}

	return db, nil
}

func CheckAndCreateAdmin(db *gorm.DB) error {
	var count int64
	if err := db.Model(&domain.Admin{}).Count(&count).Error; err != nil {
		return err
	}

	if count == 0 {
		password := "Anu@20+1"
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			return fmt.Errorf("failed to hash password: %v", err)
		}

		admin := domain.Admin{
			ID:       1,
			Name:     "CrocsClub",
			Username: "crocsclub@gmail.com",
			Password: string(hashedPassword),
		}

		if err := db.Create(&admin).Error; err != nil {
			return fmt.Errorf("failed to create admin: %v", err)
		}
	}

	return nil
}
