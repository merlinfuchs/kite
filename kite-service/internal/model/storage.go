package model

import (
	"time"

	"gopkg.in/guregu/null.v4"
)

type MessageStorageStat struct {
	InstanceCount  int64
	InstancesBytes int64
	LastUsedAt     null.Time
}

type VariableStorageStat struct {
	ValueCount    int64
	ValuesBytes   int64
	LastUpdatedAt null.Time
}

type AppStorageUsageStats struct {
	CommandLastRunAt       map[string]time.Time
	EventListenerLastRunAt map[string]time.Time
	MessageStats           map[string]MessageStorageStat
	VariableStats          map[string]VariableStorageStat
}
