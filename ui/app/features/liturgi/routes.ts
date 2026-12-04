import { type RouteConfig, route } from "@react-router/dev/routes";

export default [
  route("liturgi", "./features/liturgi/pages/LiturgiJadwalPage.tsx"),
  route("liturgi/new", "./features/liturgi/pages/LiturgiNewRedirectPage.tsx", {
    id: "liturgi-new",
  }),
  route("liturgi/bidang", "./features/liturgi/pages/LiturgiBidangPage.tsx", {
    id: "liturgi-bidang",
  }),
  route(
    "liturgi/:eventId",
    "./features/liturgi/pages/LiturgiDetailRedirectPage.tsx",
    {
      id: "liturgi-detail",
    },
  ),
  route(
    "liturgi/:eventId/edit",
    "./features/liturgi/pages/LiturgiEditRedirectPage.tsx",
    { id: "liturgi-edit" },
  ),
  route(
    "liturgi/:eventId/petugas",
    "./features/liturgi/pages/LiturgiPetugasManagePage.tsx",
    { id: "liturgi-petugas-manage" },
  ),
  route(
    "liturgi/:eventId/petugas/new",
    "./features/liturgi/pages/LiturgiPetugasFormPage.tsx",
    { id: "liturgi-petugas-new" },
  ),
  route(
    "liturgi/:eventId/petugas/:petugasId/edit",
    "./features/liturgi/pages/LiturgiPetugasFormPage.tsx",
    { id: "liturgi-petugas-edit" },
  ),
  route(
    "liturgi/:eventId/petugas/:petugasId/respond",
    "./features/liturgi/pages/LiturgiPetugasRespondPage.tsx",
    { id: "liturgi-petugas-respond" },
  ),
] satisfies RouteConfig;
