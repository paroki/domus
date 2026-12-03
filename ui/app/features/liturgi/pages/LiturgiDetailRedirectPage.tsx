import {
  Navigate,
  useLocation,
  useParams,
  useSearchParams,
} from "react-router";

export default function LiturgiDetailRedirectPage() {
  const { eventId = "" } = useParams();
  const location = useLocation();
  const [searchParams] = useSearchParams();
  const tab = searchParams.get("tab") === "lagu" ? "lagu" : "petugas";

  return (
    <Navigate
      to={`/event/${eventId}?tab=${tab}`}
      replace
      state={location.state}
    />
  );
}
