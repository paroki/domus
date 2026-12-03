import { Navigate, useParams } from "react-router";

export default function LiturgiEditRedirectPage() {
  const { eventId = "" } = useParams();
  return <Navigate to={`/event/${eventId}?edit=1`} replace />;
}
