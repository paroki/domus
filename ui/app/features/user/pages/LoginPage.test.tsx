import assert from "node:assert/strict";
import test from "node:test";
import { shouldDemoteOAuthInIosStandalone } from "./LoginPage";

test("shouldDemoteOAuthInIosStandalone demotes OAuth only when iOS standalone and OTP channels exist", () => {
  assert.equal(shouldDemoteOAuthInIosStandalone(true, 1), true);
  assert.equal(shouldDemoteOAuthInIosStandalone(true, 3), true);
  assert.equal(shouldDemoteOAuthInIosStandalone(true, 0), false);
  assert.equal(shouldDemoteOAuthInIosStandalone(false, 2), false);
});
