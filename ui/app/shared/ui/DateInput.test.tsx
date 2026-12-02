import assert from "node:assert/strict";
import test from "node:test";
import { renderToString } from "react-dom/server";
import {
  DateInput,
  formatDigitsAsDate,
  isoToDisplayDate,
  parseSmartDateInput,
  validateDisplayDate,
} from "./DateInput";

test("isoToDisplayDate converts YYYY-MM-DD to DD/MM/YYYY", () => {
  assert.equal(isoToDisplayDate("1945-08-17"), "17/08/1945");
  assert.equal(isoToDisplayDate(""), "");
  assert.equal(isoToDisplayDate(null), "");
  assert.equal(isoToDisplayDate("invalid"), "");
});

test("formatDigitsAsDate auto-inserts slashes and caps at 8 digits", () => {
  assert.equal(formatDigitsAsDate("1"), "1");
  assert.equal(formatDigitsAsDate("17"), "17");
  assert.equal(formatDigitsAsDate("170"), "17/0");
  assert.equal(formatDigitsAsDate("1708"), "17/08");
  assert.equal(formatDigitsAsDate("17081945"), "17/08/1945");
  assert.equal(formatDigitsAsDate("17-08-194599"), "17/08/1945");
});

test("parseSmartDateInput accepts pasted ISO YYYY-MM-DD and DD/MM/YYYY", () => {
  assert.equal(parseSmartDateInput("1990-05-12"), "12/05/1990");
  assert.equal(parseSmartDateInput("12/05/1990"), "12/05/1990");
  assert.equal(parseSmartDateInput("12051990"), "12/05/1990");
});

test("validateDisplayDate validates real calendar dates and min/max bounds", () => {
  assert.deepEqual(validateDisplayDate(""), { iso: "", error: null });
  assert.deepEqual(validateDisplayDate("17/08/1945"), {
    iso: "1945-08-17",
    error: null,
  });
  assert.deepEqual(validateDisplayDate("29/02/2024"), {
    iso: "2024-02-29",
    error: null,
  });
  assert.equal(validateDisplayDate("29/02/2023").error, "Tanggal tidak valid");
  assert.equal(validateDisplayDate("31/02/1990").error, "Tanggal tidak valid");
  assert.equal(
    validateDisplayDate("17/08/19").error,
    "Format tanggal harus DD/MM/YYYY",
  );
  assert.equal(
    validateDisplayDate("01/01/1899", { min: "1900-01-01" }).error,
    "Tanggal minimal 01/01/1900",
  );
  assert.equal(
    validateDisplayDate("01/01/2030", { max: "2026-12-02" }).error,
    "Tanggal maksimal 02/12/2026",
  );
});

test("DateInput renders text input with DD/MM/YYYY value and numeric inputMode", () => {
  const html = renderToString(
    <DateInput id="birth" value="1990-05-12" onChange={() => {}} required />,
  );

  assert.ok(html.includes('type="text"'));
  assert.ok(html.includes('inputMode="numeric"'));
  assert.ok(html.includes('placeholder="DD/MM/YYYY"'));
  assert.ok(html.includes('value="12/05/1990"'));
  assert.ok(html.includes("required"));
});
