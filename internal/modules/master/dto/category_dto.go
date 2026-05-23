package dto

type CategoryCreateReq struct {
	Name string `json:"name"`
	Code string `json:"code"`
}

type CategoryUpdateReq struct {
	Name string `json:"name"`
	Code string `json:"code"`
}

type CategoryRes struct {
	ID   uint32 `json:"id"`
	Name string `json:"name"`
	Code string `json:"code"`
}
