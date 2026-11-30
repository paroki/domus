import { type RouteConfig, route } from "@react-router/dev/routes";

export default [
  route("tenant", "./features/tenant/pages/TenantHubPage.tsx"),
  route("tenant/new", "./features/tenant/pages/TenantCreatePage.tsx"),
  route("tenant/profile", "./features/tenant/pages/TenantProfilePage.tsx"),
  route("tenant/wilayah", "./features/tenant/pages/WilayahListPage.tsx"),
  route("tenant/wilayah/new", "./features/tenant/pages/WilayahFormPage.tsx", {
    id: "tenant-wilayah-new",
  }),
  route("tenant/wilayah/:id", "./features/tenant/pages/WilayahFormPage.tsx", {
    id: "tenant-wilayah-edit",
  }),
  route("tenant/lingkungan", "./features/tenant/pages/LingkunganListPage.tsx"),
  route(
    "tenant/lingkungan/new",
    "./features/tenant/pages/LingkunganFormPage.tsx",
    { id: "tenant-lingkungan-new" },
  ),
  route(
    "tenant/lingkungan/:id",
    "./features/tenant/pages/LingkunganFormPage.tsx",
    { id: "tenant-lingkungan-edit" },
  ),
  route("tenant/:tenantId", "./features/tenant/pages/TenantDetailPage.tsx"),
] satisfies RouteConfig;
