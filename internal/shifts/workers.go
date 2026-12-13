package shifts

import (
	"context"
	"log/slog"
	"time"

	"github.com/bypara/PickMe2/internal/rpc"
	"github.com/bypara/PickMe2/internal/service"
)

func syncOne(ctx context.Context, a *service.App, s rpc.Data) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	reason := service.Text(s, "reason")
	if reason == "" {
		reason = service.Text(s, "status")
	}
	_, err := a.Peers.Call(ctx, "balance", "RecordShiftResult", service.Text(s, "id"), rpc.Data{
		"user_id": s["user_id"], "delta": service.Number(s, "worked_minutes") - service.Number(s, "planned_minutes"),
		"revision": s["revision"], "reason": reason,
	}, nil)
	if err != nil {
		return
	}
	if markSynced(ctx, a.DB, s) {
		s["balance_sync_status"] = "synced"
	}
}

func syncShifts(ctx context.Context, a *service.App) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for ctx.Err() == nil {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		items, err := pendingShifts(ctx, a.DB)
		if err != nil {
			continue
		}
		for _, s := range items {
			syncOne(ctx, a, s)
		}
	}
}

func reviewShifts(ctx context.Context, a *service.App) {
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()
	for ctx.Err() == nil {
		if err := review(ctx, a); err != nil && ctx.Err() == nil {
			slog.Warn("не удалось обновить статусы смен")
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func review(ctx context.Context, a *service.App) error {
	updates, err := dueShifts(ctx, a.DB)
	if err != nil {
		return err
	}
	for _, u := range updates {
		message := reviewMessage(service.Text(u, "action"))
		if err = applyReview(ctx, a.DB, u, shiftEvent(service.Text(u, "user_id"), message)); err != nil {
			return err
		}
	}
	return nil
}

func reviewMessage(action string) string {
	switch action {
	case "missed":
		return "Смена пропущена. Плановые минуты учтены как недоработка."
	case "needs_review":
		return "Нет отметки ухода. Обратитесь к администратору."
	default:
		return "В течение часа начнётся ваша смена."
	}
}
