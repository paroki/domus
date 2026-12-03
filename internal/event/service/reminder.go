package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/ent/event"
	"github.com/paroki/domus/internal/org"
)

const (
	notifKindEventCreated               = "event_created"
	notifKindEventUpdated               = "event_updated"
	notifKindEventCancelled             = "event_cancelled"
	notifKindEventReminder              = "event_reminder"
	notifKindEventWhatsAppGroupReminder = "event_whatsapp_group_reminder"

	orgReminderLookahead = 15 * time.Hour

	quietStartHour = 22
	quietEndHour   = 6
)

func (s *Service) notifyEventCreated(ctx context.Context, creatorID uuid.UUID, created *ent.Event) {
	if s.notifier == nil || created == nil || created.OrgID == nil {
		return
	}
	memberIDs, err := s.repo.ListActiveOrgMemberUserIDs(ctx, *created.OrgID)
	if err != nil {
		return
	}
	recipients := make([]uuid.UUID, 0, len(memberIDs))
	for _, uid := range memberIDs {
		if uid != creatorID {
			recipients = append(recipients, uid)
		}
	}
	if len(recipients) == 0 {
		return
	}
	body := "Kegiatan organisasi baru telah dijadwalkan."
	if created.SeriesCount != nil && *created.SeriesCount > 1 && created.RecurrenceFreq != nil {
		freqLabel := string(*created.RecurrenceFreq)
		switch *created.RecurrenceFreq {
		case event.RecurrenceFreqDaily:
			freqLabel = "Harian"
		case event.RecurrenceFreqWeekly:
			freqLabel = "Mingguan"
		case event.RecurrenceFreqMonthly:
			freqLabel = "Bulanan"
		}
		body = fmt.Sprintf("Kegiatan berulang (%s, %d kali) telah dijadwalkan.", freqLabel, *created.SeriesCount)
	}
	_, _ = s.notifier.NotifyUsers(ctx, recipients, &created.ParokiID, notifKindEventCreated, created.ID, "instant", NotificationPayload{
		Title: created.Title,
		Body:  body,
		Icon:  "/logo-192.png",
		Badge: "/logo-192.png",
		Tag:   "event-" + created.ID.String(),
		URL:   "/event/" + created.ID.String(),
	})
}

func isParishMassEvent(ev *ent.Event) bool {
	return ev != nil && ev.OrgID == nil && ev.Jenis != nil && *ev.Jenis == "misa"
}

func eventNotificationURL(ev *ent.Event) string {
	if isParishMassEvent(ev) {
		return "/liturgi/" + ev.ID.String()
	}
	return "/event/" + ev.ID.String()
}

func (s *Service) resolveEventNotificationTarget(ctx context.Context, ev *ent.Event) ([]uuid.UUID, string, error) {
	recipients, err := s.resolveEventRecipients(ctx, ev.ID)
	if err != nil {
		return nil, "", err
	}
	targetURL := eventNotificationURL(ev)
	if !isParishMassEvent(ev) || s.liturgiRecipients == nil {
		return recipients, targetURL, nil
	}
	petugasIDs, err := s.liturgiRecipients(ctx, ev.ID)
	if err != nil {
		return nil, "", err
	}
	seen := make(map[uuid.UUID]struct{}, len(recipients)+len(petugasIDs))
	for _, uid := range recipients {
		seen[uid] = struct{}{}
	}
	for _, uid := range petugasIDs {
		if _, ok := seen[uid]; !ok {
			seen[uid] = struct{}{}
			recipients = append(recipients, uid)
		}
	}
	return recipients, targetURL, nil
}

func (s *Service) notifyEventUpdated(ctx context.Context, existing, updated *ent.Event) {
	if s.notifier == nil || existing == nil || updated == nil {
		return
	}
	if existing.Status != event.StatusScheduled || updated.Status != event.StatusScheduled || updated.StartAt.Equal(existing.StartAt) {
		return
	}
	recipients, targetURL, err := s.resolveEventNotificationTarget(ctx, updated)
	if err != nil || len(recipients) == 0 {
		return
	}
	window := "instant:" + strconv.FormatInt(updated.UpdatedAt.Unix(), 10)
	_, _ = s.notifier.NotifyUsers(ctx, recipients, &updated.ParokiID, notifKindEventUpdated, updated.ID, window, NotificationPayload{
		Title: updated.Title,
		Body:  "Jadwal kegiatan telah diperbarui.",
		Icon:  "/logo-192.png",
		Badge: "/logo-192.png",
		Tag:   "event-" + updated.ID.String(),
		URL:   targetURL,
	})
}

func (s *Service) notifyEventCancelled(ctx context.Context, existing, updated *ent.Event) {
	if s.notifier == nil || existing == nil || updated == nil {
		return
	}
	if existing.Status == event.StatusCancelled || updated.Status != event.StatusCancelled {
		return
	}
	recipients, targetURL, err := s.resolveEventNotificationTarget(ctx, updated)
	if err != nil || len(recipients) == 0 {
		return
	}
	_, _ = s.notifier.NotifyUsers(ctx, recipients, &updated.ParokiID, notifKindEventCancelled, updated.ID, "instant", NotificationPayload{
		Title: updated.Title,
		Body:  "Kegiatan ini telah dibatalkan.",
		Icon:  "/logo-192.png",
		Badge: "/logo-192.png",
		Tag:   "event-" + updated.ID.String(),
		URL:   targetURL,
	})
}

func (s *Service) resolveEventRecipients(ctx context.Context, eventID uuid.UUID) ([]uuid.UUID, error) {
	attendeeIDs, err := s.repo.ListAttendeeUserIDsForEvent(ctx, eventID)
	if err != nil {
		return nil, err
	}

	seen := make(map[uuid.UUID]struct{}, len(attendeeIDs))
	recipients := make([]uuid.UUID, 0, len(attendeeIDs))

	for _, uid := range attendeeIDs {
		if uid == uuid.Nil {
			continue
		}
		if _, ok := seen[uid]; !ok {
			seen[uid] = struct{}{}
			recipients = append(recipients, uid)
		}
	}
	return recipients, nil
}

func (s *Service) shouldRunOrgCleanup(now time.Time) bool {
	s.lastOrgCleanupMu.Lock()
	defer s.lastOrgCleanupMu.Unlock()
	if !s.lastOrgCleanup.IsZero() && now.Sub(s.lastOrgCleanup) < time.Hour {
		return false
	}
	s.lastOrgCleanup = now
	return true
}

func formatOrgEventReminderMessage(ev *ent.Event, loc *time.Location, publicURL string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "📅 *Pengingat Kegiatan: %s*\n", ev.Title)
	fmt.Fprintf(&b, "Waktu: %s", ev.StartAt.In(loc).Format("Mon, 02 Jan 2006 15:04 MST"))
	if ev.Location != nil {
		if locStr := strings.TrimSpace(*ev.Location); locStr != "" {
			fmt.Fprintf(&b, "\nLokasi: %s", locStr)
		}
	}
	if base := strings.TrimRight(strings.TrimSpace(publicURL), "/"); base != "" {
		fmt.Fprintf(&b, "\nRSVP: %s/event/%s", base, ev.ID.String())
	}
	return b.String()
}

func paceOrgGroupSend(ctx context.Context, delay time.Duration) error {
	if delay <= 0 {
		return nil
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// RunReminderTick dispatches due h-24h and h-1h event reminders respecting user quiet hours (22:00-06:00)
// and organization WhatsApp group reminders within the 15-hour lookahead window.
func (s *Service) RunReminderTick(ctx context.Context, now time.Time) error {
	if s.notifier == nil && s.orgs == nil {
		return nil
	}
	now = now.UTC()
	if s.notifier != nil {
		_, _ = s.notifier.CleanupExpiredNotificationLogs(ctx, now.Add(-7*24*time.Hour))
	}
	if s.orgs != nil && s.shouldRunOrgCleanup(now) {
		if _, err := s.orgs.CleanupExpiredOrgNotificationLogs(ctx, now.Add(-7*24*time.Hour)); err != nil {
			slog.WarnContext(ctx, "cleanup expired org notification logs failed", "error", err)
		}
	}

	events, err := s.repo.ListScheduledEventsBetween(ctx, now, now.Add(36*time.Hour))
	if err != nil {
		return err
	}
	fallbackLoc, _ := time.LoadLocation(DefaultParokiTimezone)
	orgCutoff := now.Add(orgReminderLookahead)
	parokiLocs := make(map[uuid.UUID]*time.Location)
	sentOrgCount := 0

	var errs []error
	for _, ev := range events {
		if s.notifier != nil {
			recipients, err := s.resolveEventRecipients(ctx, ev.ID)
			if err != nil {
				errs = append(errs, fmt.Errorf("event %s recipients: %w", ev.ID, err))
			} else if len(recipients) > 0 {
				tzMap, err := s.notifier.ResolveUserTimezones(ctx, recipients)
				if err != nil {
					errs = append(errs, fmt.Errorf("event %s timezones: %w", ev.ID, err))
				} else {
					targetURL := eventNotificationURL(ev)
					for _, uid := range recipients {
						loc := fallbackLoc
						if tz := strings.TrimSpace(tzMap[uid]); tz != "" {
							if parsed, lErr := time.LoadLocation(tz); lErr == nil {
								loc = parsed
							}
						}
						localNow := now.In(loc)
						if localNow.Hour() >= quietStartHour || localNow.Hour() < quietEndHour {
							continue
						}

						// h-24h window with quiet-hour shift earlier to 20:00 local.
						ideal24 := ev.StartAt.Add(-24 * time.Hour)
						local24 := ideal24.In(loc)
						effective24 := ideal24
						if local24.Hour() >= quietStartHour {
							y, m, d := local24.Date()
							effective24 = time.Date(y, m, d, 20, 0, 0, 0, loc)
						} else if local24.Hour() < quietEndHour {
							prev := local24.AddDate(0, 0, -1)
							y, m, d := prev.Date()
							effective24 = time.Date(y, m, d, 20, 0, 0, 0, loc)
						}
						if !now.Before(effective24) && now.Before(ev.StartAt.Add(-2*time.Hour)) {
							_, _ = s.notifier.NotifyUser(ctx, uid, &ev.ParokiID, notifKindEventReminder, ev.ID, "h-24h", NotificationPayload{
								Title: "Pengingat Kegiatan: " + ev.Title,
								Body:  fmt.Sprintf("Dimulai dalam 24 jam (%s).", ev.StartAt.In(loc).Format("15:04 MST")),
								Icon:  "/logo-192.png",
								Badge: "/logo-192.png",
								Tag:   "event-reminder-" + ev.ID.String(),
								URL:   targetURL,
							})
						}

						// h-1h window (held until 06:00 local if quiet hours, already gated above).
						ideal1 := ev.StartAt.Add(-1 * time.Hour)
						if !now.Before(ideal1) && now.Before(ev.StartAt) {
							_, _ = s.notifier.NotifyUser(ctx, uid, &ev.ParokiID, notifKindEventReminder, ev.ID, "h-1h", NotificationPayload{
								Title: "Segera Dimulai: " + ev.Title,
								Body:  fmt.Sprintf("Dimulai pukul %s.", ev.StartAt.In(loc).Format("15:04 MST")),
								Icon:  "/logo-192.png",
								Badge: "/logo-192.png",
								Tag:   "event-reminder-" + ev.ID.String(),
								URL:   targetURL,
							})
						}
					}
				}
			}
		}

		if s.orgs == nil || ev.OrgID == nil || *ev.OrgID == uuid.Nil {
			continue
		}
		if !ev.StartAt.After(now) || ev.StartAt.After(orgCutoff) {
			continue
		}
		loc, ok := parokiLocs[ev.ParokiID]
		if !ok {
			loc = s.ResolveParokiLocation(ctx, ev.ParokiID)
			parokiLocs[ev.ParokiID] = loc
		}
		windows := org.EvalWhatsAppReminderWindows(ev.StartAt, now, loc)
		if len(windows) == 0 {
			continue
		}
		msg := formatOrgEventReminderMessage(ev, loc, s.publicURL)
		for _, window := range windows {
			if sentOrgCount > 0 {
				if pErr := paceOrgGroupSend(ctx, s.orgSendDelay); pErr != nil {
					errs = append(errs, pErr)
					return errors.Join(errs...)
				}
			}
			sent, wErr := s.orgs.NotifyWhatsAppGroup(ctx, *ev.OrgID, notifKindEventWhatsAppGroupReminder, ev.ID, ev.StartAt, window, msg)
			if wErr != nil {
				slog.WarnContext(ctx, "event org whatsapp reminder failed", "event_id", ev.ID, "org_id", *ev.OrgID, "window", window, "error", wErr)
				continue
			}
			if sent {
				sentOrgCount++
			}
		}
	}
	return errors.Join(errs...)
}

// StartReminderScheduler launches a background ticker invoking RunReminderTick until ctx is cancelled.
func (s *Service) StartReminderScheduler(ctx context.Context, interval time.Duration, logger *slog.Logger) {
	if interval <= 0 {
		interval = time.Minute
	}
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case tickAt := <-ticker.C:
				if err := s.RunReminderTick(ctx, tickAt); err != nil && logger != nil {
					logger.WarnContext(ctx, "event reminder tick failed", "error", err)
				}
			}
		}
	}()
}
