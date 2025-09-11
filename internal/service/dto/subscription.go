package dto

type CreateSubscriptionRequest struct {
	ServiceName string  `json:"service_name" validate:"required,min=1,max=255" example:"Yandex Plus"`
	Price       int     `json:"price" validate:"required,gte=0" example:"400"`
	UserID      string  `json:"user_id" validate:"required,uuid" example:"60601fee-2bf1-4721-ae6f-7636e79a0cba"`
	StartDate   string  `json:"start_date" validate:"required" example:"01-2024"`
	EndDate     *string `json:"end_date,omitempty" example:"12-2024"`
}

type UpdateSubscriptionRequest struct {
	ServiceName *string `json:"service_name,omitempty" validate:"omitempty,min=1,max=255" example:"Yandex Music"`
	Price       *int    `json:"price,omitempty" validate:"omitempty,gte=0" example:"500"`
	UserID      *string `json:"user_id,omitempty" validate:"omitempty,uuid" example:"60601fee-2bf1-4721-ae6f-7636e79a0cba"`
	StartDate   *string `json:"start_date,omitempty" example:"02-2024"`
	EndDate     *string `json:"end_date,omitempty" example:"01-2025"`
}

type ListSubscriptionsRequest struct {
	UserID      string `query:"user_id" validate:"omitempty,uuid" example:"60601fee-2bf1-4721-ae6f-7636e79a0cba"`
	ServiceName string `query:"service_name" validate:"omitempty,max=255" example:"Spotify"`
	Limit       int    `query:"limit" validate:"omitempty,min=1,max=100" example:"10"`
	Offset      int    `query:"offset" validate:"omitempty,min=0" example:"0"`
}

type SummaryRequest struct {
	Start       string `form:"start" validate:"required" example:"01-2024"`
	End         string `form:"end" validate:"required" example:"12-2024"`
	UserID      string `form:"user_id" validate:"omitempty,uuid" example:"60601fee-2bf1-4721-ae6f-7636e79a0cba"`
	ServiceName string `form:"service_name" validate:"omitempty,max=255" example:"Netflix"`
}
