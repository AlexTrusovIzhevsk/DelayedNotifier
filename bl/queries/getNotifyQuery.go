package queries

import (
	"DelayedNotifier/common"
	"DelayedNotifier/dal"
	"time"
)

type GetNotifyQuery struct {
	Id int
}

type GetNotifyResult struct {
	Id                   int
	SendDate             time.Time
	Text                 string
	MethodSendingMessage common.MethodSendingMessage
	IsSend               bool
}

type GetNotifyHandler struct {
	notifyRepository dal.NotifyRepository
}

func NewGetNotifyHandler() *GetNotifyHandler {
	return &GetNotifyHandler{
		notifyRepository: dal.GetNotifyRepository(),
	}
}

func (h *GetNotifyHandler) GetNotifyDate(command GetNotifyQuery) (*GetNotifyResult, error) {
	notify, err := h.notifyRepository.GetNotifyById(command.Id)
	if err != nil {
		return nil, err
	}
	result := GetNotifyResult{
		Id:                   notify.Id,
		Text:                 notify.Text,
		SendDate:             notify.SendTime,
		MethodSendingMessage: notify.MethodSendingMessage,
		IsSend:               notify.IsSend,
	}
	return &result, nil
}
