import { type RouteConfig, route } from "@react-router/dev/routes";

export default [
  route("event", "./features/event/pages/EventsPage.tsx"),
  route("event/new", "./features/event/pages/EventCreatePage.tsx"),
  route("event/:eventId/extend", "./features/event/pages/EventExtendPage.tsx"),
  route("event/:eventId/rsvp", "./features/event/pages/EventRsvpPage.tsx", {
    id: "event-rsvp",
  }),
] satisfies RouteConfig;
