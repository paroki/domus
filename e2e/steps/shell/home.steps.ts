import assert from "node:assert/strict";
import { Given, Then, When } from "@cucumber/cucumber";
import { TestClient } from "../../support/test-client";
import type { DomusWorld } from "../../support/world";

Then("I see the login page", async function (this: DomusWorld) {
  await this.pages.user.login.expectLoaded();
});

Then(
  "I see the home page with admin launcher menus",
  async function (this: DomusWorld) {
    await this.pages.shell.home.expectRendered();
  },
);

When(
  "I open launcher tile {string}",
  async function (this: DomusWorld, label: string) {
    await this.pages.shell.home.openTile(label);
  },
);

Given(
  "I am assigned as {string} on Mass schedule {string}",
  async function (this: DomusWorld, role: string, title: string) {
    assert.ok(this.parokiAdminToken, "parokiAdminToken must be set");
    assert.ok(this.activeParokiId, "activeParokiId must be set");

    const meRes = await this.client.get<{
      data?: { id?: string; name?: string };
    }>("/me");
    assert.equal(meRes.status, 200);
    const userId = meRes.data?.data?.id;
    const userName = meRes.data?.data?.name ?? "Umat E2E";
    assert.ok(userId, "Current user id must be present");

    const adminClient = new TestClient();
    adminClient.setToken(this.parokiAdminToken);
    adminClient.setParokiId(this.activeParokiId);

    const start = new Date(Date.now() + 24 * 60 * 60 * 1000);
    const end = new Date(start.getTime() + 90 * 60 * 1000);
    const createRes = await adminClient.post<{ data?: { id?: string } }>(
      "/liturgi/jadwal",
      {
        title,
        startAt: start.toISOString(),
        endAt: end.toISOString(),
        location: "Gereja Paroki",
      },
    );
    assert.equal(
      createRes.status,
      201,
      `Expected 201 creating Mass schedule "${title}", got ${createRes.status}`,
    );
    const eventId = createRes.data?.data?.id;
    assert.ok(eventId, "Mass schedule id must be present");

    const petugasRes = await adminClient.post(
      `/liturgi/jadwal/${eventId}/petugas`,
      {
        role,
        userId,
        name: userName,
      },
    );
    assert.equal(
      petugasRes.status,
      201,
      `Expected 201 assigning petugas, got ${petugasRes.status}`,
    );
  },
);

Then(
  "I see liturgical duty {string} in Event Feeds",
  async function (this: DomusWorld, massTitle: string) {
    await this.pages.shell.home.expectLiturgicalDutyVisible(massTitle);
  },
);

When(
  "I confirm liturgical duty {string} in Event Feeds",
  async function (this: DomusWorld, massTitle: string) {
    await this.pages.shell.home.confirmLiturgicalDuty(massTitle);
  },
);

Then(
  "I see liturgical duty {string} status {string} in Event Feeds",
  async function (this: DomusWorld, massTitle: string, statusLabel: string) {
    await this.pages.shell.home.expectLiturgicalDutyStatus(
      massTitle,
      statusLabel,
    );
  },
);

Then(
  "I see upcoming event {string} in Event Feeds",
  async function (this: DomusWorld, title: string) {
    await this.pages.shell.home.expectFeedEventVisible(title);
  },
);

When(
  "I RSVP {string} on upcoming event {string} in Event Feeds",
  async function (this: DomusWorld, choiceLabel: string, eventTitle: string) {
    await this.pages.shell.home.clickFeedRsvp(eventTitle, choiceLabel);
  },
);

Then(
  "I see RSVP {string} selected on upcoming event {string} in Event Feeds",
  async function (this: DomusWorld, choiceLabel: string, eventTitle: string) {
    await this.pages.shell.home.expectFeedRsvpPressed(eventTitle, choiceLabel);
  },
);

When("I open the home Menu tab", async function (this: DomusWorld) {
  await this.pages.shell.home.openMenuTab();
});
