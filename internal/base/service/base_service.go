package service

import (
	"go-master-core/internal/base/repository"
)

type Mapper[T any, CreateReq any, UpdateReq any, Res any] interface {
	ToEntity(req CreateReq) *T
	ToUpdate(req UpdateReq, entity *T) *T
	ToResponse(entity *T) *Res
}

type BaseService[T any, CreateReq any, UpdateReq any, Res any] struct {
	Repo   *repository.BaseRepository[T]
	Mapper Mapper[T, CreateReq, UpdateReq, Res]
}

func (s *BaseService[T, CR, UR, R]) Create(req CR) (*R, error) {
	entity := s.Mapper.ToEntity(req)
	err := s.Repo.Create(entity)
	if err != nil {
		return nil, err
	}
	return s.Mapper.ToResponse(entity), nil
}

func (s *BaseService[T, CR, UR, R]) GetByID(id uint32) (*R, error) {
	entity, err := s.Repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	return s.Mapper.ToResponse(entity), nil
}
