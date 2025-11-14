package notifyer

import (
	"example/solid/internal/repository/model"
	"fmt"
)

// структура для отправки уведомлений по E-Mail
type SMSSender struct {
}

// и метод отпраки уведомления для нее
func (s *SMSSender) Send(order *model.Order) error {
	fmt.Printf("Уведомление отправлено клиенту %s по SMS\n", order.Customer)
	return nil
}
