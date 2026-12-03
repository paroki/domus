import { type RouteConfigEntry, route } from "@react-router/dev/routes";

export default [
  route("setlist", "./features/setlist/pages/SetlistListPage.tsx"),
  route("setlist/new", "./features/setlist/pages/SetlistFormPage.tsx"),
  route("setlist/:setlistId", "./features/setlist/pages/SetlistDetailPage.tsx"),
  route(
    "setlist/:setlistId/edit",
    "./features/setlist/pages/SetlistFormPage.tsx",
    { id: "setlist-edit" },
  ),
] satisfies RouteConfigEntry[];
