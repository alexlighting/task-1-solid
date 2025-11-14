package main

import (
	"example/solid/internal/repository/model"
	"example/solid/internal/repository/sqlite"
	"example/solid/internal/service"
	"example/solid/notifyer"
	"log"
)

func main() {
	//создаем репозиторий на базе SQLite
	repo := sqlite.New("orders.db")
	//и сервис уведомлений, при необходимости тип уведомления легко меняется
	//не затрагивая остальную логику работы программы
	// notify := notifyer.SMSSender{}
	notify := notifyer.EmailSender{}

	//создаем сервис обработки запросов из репозитория и сервиса уведомлений
	//они описаны через интерфейсы, так что подсталять параметрами можно любой
	//тип который реализует эти интерфейсы
	orderService := service.New(repo, &notify)
	//создаем новый запрос
	newOrder := model.Order{Customer: "Иван", Products: "apple", Total: 10.5}
	err := orderService.Repo.Write(&newOrder)
	//записываем его в хранилище
	if err != nil {
		log.Fatal(err)
	}
	//добавляем уведомление о новом заказе
	err = orderService.Notify.Send(&newOrder)
	if err != nil {
		log.Println(err)
	}

}
