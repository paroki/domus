import { type RouteConfig, route } from "@react-router/dev/routes";

export default [
  route("place", "./features/place/pages/PlacesPage.tsx"),
  route("place/new", "./features/place/pages/PlaceCreatePage.tsx"),
  route("place/:placeId", "./features/place/pages/PlaceDetailPage.tsx"),
] satisfies RouteConfig;
