package commands

import (
	"DelayedNotifier/dal"
	"strconv"
)

type DeleteNotifyCommand struct {
	Id int
}

type DeleteNotifyHandler struct {
	notifyRepository dal.NotifyRepository
}

func NewDeleteNotifyHandler() *DeleteNotifyHandler {
	return &DeleteNotifyHandler{
		notifyRepository: dal.GetNotifyRepository(),
	}
}

func (h *DeleteNotifyHandler) DeleteNotify(command DeleteNotifyCommand) (string, error) {
	err := h.notifyRepository.DeleteNotify(command.Id)
	if err != nil {
		return "", err
	}
	return strconv.Itoa(command.Id), nil
}
