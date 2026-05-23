package mapper

import (
	"go-master-core/internal/modules/master/dto"
	"go-master-core/internal/modules/master/model"
)

type CategoryMapper struct{}

func (m *CategoryMapper) ToEntity(req dto.CategoryCreateReq) *model.Category {
	return &model.Category{Name: req.Name, Code: req.Code}
}

func (m *CategoryMapper) ToUpdate(req dto.CategoryUpdateReq, entity *model.Category) *model.Category {
	entity.Name = req.Name
	entity.Code = req.Code
	return entity
}

func (m *CategoryMapper) ToResponse(entity *model.Category) *dto.CategoryRes {
	return &dto.CategoryRes{ID: entity.ID, Name: entity.Name, Code: entity.Code}
}
