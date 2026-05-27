package schemas

type CreateExampleItem struct {
	Title       string  `json:"title"       binding:"required"`
	Value       int     `json:"value"       binding:"required"`
	Code        string  `json:"code"        binding:"required"`
	Description *string `json:"description"`
}

type UpdateExampleItem struct {
	Title       *string `json:"title"`
	Value       *int    `json:"value"`
	Code        *string `json:"code"`
	Description *string `json:"description"`
}
