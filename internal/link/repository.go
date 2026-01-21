package link

import (
	"server/pkg/db"

	"gorm.io/gorm/clause"
)

type LinkRepositoryDeps struct {
	Database *db.Db
}
type LinkRepository struct {
	Database *db.Db
}

func NewLinkRepository(database *db.Db) *LinkRepository {
	return &LinkRepository{
		Database: database,
	}
}

func (repository *LinkRepository) Create(link *Link) (*Link, error) {
	result := repository.Database.DB.Create(link)

	if result.Error != nil {
		return nil, result.Error
	}
	return link, nil
}

func (repository *LinkRepository) GetByHash(hash string) (*Link, error) {
	link := &Link{}
	result := repository.Database.DB.Where("hash = ?", hash).First(&link)
	if result.Error != nil {
		return nil, result.Error
	}
	return link, nil
}
func (repository *LinkRepository) GetById(id uint) (*Link, error) {
	link := &Link{}
	result := repository.Database.DB.Where("ID = ?", id).First(&link)
	if result.Error != nil {
		return nil, result.Error
	}
	return link, nil
}

func (repository *LinkRepository) Delete(id uint) error {
	result := repository.Database.DB.Delete(&Link{}, id)
	if result.Error != nil {
		return result.Error
	}
	return nil
}

func (repository *LinkRepository) Update(link *Link) (*Link, error) {
	result := repository.Database.DB.Clauses(clause.Returning{}).Updates(&link)
	if result.Error != nil {
		return nil, result.Error
	}
	return link, nil
}
