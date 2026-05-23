package service

import (
	"errors"
	"fmt"
	"go-master-core/internal/base/service"
	"go-master-core/internal/modules/master/dto"
	"go-master-core/internal/modules/master/model"
	"go-master-core/internal/modules/master/repository"
)

type CategoryService struct {
	service.BaseService[model.Category, dto.CategoryCreateReq, dto.CategoryUpdateReq, dto.CategoryRes]
	Repo *repository.CategoryRepository
}

func (s *CategoryService) Update(id uint32, req dto.CategoryUpdateReq) (*dto.CategoryRes, error) {
	fmt.Println("Custom Update with Business Logic Validation")
	if req.Code == "RESERVED" {
		return nil, errors.New("cannot update if category code is reserved")
	}

	entity, err := s.Repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	s.Mapper.ToUpdate(req, entity)
	err = s.Repo.Update(entity)
	if err != nil {
		return nil, err
	}
	return s.Mapper.ToResponse(entity), nil
}
