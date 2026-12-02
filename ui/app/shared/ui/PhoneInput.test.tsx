import assert from "node:assert/strict";
import test from "node:test";
import { renderToString } from "react-dom/server";
import {
  e164ToLocalPhoneDisplay,
  formatLocalPhoneDigits,
  formatPhone,
  PhoneInput,
  stripIdPhonePrefix,
  validateLocalPhone,
} from "./PhoneInput";

test("stripIdPhonePrefix strips +62, 62, 0, formatting chars, and caps at 13 digits", () => {
  assert.equal(stripIdPhonePrefix("+6281234567890"), "81234567890");
  assert.equal(stripIdPhonePrefix("+62 812-3456-7890"), "81234567890");
  assert.equal(stripIdPhonePrefix("6281234567890"), "81234567890");
  assert.equal(stripIdPhonePrefix("0812-3456-7890"), "81234567890");
  assert.equal(stripIdPhonePrefix("81234567890"), "81234567890");
  assert.equal(stripIdPhonePrefix("08123456789012345"), "8123456789012");
  assert.equal(stripIdPhonePrefix(""), "");
});

test("formatLocalPhoneDigits formats 3-4-rest with dashes", () => {
  assert.equal(formatLocalPhoneDigits("8"), "8");
  assert.equal(formatLocalPhoneDigits("812"), "812");
  assert.equal(formatLocalPhoneDigits("8123"), "812-3");
  assert.equal(formatLocalPhoneDigits("8123456"), "812-3456");
  assert.equal(formatLocalPhoneDigits("81234567"), "812-3456-7");
  assert.equal(formatLocalPhoneDigits("81234567890"), "812-3456-7890");
});

test("e164ToLocalPhoneDisplay converts E.164 to local 3-4-rest display", () => {
  assert.equal(e164ToLocalPhoneDisplay("+6281234567890"), "812-3456-7890");
  assert.equal(e164ToLocalPhoneDisplay("081234567890"), "812-3456-7890");
  assert.equal(e164ToLocalPhoneDisplay(null), "");
});

test("formatPhone formats +62 numbers for read-only display and preserves non-ID E.164", () => {
  assert.equal(formatPhone("+6281234567890"), "+62 812-3456-7890");
  assert.equal(formatPhone("081234567890"), "+62 812-3456-7890");
  assert.equal(formatPhone("+6512345678"), "+6512345678");
  assert.equal(formatPhone(""), "");
  assert.equal(formatPhone(null), "");
});

test("validateLocalPhone validates length and returns canonical E.164", () => {
  assert.deepEqual(validateLocalPhone(""), { e164: "", error: null });
  assert.deepEqual(validateLocalPhone("81234567890"), {
    e164: "+6281234567890",
    error: null,
  });
  assert.equal(
    validateLocalPhone("812345").error,
    "Nomor HP harus 8–13 digit setelah +62",
  );
  assert.equal(validateLocalPhone("081234567").error, "Nomor HP tidak valid");
});

test("PhoneInput renders +62 prefix and formatted local value", () => {
  const html = renderToString(
    <PhoneInput id="hp" value="+6281234567890" onChange={() => {}} required />,
  );

  assert.ok(html.includes(">+62<"));
  assert.ok(html.includes('type="tel"'));
  assert.ok(html.includes('inputMode="numeric"'));
  assert.ok(html.includes('placeholder="812-3456-7890"'));
  assert.ok(html.includes('value="812-3456-7890"'));
  assert.ok(html.includes("required"));
});
