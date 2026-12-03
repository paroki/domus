import assert from "node:assert/strict";
import test from "node:test";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { renderToString } from "react-dom/server";

import "~/shared/i18n";
import { ORG_ERRORS } from "../api/errors";
import type { OrganizationResponse } from "../api/types";
import {
  countUnicodeCodePoints,
  formatCountdown,
  OrgWhatsAppSection,
} from "./OrgWhatsAppSection";

function renderSection(
  org: OrganizationResponse,
  canManageOrg: boolean,
): string {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  return renderToString(
    <QueryClientProvider client={client}>
      <OrgWhatsAppSection
        org={org}
        canManageOrg={canManageOrg}
        onError={() => {}}
      />
    </QueryClientProvider>,
  );
}

test("countUnicodeCodePoints counts runes instead of UTF-16 code units", () => {
  assert.equal(countUnicodeCodePoints("halo"), 4);
  assert.equal("🙏".length, 2);
  assert.equal(countUnicodeCodePoints("🙏"), 1);
  assert.equal(countUnicodeCodePoints("Halo 🙏🇮🇩"), 8);
});

test("formatCountdown formats MM:SS and clamps negatives to 00:00", () => {
  assert.equal(formatCountdown(600), "10:00");
  assert.equal(formatCountdown(65), "01:05");
  assert.equal(formatCountdown(0), "00:00");
  assert.equal(formatCountdown(-12), "00:00");
});

test("OrgWhatsAppSection renders nothing when canManageOrg is false", () => {
  const html = renderSection(
    { id: "org-1", name: "OMK", whatsappGroupJid: "123@g.us" },
    false,
  );
  assert.equal(html, "");
});

test("OrgWhatsAppSection renders unlinked state for managers without group", () => {
  const html = renderSection({ id: "org-1", name: "OMK" }, true);
  assert.ok(html.includes("Grup WhatsApp &amp; Gabriel"));
  assert.ok(html.includes("Belum Terhubung"));
  assert.ok(html.includes("Buat Kode Tautan"));
});

test("OrgWhatsAppSection renders linked state with rune counter and unlink action", () => {
  const html = renderSection(
    {
      id: "org-1",
      name: "OMK",
      whatsappGroupJid: "120363000000000000@g.us",
      whatsappLinkedAt: "2026-12-01T10:00:00Z",
      whatsappAgentPrompt: "🙏",
    },
    true,
  );
  assert.ok(html.includes("Terhubung"));
  assert.ok(html.includes("Putuskan Grup"));
  assert.ok(html.includes("1 / 2.000 karakter"));
});

test("ORG_ERRORS maps WhatsApp error codes to Indonesian messages", () => {
  assert.equal(
    ORG_ERRORS.WHATSAPP_BIND_CODE_INVALID,
    "Kode tautan WhatsApp tidak valid atau sudah kedaluwarsa.",
  );
  assert.equal(
    ORG_ERRORS.WHATSAPP_GROUP_ALREADY_LINKED,
    "Organisasi ini atau grup WhatsApp tersebut sudah terhubung.",
  );
  assert.equal(
    ORG_ERRORS.WHATSAPP_PROMPT_TOO_LONG,
    "Instruksi Gabriel maksimal 2.000 karakter.",
  );
});
