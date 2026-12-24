package httpapi

import (
	"finbot/internal/adapter/clock"
	"finbot/internal/adapter/rediscache"
	"finbot/internal/service"
)

var (
	_ Service  = (*service.Service)(nil)
	_ Cache    = (*rediscache.Cache)(nil)
	_ Clock    = clock.Real{}
	_ Notifier = (*BotNotifier)(nil)
)
