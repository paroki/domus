import assert from "node:assert/strict";
import test from "node:test";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { createElement } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { MemoryRouter } from "react-router";
import { userKeys } from "./api/keys";
import type { User } from "./api/types";
import { AccountList } from "./components/AccountList";
import { TokenList } from "./components/TokenList";
import {
  buildOnboardingSteps,
  canManageUsers,
  deduplicateOrgMembers,
  formatUserAgent,
  getAvailableUserDetailTabs,
  getAvailableUserScopes,
  getBirthDateBounds,
  getInitials,
  isCantusAdmin,
  isKeuskupanAdmin,
  isLiturgiAdmin,
  isOrgAdmin,
  isParokiAdmin,
  isSuperAdmin,
  isUmatAdmin,
  ME_ROUTES,
  parseUserDetailTab,
  providerLabel,
  ROLE_CANTUS_ADMIN,
  ROLE_KEUSKUPAN_ADMIN,
  ROLE_LITURGI_ADMIN,
  ROLE_ORG_ADMIN,
  ROLE_PAROKI_ADMIN,
  ROLE_SUPER_ADMIN,
  ROLE_UMAT_ADMIN,
  ROLE_USER,
  resolveDefaultOtpChannel,
  resolveLoginOtpChannels,
  resolveOnboardingStep,
  sanitizeRedirect,
  shouldRedirectToOnboarding,
  USER_GENDERS,
  USER_ROUTES,
} from "./model";
import LoginPage, { LoginWizard } from "./pages/LoginPage";
import MePage from "./pages/MePage";
import TelegramLinkPage from "./pages/TelegramLinkPage";
import TokenCreatePage from "./pages/TokenCreatePage";
import UserCreatePage from "./pages/UserCreatePage";
import UserOrgAddPage from "./pages/UserOrgAddPage";
import UserPage from "./pages/UserPage";
import UserParokiAddPage from "./pages/UserParokiAddPage";
import WhatsAppLinkPage from "./pages/WhatsAppLinkPage";

test("formatUserAgent detects common browsers and OS", () => {
  assert.equal(
    formatUserAgent(
      "Mozilla/5.0 (X11; Linux x86_64; rv:130.0) Gecko/20100101 Firefox/130.0",
    ),
    "Firefox · Linux",
  );
  assert.equal(
    formatUserAgent(
      "Mozilla/5.0 (Linux; Android 14) AppleWebKit/537.36 Chrome/128.0.0.0 Mobile Safari/537.36",
    ),
    "Chrome · Android",
  );
  assert.equal(formatUserAgent(""), "Perangkat tidak dikenal");
});

test("providerLabel maps known providers", () => {
  assert.equal(providerLabel("email"), "Email OTP");
  assert.equal(providerLabel("google"), "Google");
  assert.equal(providerLabel("github"), "GitHub");
  assert.equal(providerLabel("telegram"), "Telegram");
  assert.equal(providerLabel("whatsapp"), "WhatsApp");
  assert.equal(providerLabel("custom"), "custom");
});

test("isSuperAdmin checks user:super-admin role", () => {
  const admin = { roles: [ROLE_SUPER_ADMIN, ROLE_USER] } as User;
  const member = { roles: [ROLE_USER] } as User;
  assert.equal(isSuperAdmin(admin), true);
  assert.equal(isSuperAdmin(member), false);
  assert.equal(isSuperAdmin(null), false);
});

test("isCantusAdmin checks globalRoles and roles for cantus:admin without granting /users access", () => {
  const byGlobal = {
    globalRoles: [ROLE_CANTUS_ADMIN],
    roles: [ROLE_USER],
  } as User;
  const byRole = { roles: [ROLE_CANTUS_ADMIN, ROLE_USER] } as User;
  const plain = { globalRoles: [], roles: [ROLE_USER] } as User;

  assert.equal(isCantusAdmin(byGlobal), true);
  assert.equal(isCantusAdmin(byRole), true);
  assert.equal(isCantusAdmin(plain), false);
  assert.equal(isCantusAdmin(null), false);
  assert.equal(canManageUsers(byRole), false);
  assert.deepEqual(getAvailableUserScopes([ROLE_CANTUS_ADMIN]), []);
  assert.deepEqual(getAvailableUserDetailTabs([ROLE_CANTUS_ADMIN]), []);
});

test("role helpers and getAvailableUserScopes resolve 4 directory scopes", () => {
  const superUser = { roles: [ROLE_SUPER_ADMIN, ROLE_USER] } as User;
  const keuskupanUser = { roles: [ROLE_KEUSKUPAN_ADMIN, ROLE_USER] } as User;
  const parokiUser = { roles: [ROLE_PAROKI_ADMIN, ROLE_USER] } as User;
  const orgUser = { roles: [ROLE_ORG_ADMIN, ROLE_USER] } as User;
  const umatUser = { roles: [ROLE_UMAT_ADMIN, ROLE_USER] } as User;
  const liturgiUser = { roles: [ROLE_LITURGI_ADMIN, ROLE_USER] } as User;
  const plainUser = { roles: [ROLE_USER] } as User;

  assert.equal(isKeuskupanAdmin(keuskupanUser), true);
  assert.equal(isParokiAdmin(parokiUser), true);
  assert.equal(isUmatAdmin(umatUser), true);
  assert.equal(isLiturgiAdmin(liturgiUser), true);
  assert.equal(isLiturgiAdmin(plainUser), false);
  assert.equal(isOrgAdmin(orgUser), true);
  assert.equal(canManageUsers(superUser), true);
  assert.equal(canManageUsers(keuskupanUser), true);
  assert.equal(canManageUsers(parokiUser), true);
  assert.equal(canManageUsers(umatUser), true);
  assert.equal(canManageUsers(orgUser), true);
  assert.equal(canManageUsers(plainUser), false);

  assert.deepEqual(getAvailableUserScopes(superUser.roles), [
    "global",
    "keuskupan",
    "paroki",
  ]);
  assert.deepEqual(getAvailableUserScopes(superUser), [
    "global",
    "keuskupan",
    "paroki",
  ]);
  assert.deepEqual(getAvailableUserScopes(keuskupanUser.roles), [
    "keuskupan",
    "paroki",
  ]);
  assert.deepEqual(getAvailableUserScopes(parokiUser.roles), ["paroki", "org"]);
  assert.deepEqual(getAvailableUserScopes(umatUser.roles), ["paroki"]);
  assert.deepEqual(getAvailableUserScopes(orgUser.roles), ["org"]);
  assert.deepEqual(getAvailableUserScopes([ROLE_SUPER_ADMIN, ROLE_ORG_ADMIN]), [
    "global",
    "keuskupan",
    "paroki",
    "org",
  ]);
  assert.deepEqual(getAvailableUserScopes(plainUser.roles), []);
  assert.deepEqual(getAvailableUserScopes(null), []);
});

test("sanitizeRedirect rejects protocol-relative and external URLs", () => {
  assert.equal(sanitizeRedirect("/me"), "/me");
  assert.equal(sanitizeRedirect("/users?q=a"), "/users?q=a");
  assert.equal(sanitizeRedirect("//evil.example.com"), "/");
  assert.equal(sanitizeRedirect("https://evil.example.com"), "/");
  assert.equal(sanitizeRedirect(null), "/");
});

test("buildOnboardingSteps builds dynamic steps from otpChannels", () => {
  assert.deepEqual(buildOnboardingSteps(["email"]), ["biodata"]);
  assert.deepEqual(buildOnboardingSteps(["email", "whatsapp"]), [
    "biodata",
    "whatsapp",
  ]);
  assert.deepEqual(buildOnboardingSteps(["email", "telegram"]), [
    "biodata",
    "telegram",
  ]);
  assert.deepEqual(buildOnboardingSteps(["email", "whatsapp", "telegram"]), [
    "biodata",
    "whatsapp",
    "telegram",
  ]);
  assert.deepEqual(
    buildOnboardingSteps(["email", "whatsapp", "telegram"], ["whatsapp"]),
    ["biodata", "telegram"],
  );
  assert.deepEqual(
    buildOnboardingSteps(
      ["email", "whatsapp", "telegram"],
      ["whatsapp", "telegram"],
    ),
    ["biodata"],
  );
  assert.equal(
    resolveOnboardingStep("telegram", ["biodata", "telegram"]),
    "telegram",
  );
  assert.equal(
    resolveOnboardingStep("whatsapp", ["biodata", "telegram"]),
    "biodata",
  );
  assert.equal(resolveOnboardingStep(null, ["biodata", "whatsapp"]), "biodata");
  assert.deepEqual(
    buildOnboardingSteps(["email", "whatsapp"], ["whatsapp"], true),
    ["biodata", "ai"],
  );
  assert.equal(resolveOnboardingStep("ai", ["biodata", "ai"]), "ai");
});

test("shouldRedirectToOnboarding avoids /onboarding loop and handles states", () => {
  assert.equal(shouldRedirectToOnboarding(false, "/onboarding"), false);
  assert.equal(shouldRedirectToOnboarding(false, "/"), true);
  assert.equal(shouldRedirectToOnboarding(false, "/me"), true);
  assert.equal(shouldRedirectToOnboarding(true, "/"), false);
  assert.equal(shouldRedirectToOnboarding(true, "/me"), false);
  assert.equal(shouldRedirectToOnboarding(undefined, "/"), false);
  assert.equal(shouldRedirectToOnboarding(undefined, "/me"), false);
});

test("USER_GENDERS and getBirthDateBounds define biodata constraints", () => {
  assert.deepEqual(USER_GENDERS, ["pria", "wanita"]);
  assert.deepEqual(getBirthDateBounds(new Date("2026-11-21T15:30:00Z")), {
    min: "1906-11-21",
    max: "2013-11-21",
  });
});

test("getInitials derives two-letter initials from name or email", () => {
  assert.equal(getInitials("Budi Santoso", "budi@example.com"), "BS");
  assert.equal(getInitials("Maria", "maria@example.com"), "MA");
  assert.equal(getInitials("", "admin@parish.id"), "AD");
  assert.equal(getInitials("", ""), "?");
});

test("parseUserDetailTab and getAvailableUserDetailTabs respect caller roles", () => {
  assert.deepEqual(getAvailableUserDetailTabs([ROLE_SUPER_ADMIN]), [
    "overview",
    "keuskupan",
    "paroki",
    "org",
  ]);
  assert.deepEqual(getAvailableUserDetailTabs([ROLE_KEUSKUPAN_ADMIN]), [
    "keuskupan",
    "paroki",
  ]);
  assert.deepEqual(getAvailableUserDetailTabs([ROLE_PAROKI_ADMIN]), [
    "paroki",
    "org",
  ]);
  assert.deepEqual(getAvailableUserDetailTabs([ROLE_UMAT_ADMIN]), ["paroki"]);
  assert.deepEqual(
    getAvailableUserDetailTabs([ROLE_UMAT_ADMIN, ROLE_ORG_ADMIN]),
    ["paroki", "org"],
  );
  assert.deepEqual(getAvailableUserDetailTabs([ROLE_ORG_ADMIN]), ["org"]);
  assert.deepEqual(getAvailableUserDetailTabs([ROLE_USER]), []);

  assert.equal(parseUserDetailTab(null), "overview");
  assert.equal(parseUserDetailTab("overview"), "overview");
  assert.equal(parseUserDetailTab("profile"), "overview");
  assert.equal(parseUserDetailTab("keuskupan"), "keuskupan");
  assert.equal(parseUserDetailTab("paroki"), "paroki");
  assert.equal(parseUserDetailTab("org"), "org");
  assert.equal(parseUserDetailTab("unknown"), "overview");
  assert.equal(parseUserDetailTab("overview", ["paroki", "org"]), "paroki");
  assert.equal(parseUserDetailTab("paroki", ["org"]), "org");
});

test("deduplicateOrgMembers merges multi-org memberships per user", () => {
  const result = deduplicateOrgMembers([
    {
      org: { id: "o1", name: "OMK" },
      members: [
        { userId: "u2", name: "Budi", email: "budi@p.id", role: "member" },
        { userId: "u1", name: "Ani", email: "ani@p.id", role: "admin" },
      ],
    },
    {
      org: { id: "o2", name: "Koor" },
      members: [
        { userId: "u1", name: "Ani", email: "ani@p.id", role: "member" },
      ],
    },
  ]);

  assert.equal(result.length, 2);
  assert.equal(result[0]?.id, "u1");
  assert.equal(result[0]?.orgs.length, 2);
  assert.equal(result[1]?.id, "u2");
});

function renderWithProviders(
  element: React.ReactElement,
  initialEntry = "/me",
) {
  const qc = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  return renderToStaticMarkup(
    createElement(
      QueryClientProvider,
      { client: qc },
      createElement(MemoryRouter, { initialEntries: [initialEntry] }, element),
    ),
  );
}

test("ME_ROUTES defines /me sub-routes for token creation and account linking", () => {
  assert.equal(ME_ROUTES.index, "/me");
  assert.equal(ME_ROUTES.verify, "/me/verify");
  assert.equal(ME_ROUTES.tokenNew, "/me/tokens/new");
  assert.equal(ME_ROUTES.linkWhatsapp, "/me/accounts/whatsapp");
  assert.equal(ME_ROUTES.linkTelegram, "/me/accounts/telegram");
});

test("MePage SSR renders read-first profile <dl> without inline creation forms", () => {
  const html = renderWithProviders(
    createElement(MePage, {
      loaderData: undefined,
      params: {},
      matches: [] as never,
    }),
  );
  assert.ok(html.includes("Profil &amp; Keamanan"));
  assert.ok(html.includes("Profil Saya"));
  assert.ok(html.includes("<dl"));
  assert.ok(html.includes("Ubah"));
  assert.equal(html.includes("Simpan Profil"), false);
  assert.equal(html.includes("Nama token"), false);
});

test("TokenList and AccountList SSR link to dedicated sub-pages without inline forms", () => {
  const tokenHtml = renderWithProviders(createElement(TokenList));
  assert.ok(tokenHtml.includes('href="/me/tokens/new"'));
  assert.equal(tokenHtml.includes("Nama token"), false);

  const accountHtml = renderWithProviders(createElement(AccountList));
  assert.ok(accountHtml.includes("Akun Tertaut"));
  assert.equal(accountHtml.includes("Kirim Kode OTP WhatsApp"), false);
});

test("Me sub-pages SSR render InductivePageHeader and dedicated forms", () => {
  const tokenPageHtml = renderWithProviders(
    createElement(TokenCreatePage, {
      loaderData: undefined,
      params: {},
      matches: [] as never,
    }),
    "/me/tokens/new",
  );
  assert.ok(tokenPageHtml.includes("Buat Token API"));
  assert.ok(tokenPageHtml.includes("Nama token"));
  assert.ok(tokenPageHtml.includes("Masa berlaku"));

  const waPageHtml = renderWithProviders(
    createElement(WhatsAppLinkPage, {
      loaderData: undefined,
      params: {},
      matches: [] as never,
    }),
    "/me/accounts/whatsapp",
  );
  assert.ok(waPageHtml.includes("Hubungkan WhatsApp"));
  assert.ok(waPageHtml.includes("Nomor WhatsApp"));

  const tgPageHtml = renderWithProviders(
    createElement(TelegramLinkPage, {
      loaderData: undefined,
      params: {},
      matches: [] as never,
    }),
    "/me/accounts/telegram",
  );
  assert.ok(tgPageHtml.includes("Hubungkan Telegram"));
});

test("USER_ROUTES and user sub-pages SSR render InductivePageHeader without inline creation forms", () => {
  assert.equal(USER_ROUTES.index, "/users");
  assert.equal(USER_ROUTES.new, "/users/new");
  assert.equal(USER_ROUTES.detail("u1"), "/users/u1");
  assert.equal(USER_ROUTES.keuskupanNew("u1"), "/users/u1/keuskupan/new");
  assert.equal(USER_ROUTES.parokiNew("u1"), "/users/u1/paroki/new");
  assert.equal(USER_ROUTES.orgNew("u1"), "/users/u1/org/new");

  const usersHtml = renderWithProviders(
    createElement(UserPage, {
      loaderData: undefined,
      params: {},
      matches: [] as never,
    }),
    "/users",
  );
  assert.ok(usersHtml.includes("Direktori Pengguna"));
  assert.equal(usersHtml.includes("Buat Pengguna"), false);

  const createHtml = renderWithProviders(
    createElement(UserCreatePage, {
      loaderData: undefined,
      params: {},
      matches: [] as never,
    }),
    "/users/new",
  );
  assert.ok(createHtml.includes("Tambah Pengguna Baru"));
  assert.ok(createHtml.includes("Buat Pengguna"));

  const parokiAddHtml = renderWithProviders(
    createElement(UserParokiAddPage, {
      loaderData: undefined,
      params: { id: "u1" },
      matches: [] as never,
    }),
    "/users/u1/paroki/new",
  );
  assert.ok(parokiAddHtml.includes("Tambahkan ke Paroki"));

  const orgAddHtml = renderWithProviders(
    createElement(UserOrgAddPage, {
      loaderData: undefined,
      params: { id: "u1" },
      matches: [] as never,
    }),
    "/users/u1/org/new",
  );
  assert.ok(orgAddHtml.includes("Tambahkan ke Organisasi"));
});

test("resolveLoginOtpChannels & resolveDefaultOtpChannel enforce email -> whatsapp -> telegram priority", () => {
  assert.deepEqual(resolveLoginOtpChannels(undefined), []);
  assert.deepEqual(resolveLoginOtpChannels(null), []);
  assert.deepEqual(resolveLoginOtpChannels([]), []);
  assert.deepEqual(resolveLoginOtpChannels(["unknown"]), []);
  assert.deepEqual(
    resolveLoginOtpChannels(["telegram", "whatsapp", "email", "whatsapp"]),
    ["email", "whatsapp", "telegram"],
  );
  assert.deepEqual(resolveLoginOtpChannels(["telegram", "whatsapp"]), [
    "whatsapp",
    "telegram",
  ]);
  assert.deepEqual(resolveLoginOtpChannels(["telegram"]), ["telegram"]);

  assert.equal(resolveDefaultOtpChannel([]), null);
  assert.equal(resolveDefaultOtpChannel(["whatsapp", "telegram"]), "whatsapp");
  assert.equal(resolveDefaultOtpChannel(["telegram"]), "telegram");
  assert.equal(
    resolveDefaultOtpChannel(["email", "whatsapp", "telegram"]),
    "email",
  );
});

test("LoginPage renders 2-step wizard path selection and WhatsApp-only OTP in Step 2", () => {
  const renderStep1 = (
    providers: string[],
    otpChannels: string[],
    entry = "/login",
  ) => {
    const qc = new QueryClient({
      defaultOptions: { queries: { retry: false } },
    });
    qc.setQueryData(userKeys.providers(), { providers, otpChannels });
    return renderToStaticMarkup(
      createElement(
        QueryClientProvider,
        { client: qc },
        createElement(
          MemoryRouter,
          { initialEntries: [entry] },
          createElement(LoginPage, {
            loaderData: undefined,
            params: {},
            matches: [] as never,
          }),
        ),
      ),
    );
  };

  const renderStep2 = (
    providers: string[],
    otpChannels: string[],
    initialPath?: "new" | "existing",
  ) => {
    const qc = new QueryClient({
      defaultOptions: { queries: { retry: false } },
    });
    qc.setQueryData(userKeys.providers(), { providers, otpChannels });
    return renderToStaticMarkup(
      createElement(
        QueryClientProvider,
        { client: qc },
        createElement(
          MemoryRouter,
          { initialEntries: ["/login"] },
          createElement(LoginWizard, { initialStep: "auth", initialPath }),
        ),
      ),
    );
  };

  // No whatsapp OTP and no OAuth -> empty notice banner
  const emptyHtml = renderStep1([], ["email", "telegram"]);
  assert.ok(emptyHtml.includes('role="status"'));
  assert.ok(emptyHtml.includes("Belum ada metode login yang dikonfigurasi"));
  assert.ok(!emptyHtml.includes('role="radiogroup"'));
  assert.ok(!emptyHtml.includes('type="submit"'));

  // Step 1: User Baru appears before Sudah Punya Akun as action buttons (no radio, no default, no Lanjutkan)
  const step1Html = renderStep1(["google"], ["whatsapp"]);
  assert.ok(step1Html.includes("Langkah 1 dari 2"));
  assert.ok(!step1Html.includes('role="radiogroup"'));
  assert.ok(!step1Html.includes('role="radio"'));
  assert.ok(
    step1Html.indexOf("User Baru") < step1Html.indexOf("Sudah Punya Akun"),
  );
  assert.ok(!step1Html.includes("Kode Undangan"));
  assert.ok(!step1Html.includes("Nama lengkap"));
  assert.ok(!step1Html.includes("Lanjutkan"));

  // Step 1 with ?inviteCode=... hides Sudah Punya Akun and pre-fills invite code without name field
  const inviteHtml = renderStep1(
    ["google"],
    ["whatsapp"],
    "/login?inviteCode=pkrbt1937",
  );
  assert.ok(inviteHtml.includes('value="pkrbt1937"'));
  assert.ok(inviteHtml.includes("Kode Undangan"));
  assert.ok(!inviteHtml.includes("Sudah Punya Akun"));
  assert.ok(!inviteHtml.includes("Nama lengkap"));
  assert.ok(inviteHtml.includes("Kembali"));
  assert.ok(inviteHtml.includes("Lanjutkan"));

  // Step 2 (existing user): Google & GitHub OAuth + WhatsApp OTP, ignoring email/telegram OTP
  const existingStep2Html = renderStep2(
    ["google", "github"],
    ["email", "whatsapp", "telegram"],
    "existing",
  );
  assert.ok(existingStep2Html.includes("Langkah 2 dari 2"));
  assert.ok(existingStep2Html.includes("Verifikasi WhatsApp"));
  assert.ok(existingStep2Html.includes('type="tel"'));
  assert.ok(!existingStep2Html.includes('role="tablist"'));
  assert.ok(existingStep2Html.includes("Masuk dengan Google"));
  assert.ok(existingStep2Html.includes("Masuk dengan GitHub"));
  assert.ok(existingStep2Html.includes("/api/auth/google"));
  assert.ok(existingStep2Html.includes("/api/auth/github"));
  assert.ok(!existingStep2Html.includes("Telegram"));

  // Step 2 (new user): WhatsApp OTP only, no OAuth
  const newStep2Html = renderStep2(
    ["google", "github"],
    ["email", "whatsapp", "telegram"],
    "new",
  );
  assert.ok(newStep2Html.includes("Langkah 2 dari 2"));
  assert.ok(newStep2Html.includes('type="tel"'));
  assert.ok(!newStep2Html.includes("Google"));
  assert.ok(!newStep2Html.includes("GitHub"));
});

test("resolveInviteOtpChannels orders whatsapp before email and excludes telegram", () => {
  const {
    resolveInviteOtpChannels,
    isPlaceholderEmail,
    isPlaceholderName,
  } = require("./model");

  assert.deepEqual(resolveInviteOtpChannels(undefined), []);
  assert.deepEqual(resolveInviteOtpChannels(["telegram"]), []);
  assert.deepEqual(
    resolveInviteOtpChannels(["email", "whatsapp", "telegram"]),
    ["whatsapp", "email"],
  );
  assert.deepEqual(resolveInviteOtpChannels(["email"]), ["email"]);

  assert.equal(isPlaceholderEmail("wa-628123@pending.domus.local"), true);
  assert.equal(isPlaceholderEmail(" WA-123@PENDING.DOMUS.LOCAL "), true);
  assert.equal(isPlaceholderEmail("user@paroki.org"), false);
  assert.equal(isPlaceholderEmail(null), false);

  assert.equal(isPlaceholderName("+6281234567890", "+6281234567890"), true);
  assert.equal(isPlaceholderName(" +6281234567890 ", "+6281234567890"), true);
  assert.equal(isPlaceholderName("Budi Santoso", "+6281234567890"), false);
  assert.equal(isPlaceholderName(null, "+6281234567890"), false);
  assert.equal(isPlaceholderName("", ""), false);
});
