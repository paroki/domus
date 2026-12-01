import assert from "node:assert/strict";
import { Then, When } from "@cucumber/cucumber";
import { loginAsSuperAdmin } from "../../support/auth";
import type { DomusWorld } from "../../support/world";

const klerusIds = new WeakMap<DomusWorld, Map<string, string>>();

function getKlerusMap(world: DomusWorld): Map<string, string> {
  let map = klerusIds.get(world);
  if (!map) {
    map = new Map();
    klerusIds.set(world, map);
  }
  return map;
}

When(
  "I sign in as super admin on the active paroki",
  async function (this: DomusWorld) {
    assert.ok(this.activeParokiId, "activeParokiId must be set");
    const session = await loginAsSuperAdmin();
    this.client.setToken(session.rawToken);
    this.client.setParokiId(this.activeParokiId);
    const res = await this.client.patch("/me/session", {
      activeParokiId: this.activeParokiId,
    });
    assert.equal(res.status, 204);
    await this.context.clearCookies();
    await this.context.addCookies(session.cookies);
  },
);

Then(
  "I see the Klerus directory with active parish scope",
  async function (this: DomusWorld) {
    await this.pages.klerus.expectDirectoryLoaded();
    await this.pages.klerus.expectScopeChipActive("Paroki Ini");
  },
);

When(
  "I register klerus {string} as {string} {string} with initial paroki assignment {string} starting {string}",
  async function (
    this: DomusWorld,
    nama: string,
    tahbisan: string,
    jenis: string,
    jabatan: string,
    tanggalMulai: string,
  ) {
    assert.ok(this.activeParokiId, "activeParokiId must be set");
    const id = await this.pages.klerus.createKlerusWithInitialParokiAssignment({
      nama,
      tahbisan,
      jenis,
      parokiId: this.activeParokiId,
      jabatan,
      tanggalMulai,
    });
    getKlerusMap(this).set(nama, id);
  },
);

Then(
  "I see klerus detail titled {string}",
  async function (this: DomusWorld, namaTampilan: string) {
    await this.pages.klerus.expectDetailTitle(namaTampilan);
  },
);

Then(
  "I see penugasan {string} with badge {string}",
  async function (this: DomusWorld, jabatanLabel: string, badgeLabel: string) {
    await this.pages.klerus.expectPenugasanBadge(
      jabatanLabel,
      badgeLabel as "Aktif" | "Riwayat",
    );
  },
);

When(
  "I open klerus detail for {string}",
  async function (this: DomusWorld, nama: string) {
    const id = getKlerusMap(this).get(nama);
    assert.ok(id, `No recorded klerusId for "${nama}"`);
    await this.pages.klerus.goto(`/klerus/${id}`);
  },
);

When(
  "I add paroki assignment {string} starting {string} on the open klerus",
  async function (this: DomusWorld, jabatan: string, tanggalMulai: string) {
    assert.ok(this.activeParokiId, "activeParokiId must be set");
    await this.pages.klerus.openAddPenugasan();
    await this.pages.klerus.submitPenugasan({
      parokiId: this.activeParokiId,
      jabatan,
      tanggalMulai,
    });
  },
);

Then(
  "the active paroki pastor display name is {string}",
  async function (this: DomusWorld, expectedPastor: string) {
    assert.ok(this.activeParokiId, "activeParokiId must be set");
    const res = await this.client.get<{ data?: { pastor?: string } }>(
      `/ref/paroki/${this.activeParokiId}`,
    );
    assert.equal(res.status, 200);
    assert.equal(res.data?.data?.pastor, expectedPastor);
  },
);

Then(
  "I see klerus {string} in the parish directory",
  async function (this: DomusWorld, namaTampilan: string) {
    await this.pages.klerus.expectDirectoryLoaded();
    await this.pages.klerus.expectKlerusInDirectory(namaTampilan);
  },
);
