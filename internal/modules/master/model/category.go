package model

import "go-master-core/internal/base/model"

type Category struct {
	model.BaseModel
	Name string `json:"name"`
	Code string `json:"code"`
}
