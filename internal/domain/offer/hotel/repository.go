package hotel

import "context"

// Repository хранит позиции отелей в пределах их оффера.
type Repository interface {
	FindByOfferID(ctx context.Context, offerID int) ([]Hotel, error)
	Insert(ctx context.Context, h Hotel) error
	Update(ctx context.Context, h Hotel) error
	Delete(ctx context.Context, offerID int, ids []int) error
}
