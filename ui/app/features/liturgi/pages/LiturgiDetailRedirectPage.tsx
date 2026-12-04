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
  const rawTab = searchParams.get("tab");
  const tab = rawTab === "lagu" || rawTab === "setlist" ? "setlist" : "petugas";

  return (
    <Navigate
      to={`/event/${eventId}?tab=${tab}`}
      replace
      state={location.state}
    />
  );
}
