package notifyer

import (
	"example/solid/internal/repository/model"
	"fmt"
)

// структура для отправки уведомлений по E-Mail
type EmailSender struct {
}

// и метод отпраки уведомления для нее
func (s *EmailSender) Send(order *model.Order) error {
	fmt.Printf("Уведомление отправлено клиенту %s по e-mail\n", order.Customer)
	return nil
}
