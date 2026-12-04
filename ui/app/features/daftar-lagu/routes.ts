import { type RouteConfigEntry, route } from "@react-router/dev/routes";

export default [
  route("daftar-lagu", "./features/daftar-lagu/pages/DaftarLaguListPage.tsx"),
  route(
    "daftar-lagu/new",
    "./features/daftar-lagu/pages/DaftarLaguFormPage.tsx",
  ),
  route(
    "daftar-lagu/:daftarLaguId",
    "./features/daftar-lagu/pages/DaftarLaguDetailPage.tsx",
  ),
  route(
    "daftar-lagu/:daftarLaguId/edit",
    "./features/daftar-lagu/pages/DaftarLaguFormPage.tsx",
    { id: "daftar-lagu-edit" },
  ),
] satisfies RouteConfigEntry[];
