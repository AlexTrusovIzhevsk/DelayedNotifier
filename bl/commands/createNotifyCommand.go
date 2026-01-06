package commands

import (
	"DelayedNotifier/bl"
	"DelayedNotifier/common"
	"DelayedNotifier/dal"
	"errors"
	"strconv"
)

type CreateNotifyCommand struct {
	Date                 string
	Text                 string
	MethodSendingMessage common.MethodSendingMessage
}

type CreateNotifyHandler struct {
	notifyRepository dal.NotifyRepository
}

func NewCreateNotifyHandler() *CreateNotifyHandler {
	return &CreateNotifyHandler{
		notifyRepository: dal.GetNotifyRepository(),
	}
}

func (h *CreateNotifyHandler) CreateNotify(command CreateNotifyCommand) (string, error) {
	if command.Text == "" {
		return "", errors.New("text is required")
	}

	time, err := bl.ReadTime(command.Date)
	if err != nil {
		return "", err
	}

	entity := dal.NotifyEntity{
		Id:       0,
		Text:     command.Text,
		SendTime: *time,
	}

	err = h.notifyRepository.CreateNotify(&entity)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(entity.Id), nil
}
