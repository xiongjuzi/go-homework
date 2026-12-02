package model

type Pagination struct {
	Page  int `form:"page,default=1" binding:"min=1"`
	Limit int `form:"limit,default=10" binding:"min=1,max=100"`
}

type QueryPage struct {
	Pages int `json:"pages" binding:"required"`
	Size  int `json:"size" binding:"required"`
}

type PageResult struct {
	Data  interface{} `json:"data"`
	Page  int         `json:"page"`
	Size  int         `json:"size"`
	Total int64       `json:"total"`
}
