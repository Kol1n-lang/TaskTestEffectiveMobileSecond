package validators

import (
	"github.com/go-playground/validator/v10"
)

type PostSubscription struct {
	ServiceName string `json:"service_name" validate:"required"`
	Price       int    `json:"price" validate:"required,gt=0"`
	UserID      string `json:"user_id" validate:"required,uuid4"`
	StartDate   string `json:"start_date" validate:"required,datetime=01-2006"`
	EndDate     string `json:"end_date" validate:"omitempty,datetime=01-2006"`
}

type PutSubscription struct {
	ID          string  `json:"id" validate:"required,uuid4"`
	ServiceName *string `json:"service_name"`
	Price       *int    `json:"price" validate:"gt=0"`
	StartDate   *string `json:"start_date"`
	EndDate     *string `json:"end_date"`
}

var validate = validator.New()

func (postSubscription *PostSubscription) Validate() error {
	return validate.Struct(postSubscription)
}

func (putSubscription *PutSubscription) Validate() error {
	return validate.Struct(putSubscription)
}
