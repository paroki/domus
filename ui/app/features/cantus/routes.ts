import { type RouteConfig, route } from "@react-router/dev/routes";

export default [
  route("cantus", "./features/cantus/pages/CantusDirectoryPage.tsx"),
  route("cantus/new", "./features/cantus/pages/CantusCreateWizardPage.tsx", {
    id: "cantus-new",
  }),
  route(
    "cantus/setlists",
    "./features/cantus/pages/CantusSetlistListPage.tsx",
    { id: "cantus-setlists" },
  ),
  route(
    "cantus/setlists/new",
    "./features/cantus/pages/CantusSetlistFormPage.tsx",
    { id: "cantus-setlist-new" },
  ),
  route(
    "cantus/setlists/:setlistId",
    "./features/cantus/pages/CantusSetlistDetailPage.tsx",
    { id: "cantus-setlist-detail" },
  ),
  route(
    "cantus/setlists/:setlistId/edit",
    "./features/cantus/pages/CantusSetlistFormPage.tsx",
    { id: "cantus-setlist-edit" },
  ),
  route(
    "cantus/setlists/:setlistId/clone",
    "./features/cantus/pages/CantusSetlistClonePage.tsx",
    { id: "cantus-setlist-clone" },
  ),
  route(
    "cantus/setlists/:setlistId/items/new",
    "./features/cantus/pages/CantusSetlistItemFormPage.tsx",
    { id: "cantus-setlist-item-new" },
  ),
  route(
    "cantus/setlists/:setlistId/items/:itemId/edit",
    "./features/cantus/pages/CantusSetlistItemFormPage.tsx",
    { id: "cantus-setlist-item-edit" },
  ),
  route(
    "cantus/setlists/:setlistId/sing",
    "./features/cantus/pages/CantusSetlistSingPage.tsx",
    { id: "cantus-setlist-sing" },
  ),
  route("cantus/:cantusId", "./features/cantus/pages/CantusDetailPage.tsx", {
    id: "cantus-detail",
  }),
] satisfies RouteConfig;
