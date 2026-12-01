import { Then, When } from "@cucumber/cucumber";
import type { DomusWorld } from "../../support/world";

function splitCsv(raw: string): string[] {
  return raw
    .split(",")
    .map((s) => s.trim())
    .filter(Boolean);
}

Then("I see the events page", async function (this: DomusWorld) {
  await this.pages.event.events.expectLoaded();
});

When("I show all events", async function (this: DomusWorld) {
  await this.pages.event.events.toggleMyOrgsOnly(false);
});

When(
  "I submit an event with title {string} start {string} end {string} visibility {string} location {string}",
  async function (
    this: DomusWorld,
    title: string,
    startAt: string,
    endAt: string,
    visibilityLabel: string,
    location: string,
  ) {
    await this.pages.event.events.createEvent({
      title,
      startAt,
      endAt,
      visibilityLabel: visibilityLabel as
        | "Publik Paroki"
        | "Internal Organisasi",
      location,
    });
  },
);

Then(
  "I see event form error {string}",
  async function (this: DomusWorld, message: string) {
    await this.pages.event.events.expectFormError(message);
  },
);

When(
  "I create an event with title {string} start {string} end {string} visibility {string} location {string}",
  async function (
    this: DomusWorld,
    title: string,
    startAt: string,
    endAt: string,
    visibilityLabel: string,
    location: string,
  ) {
    await this.pages.event.events.createEvent({
      title,
      startAt,
      endAt,
      visibilityLabel: visibilityLabel as
        | "Publik Paroki"
        | "Internal Organisasi",
      location,
    });
    await this.pages.event.events.expectCreatedRedirect();
  },
);

Then(
  "I see event card {string} with visibility {string}",
  async function (this: DomusWorld, title: string, visibilityBadge: string) {
    await this.pages.event.events.expectEventCardVisible(title, {
      visibilityBadge,
    });
  },
);

Then(
  "I do not see event card {string}",
  async function (this: DomusWorld, title: string) {
    await this.pages.event.events.expectEventCardNotVisible(title);
  },
);

When(
  "I filter events by visibility {string}",
  async function (this: DomusWorld, label: string) {
    await this.pages.event.events.filterByVisibility(label);
  },
);

When(
  "I search events for {string}",
  async function (this: DomusWorld, query: string) {
    await this.pages.event.events.search(query);
  },
);

When(
  "I open event detail {string}",
  async function (this: DomusWorld, title: string) {
    await this.pages.event.events.openEventDetail(title);
  },
);

Then(
  "I see event detail {string}",
  async function (this: DomusWorld, title: string) {
    await this.pages.event.detail.expectLoaded(title);
  },
);

When(
  "I edit the event to title {string} location {string} visibility {string}",
  async function (
    this: DomusWorld,
    title: string,
    location: string,
    visibilityLabel: string,
  ) {
    await this.pages.event.detail.editEvent({
      title,
      location,
      visibilityLabel: visibilityLabel as
        | "Publik Paroki"
        | "Internal Organisasi",
    });
  },
);

Then(
  "I see event detail location {string}",
  async function (this: DomusWorld, location: string) {
    await this.pages.event.detail.expectLocationVisible(location);
  },
);

Then(
  "I see event badges {string}",
  async function (this: DomusWorld, badges: string) {
    await this.pages.event.detail.expectBadges(splitCsv(badges));
  },
);

When("I cancel the event", async function (this: DomusWorld) {
  await this.pages.event.detail.cancelEvent();
});

Then("I see event RSVP closed message", async function (this: DomusWorld) {
  await this.pages.event.detail.expectRsvpClosed();
});

When("I reschedule the event", async function (this: DomusWorld) {
  await this.pages.event.detail.rescheduleEvent();
});

Then("I see event RSVP open buttons", async function (this: DomusWorld) {
  await this.pages.event.detail.expectRsvpOpen();
});

When(
  "I create a parish-level event with title {string} start {string} end {string} location {string}",
  async function (
    this: DomusWorld,
    title: string,
    startAt: string,
    endAt: string,
    location: string,
  ) {
    await this.pages.event.events.createEvent({
      orgLabel: "Paroki (Tingkat Paroki)",
      title,
      startAt,
      endAt,
      location,
    });
    await this.pages.event.events.expectCreatedRedirect();
  },
);

Then(
  "I see event card {string} with timezone {string}",
  async function (this: DomusWorld, title: string, tzLabel: string) {
    await this.pages.event.events.expectTimeRangeTimezone(title, tzLabel);
  },
);

When(
  "I filter events by organizer {string}",
  async function (this: DomusWorld, label: string) {
    await this.pages.event.events.filterByOrganizer(label);
  },
);

Then(
  "I see event detail timezone {string}",
  async function (this: DomusWorld, tzLabel: string) {
    await this.pages.event.detail.expectTimezoneVisible(tzLabel);
  },
);

When(
  "I create an event with title {string} jenis {string} start {string} end {string} visibility {string} location {string}",
  async function (
    this: DomusWorld,
    title: string,
    jenisLabel: string,
    startAt: string,
    endAt: string,
    visibilityLabel: string,
    location: string,
  ) {
    await this.pages.event.events.createEvent({
      title,
      jenisLabel,
      startAt,
      endAt,
      visibilityLabel: visibilityLabel as
        | "Publik Paroki"
        | "Internal Organisasi",
      location,
    });
    await this.pages.event.events.expectCreatedRedirect();
  },
);

Then(
  "I see event card {string} with jenis {string}",
  async function (this: DomusWorld, title: string, jenisBadge: string) {
    await this.pages.event.events.expectEventCardVisible(title, {
      jenisBadge,
    });
  },
);

When(
  "I filter events by jenis {string}",
  async function (this: DomusWorld, label: string) {
    await this.pages.event.events.filterByJenis(label);
  },
);

When(
  "I edit the event jenis to {string}",
  async function (this: DomusWorld, jenisLabel: string) {
    await this.pages.event.detail.editEvent({ jenisLabel });
  },
);

When("I delete the event", async function (this: DomusWorld) {
  await this.pages.event.detail.deleteEvent();
});

Then("I see event liturgi shortcut button", async function (this: DomusWorld) {
  await this.pages.event.detail.expectLiturgiShortcutVisible();
});

When(
  "I click event liturgi shortcut button",
  async function (this: DomusWorld) {
    await this.pages.event.detail.clickLiturgiShortcut();
  },
);

When(
  "I create a recurring event with title {string} freq {string} count {int} start {string} end {string} visibility {string}",
  async function (
    this: DomusWorld,
    title: string,
    freqLabel: string,
    count: number,
    startAt: string,
    endAt: string,
    visibilityLabel: string,
  ) {
    await this.pages.event.events.createEvent({
      title,
      startAt,
      endAt,
      visibilityLabel: visibilityLabel as
        | "Publik Paroki"
        | "Internal Organisasi",
      recurrence: { freqLabel, interval: 1, count },
    });
    await this.pages.event.events.expectCreatedRedirect();
  },
);

Then(
  "I see {int} event cards for {string}",
  async function (this: DomusWorld, count: number, title: string) {
    await this.pages.event.events.expectEventCardsCount(title, count);
  },
);

Then(
  "I see event card {string} with recurrence badge {string}",
  async function (this: DomusWorld, title: string, badge: string) {
    await this.pages.event.events.expectEventCardWithBadge(title, badge);
  },
);

When(
  "I open event detail {string} with badge {string}",
  async function (this: DomusWorld, title: string, badge: string) {
    await this.pages.event.events.openEventDetailWithBadge(title, badge);
  },
);

When(
  "I edit the event to title {string} with scope {string}",
  async function (this: DomusWorld, title: string, scope: string) {
    await this.pages.event.detail.editEvent({
      title,
      scope: scope as "single" | "future",
    });
  },
);

When(
  "I delete the event with scope {string}",
  async function (this: DomusWorld, scope: string) {
    await this.pages.event.detail.deleteEvent(scope as "single" | "future");
    await this.page.waitForURL(/\/event$/, { timeout: 10_000 });
  },
);

When(
  "I create an event with title {string} start {string} end {string} location {string} locationUrl {string}",
  async function (
    this: DomusWorld,
    title: string,
    startAt: string,
    endAt: string,
    location: string,
    locationUrl: string,
  ) {
    await this.pages.event.events.createEvent({
      title,
      startAt,
      endAt,
      location,
      locationUrl,
    });
    await this.pages.event.events.expectCreatedRedirect();
  },
);

Then(
  "I see event detail location URL {string}",
  async function (this: DomusWorld, url: string) {
    await this.pages.event.detail.expectLocationUrlLink(url);
  },
);

When(
  "I update the event note to {string}",
  async function (this: DomusWorld, note: string) {
    await this.pages.event.detail.editNote(note);
  },
);

Then(
  "I see event detail note {string}",
  async function (this: DomusWorld, note: string) {
    await this.pages.event.detail.expectNoteVisible(note);
  },
);

Then(
  "I can download the event .ics file for {string} with locationUrl {string}",
  async function (this: DomusWorld, title: string, locationUrl: string) {
    await this.pages.event.detail.verifyIcsDownload(title, locationUrl);
  },
);
