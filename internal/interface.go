package repository

import "example/solid/internal/repository/model"

//объявление интерфейса RepositoryWriter принимающего
// в качестве аргумента нашу структуру заказа
type RepositoryWriter interface {
	Write(order *model.Order) error
}
