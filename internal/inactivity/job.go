package inactivity

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"finbot/internal/domain"
	"finbot/internal/text"
)

const inactivityWarnParts = 4

type Users interface {
	ListDue(ctx context.Context, warnBefore time.Time) ([]domain.User, error)
	MarkWarned(ctx context.Context, userID domain.UserID, at time.Time) error
	DeleteInactive(ctx context.Context, userID domain.UserID, warnedBefore time.Time) (bool, error)
}

type Cache interface {
	Delete(ctx context.Context, key string) error
}

type Notifier interface {
	Notify(ctx context.Context, userID domain.UserID, message string) error
}

type Clock interface {
	Now() time.Time
}

type Job struct {
	users  Users
	cache  Cache
	notify Notifier
	clock  Clock
	ttl    time.Duration
}

func New(users Users, cache Cache, notify Notifier, clock Clock, ttl time.Duration) *Job {
	return &Job{users: users, cache: cache, notify: notify, clock: clock, ttl: ttl}
}

func (j *Job) Start(ctx context.Context, every time.Duration) {
	j.runOnce(ctx)
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			j.runOnce(ctx)
		}
	}
}

func (j *Job) runOnce(ctx context.Context) {
	if err := j.Purge(ctx); err != nil {
		slog.Error("inactivity purge", slog.Any("err", err))
	}
}

func (j *Job) Purge(ctx context.Context) error {
	now := j.clock.Now().UTC()
	warnBefore := now.Add(-(j.ttl - j.ttl/inactivityWarnParts))
	warnedBefore := now.Add(-j.ttl / inactivityWarnParts)

	due, err := j.users.ListDue(ctx, warnBefore)
	if err != nil {
		return fmt.Errorf("list due users: %w", err)
	}

	for _, user := range due {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("inactivity purge: %w", err)
		}
		if user.CurrentlyPaying() {
			continue
		}
		if warnedThisPeriod(user) {
			if user.InactivityWarnedAt.After(warnedBefore) {
				continue
			}
			if err := j.deleteUser(ctx, user.TelegramID, warnedBefore); err != nil {
				slog.Error("inactivity delete", slog.Int64("user", int64(user.TelegramID)), slog.Any("err", err))
			}
			continue
		}
		if err := j.warnUser(ctx, user, now); err != nil {
			slog.Error("inactivity warn", slog.Int64("user", int64(user.TelegramID)), slog.Any("err", err))
		}
	}
	return nil
}

func (j *Job) warnUser(ctx context.Context, user domain.User, now time.Time) error {
	msg := text.For(user.Locale).InactivityWarning
	if err := j.notify.Notify(ctx, user.TelegramID, msg); err != nil {
		return fmt.Errorf("notify: %w", err)
	}
	if err := j.users.MarkWarned(ctx, user.TelegramID, now); err != nil {
		return fmt.Errorf("mark warned: %w", err)
	}
	return nil
}

func (j *Job) deleteUser(ctx context.Context, userID domain.UserID, warnedBefore time.Time) error {
	deleted, err := j.users.DeleteInactive(ctx, userID, warnedBefore)
	if err != nil {
		return fmt.Errorf("delete inactive: %w", err)
	}
	if !deleted {
		return nil
	}
	if err := j.cache.Delete(ctx, sessionKey(userID)); err != nil {
		return fmt.Errorf("delete cache: %w", err)
	}
	return nil
}

func warnedThisPeriod(user domain.User) bool {
	if user.InactivityWarnedAt == nil {
		return false
	}
	return !user.InactivityWarnedAt.Before(user.LastActivityAt)
}

func sessionKey(userID domain.UserID) string {
	return fmt.Sprintf("fsm:%d", userID)
}
