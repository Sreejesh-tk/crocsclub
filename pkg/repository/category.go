package repository

import (
	"CrocsClub/pkg/domain"
	interfaces "CrocsClub/pkg/repository/interfaces"
	"errors"
	"fmt"
	"strconv"
	"gorm.io/gorm"
)

type categoryRepository struct {
	DB *gorm.DB
}

func NewCategoryRepository(DB *gorm.DB) interfaces.CategoryRepository {
	return &categoryRepository{DB}
}

func (p *categoryRepository) AddCategory(c domain.Category) (domain.Category, error) {

	var count int64
	p.DB.Model(&domain.Category{}).Where("category_name = ?", c.CategoryName).Count(&count)
	if count > 0 {
		return domain.Category{}, errors.New("category already exists in the database")
	}

	var b string
	err := p.DB.Raw("INSERT INTO \"category\" (category_name) VALUES (?) RETURNING category_name", c.CategoryName).Scan(&b).Error
	if err != nil {
		return domain.Category{}, err
	}

	var categoryResponse domain.Category
	err = p.DB.Raw(`
	SELECT
		p.id,
		p.category_name
		FROM
			"category" p
		WHERE
			p.category_name = ?
			`, b).Scan(&categoryResponse).Error

	if err != nil {
		return domain.Category{}, err
	}

	return categoryResponse, nil

}

func (p *categoryRepository) CheckCategory(current string) (bool, error) {
	var i int
	err := p.DB.Raw("SELECT COUNT(*) FROM \"category\" WHERE category_name=?", current).Scan(&i).Error
	if err != nil {
		return false, err
	}

	if i == 0 {
		return false, err
	}

	return true, err
}
func (i *categoryRepository) CategoryExists(categoryID int) (bool, error) {
	fmt.Println("categoryID", categoryID)
	var count int
	if err := i.DB.Raw("SELECT COUNT(*) FROM \"category\" WHERE id = ?", categoryID).Scan(&count).Error; err != nil {
		return false, err
	}

	return count > 0, nil
}

func (p *categoryRepository) UpdateCategory(current, new string) (domain.Category, error) {

	if p.DB == nil {
		return domain.Category{}, errors.New("database connection is nil")
	}

	if err := p.DB.Exec("UPDATE \"category\" SET category_name = $1 WHERE category_name = $2", new, current).Error; err != nil {
		return domain.Category{}, err
	}

	var newcat domain.Category
	if err := p.DB.First(&newcat, "category_name = ?", new).Error; err != nil {
		return domain.Category{}, err
	}

	return newcat, nil
}

func (c *categoryRepository) DeleteCategory(categoryID string) error {
	id, err := strconv.Atoi(categoryID)
	if err != nil {
		return errors.New("converting into integer not happened")
	}

	result := c.DB.Exec("DELETE FROM \"category\" WHERE id = ?", id)

	if result.RowsAffected < 1 {
		return errors.New("no records with that ID exist")
	}

	return nil
}

func (c *categoryRepository) GetCategory() ([]domain.Category, error) {
	var model []domain.Category
	err := c.DB.Raw("SELECT * FROM \"category\"").Scan(&model).Error 
	if err != nil {
		return []domain.Category{}, err
	}

	return model, nil
}
