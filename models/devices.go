package models

import (
	"ffsyncclient/consts"
	"time"
)

type Device struct {
	ID                string
	Name              string
	Type              string
	IsCurrentDevice   bool
	LastAccess        *time.Time
	AvailableCommands map[string]string
}

func (d Device) CanReceiveTabs() bool {
	return d.AvailableCommands[consts.DeviceCommandSendTab] != ""
}
