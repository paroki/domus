import { Navigate } from "react-router";

export default function LiturgiNewRedirectPage() {
  return <Navigate to="/event/new?jenis=misa" replace />;
}
