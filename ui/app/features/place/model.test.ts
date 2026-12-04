import assert from "node:assert/strict";
import test from "node:test";
import {
  buildGoogleMapsSearchUrl,
  canCreateParishPlace,
  DEFAULT_PLACE_RADIUS_METERS,
  MAX_PLACE_RADIUS_METERS,
  MIN_PLACE_RADIUS_METERS,
  placeVisibilityMeta,
} from "./model";

test("buildGoogleMapsSearchUrl builds Google Maps search URL from coordinates", () => {
  assert.equal(
    buildGoogleMapsSearchUrl(-6.2, 106.816666),
    "https://www.google.com/maps/search/?api=1&query=-6.2,106.816666",
  );
});

test("canCreateParishPlace enforces tenant:paroki-admin without user:super-admin bypass", () => {
  assert.equal(canCreateParishPlace(["tenant:paroki-admin"]), true);
  assert.equal(canCreateParishPlace(["user:super-admin"]), false);
  assert.equal(canCreateParishPlace(["org:admin"]), false);
  assert.equal(canCreateParishPlace(null), false);
});

test("placeVisibilityMeta and radius bounds match specification", () => {
  assert.equal(placeVisibilityMeta("public").tone, "success");
  assert.equal(placeVisibilityMeta("private").tone, "warning");
  assert.equal(DEFAULT_PLACE_RADIUS_METERS, 100);
  assert.equal(MIN_PLACE_RADIUS_METERS, 10);
  assert.equal(MAX_PLACE_RADIUS_METERS, 5000);
});
