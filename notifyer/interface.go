package notifyer

import "example/solid/internal/repository/model"

//интерфейс для отправки уведомлений
type Notifier interface {
	Send(order *model.Order) error
}
