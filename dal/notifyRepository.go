package dal

type NotifyRepository interface {
	CreateNotify(notify *NotifyEntity) error
	GetNotifyById(id int) (*NotifyEntity, error)
	DeleteNotify(id int) error
	SendNotify(bytes []byte) error
}

func GetNotifyRepository() NotifyRepository {
	return GetPgNotifyRepository()
}
