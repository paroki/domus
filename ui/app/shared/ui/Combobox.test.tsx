import assert from "node:assert/strict";
import test from "node:test";
import { renderToString } from "react-dom/server";
import { Combobox, filterComboboxOptions } from "./Combobox";

const sampleOptions = [
  {
    value: "k1",
    label: "Keuskupan Agung Samarinda (KASMR)",
    keywords: "KASMR",
  },
  {
    value: "k2",
    label: "Keuskupan Agung Jakarta (KAJ)",
    keywords: "KAJ",
  },
];

test("filterComboboxOptions matches label and keywords case-insensitively", () => {
  assert.equal(filterComboboxOptions(sampleOptions, "").length, 2);
  assert.deepEqual(
    filterComboboxOptions(sampleOptions, "samarinda").map((o) => o.value),
    ["k1"],
  );
  assert.deepEqual(
    filterComboboxOptions(sampleOptions, "kaj").map((o) => o.value),
    ["k2"],
  );
});

test("Combobox renders selected option label and combobox ARIA attributes", () => {
  const html = renderToString(
    <Combobox
      id="keuskupan"
      value="k1"
      options={sampleOptions}
      onChange={() => {}}
      placeholder="Pilih keuskupan…"
    />,
  );

  assert.ok(html.includes('role="combobox"'));
  assert.ok(html.includes('value="Keuskupan Agung Samarinda (KASMR)"'));
  assert.ok(html.includes('aria-label="Hapus pilihan"'));
});
