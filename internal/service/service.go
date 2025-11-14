package service

import (
	repository "example/solid/internal"
	"example/solid/notifyer"
)

// структура в качестве своих полей принимает интерфейсы
// а не конкретные типы
type OrderService struct {
	Repo   repository.RepositoryWriter
	Notify notifyer.Notifier
}

func New(repo repository.RepositoryWriter, notify notifyer.Notifier) *OrderService {
	return &OrderService{Repo: repo, Notify: notify}
}
