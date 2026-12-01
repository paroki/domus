import { type RouteConfig, route } from "@react-router/dev/routes";

export default [
  route("klerus", "./features/klerus/pages/KlerusDirectoryPage.tsx"),
  route("klerus/new", "./features/klerus/pages/KlerusCreatePage.tsx", {
    id: "klerus-new",
  }),
  route("klerus/:klerusId", "./features/klerus/pages/KlerusDetailPage.tsx", {
    id: "klerus-detail",
  }),
  route(
    "klerus/:klerusId/penugasan/new",
    "./features/klerus/pages/KlerusPenugasanFormPage.tsx",
    { id: "klerus-penugasan-new" },
  ),
  route(
    "klerus/:klerusId/penugasan/:penugasanId/edit",
    "./features/klerus/pages/KlerusPenugasanFormPage.tsx",
    { id: "klerus-penugasan-edit" },
  ),
] satisfies RouteConfig;
