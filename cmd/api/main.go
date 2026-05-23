package main

import (
	"fmt"
	"go-master-core/internal/modules/master/dto"
	"go-master-core/internal/modules/master/mapper"
	"go-master-core/internal/modules/master/repository"
	"go-master-core/internal/modules/master/service"
)

func main() {
	// Normally this would be a real GORM DB connection
	repo := &repository.CategoryRepository{}
	svc := &service.CategoryService{
		Repo:   repo,
		Mapper: &mapper.CategoryMapper{},
	}

	// Demonstrate Override FindAll
	fmt.Println("Wired: Repository FindAll")
	_, _ = svc.Repo.FindAll()

	// Demonstrate Override Update
	fmt.Println("Wired: Service Update")
	_, _ = svc.Update(1, dto.CategoryUpdateReq{Name: "Test", Code: "RESERVED"})
}
