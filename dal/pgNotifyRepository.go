package dal

import (
	"DelayedNotifier/broker"
	"DelayedNotifier/common"
	"DelayedNotifier/sender"
	"context"
	"encoding/json"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"log"
	"strconv"
	"time"
)

type IdNotify struct {
	Id int
}

type PgMemoryNotifyRepository struct {
	db *gorm.DB
}

var pgNotifyRepository = PgMemoryNotifyRepository{
	CreateDataBase(),
}

func Migrate(db *gorm.DB) {
	err := db.AutoMigrate(
		&NotifyEntity{},
	)
	if err != nil {
		panic(err)
	}
}

func CreateDataBase() *gorm.DB {
	user := common.GetMastEnv("DN_POSTGRES_USER")
	password := common.GetMastEnv("DN_POSTGRES_PASSWORD")

	dsn := "host=postgres" +
		" port=" + strconv.Itoa(5432) +
		" user=" + user +
		" dbname=postgres" +
		" password=" + password

	log.Println(dsn)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil {
		panic(err)
	}

	Migrate(db)
	return db
}

func GetPgNotifyRepository() NotifyRepository {
	return &pgNotifyRepository
}

func (r *PgMemoryNotifyRepository) CreateNotify(notify *NotifyEntity) error {
	ctx := context.Background()
	err := gorm.G[NotifyEntity](r.db).Create(ctx, notify)
	if err != nil {
		log.Fatal(err)
		return err
	}

	chanel := broker.GetChanel()
	idNotify := IdNotify{
		Id: notify.Id,
	}
	body, err := json.Marshal(idNotify)
	if err != nil {
		log.Fatal(err)
		return err
	}

	duration := notify.SendTime.Sub(time.Now())
	milliseconds := duration.Milliseconds()
	if milliseconds > 0 {
		log.Println("Send in " + strconv.Itoa(int(milliseconds)) + " milliseconds")
	} else {
		milliseconds = 0
		log.Println("Send now")
	}

	message := broker.Message{
		Body:  body,
		Delay: milliseconds,
	}

	chanel <- message

	return nil
}

func (r *PgMemoryNotifyRepository) GetNotifyById(id int) (*NotifyEntity, error) {
	ctx := context.Background()

	notify, err := gorm.G[NotifyEntity](r.db).
		Where("id = ?", id).
		First(ctx)

	if err != nil {
		log.Println(err)
		return nil, err
	}

	return &notify, nil
}

func (r *PgMemoryNotifyRepository) DeleteNotify(id int) error {
	ctx := context.Background()
	_, err := gorm.G[NotifyEntity](r.db).
		Select("id = ?", id).
		Delete(ctx)

	if err != nil {
		log.Println(err)
		return err
	}

	return nil
}

func (r *PgMemoryNotifyRepository) SendNotify(bytes []byte) error {
	var idNotify IdNotify
	err := json.Unmarshal(bytes, &idNotify)
	if err != nil {
		log.Fatal(err)
		return err
	}

	notify, err := r.GetNotifyById(idNotify.Id)
	if err != nil {
		log.Fatal(err)
		return err
	}

	if notify == nil {
		log.Println("Notify not found")
		return nil
	}

	chanel := sender.GetChanel()
	body, err := json.Marshal(notify.Text)
	if err != nil {
		log.Fatal(err)
		return err
	}

	message := sender.Message{
		Body:                 body,
		MethodSendingMessage: notify.MethodSendingMessage,
	}
	chanel <- message
	return nil
}

//func (r *PgMemoryNotifyRepository) GetNotifyByTime(sendTime time.Time) (*[]NotifyEntity, error) {
//	ctx := context.Background()
//
//	timeTimeFormat := sendTime.Format("2006-01-02 15:04:05")
//	log.Println(timeTimeFormat)
//
//	notifies, err := gorm.G[NotifyEntity](r.db).
//		Where("is_send = FALSE AND send_time < '" + timeTimeFormat + "'").
//		Find(ctx)
//
//	if err != nil {
//		log.Fatal(err)
//		return nil, err
//	}
//
//	for _, notify := range notifies {
//		// TODO Пока упрощенная схема, навивное предположение что если получили то отправили
//		notify.IsSend = true
//		r.db.Save(&notify)
//	}
//
//	return &notifies, nil
//}
