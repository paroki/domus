import { type RouteConfig, route } from "@react-router/dev/routes";

export default [
  route("event", "./features/event/pages/EventsPage.tsx"),
  route("event/new", "./features/event/pages/EventCreatePage.tsx"),
  route("event/:eventId/extend", "./features/event/pages/EventExtendPage.tsx"),
  route("event/:eventId/rsvp", "./features/event/pages/EventRsvpPage.tsx", {
    id: "event-rsvp",
  }),
  route(
    "event/:eventId/checkin",
    "./features/event/pages/EventCheckinPage.tsx",
  ),
  route(
    "event/:eventId/checkin/poster",
    "./features/event/pages/EventCheckinPosterPage.tsx",
  ),
] satisfies RouteConfig;
