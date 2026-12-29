import { BrowserRouter, Routes, Route } from "react-router";

import { LayoutBasic } from "./layouts";

import PageLogin from "./pages/login";
import PageHome from "./pages/home";
import PageListTickets from "./pages/list-tickets";
import PageTicketDetail from "./pages/ticket-detail";
import PageListBookings from "./pages/list-bookings";

import { backend } from "./backend";
import { AuthProvider } from "./context/auth";
import { LoadingScreen } from "./components/loading-screen";
import { ErrorScreen } from "./components/error-screen";


const menu = [
  { label: "Home", path: "/" },
  { label: "Events", path: "/events" },
  { label: "My Bookings", path: "/events/bookings" },
];

export default function App() {
  const { data: user, isLoading, error } = backend.useLoggedInProfile();

  if (isLoading) {
    return (
      <LoadingScreen />
    )
  }

  if (error != null) {
    if (error.message == "Unauthorized") {
      return <PageLogin />
    } else {
      return <ErrorScreen message={`We hit some error. ${error.message}`} />
    }
  }

  if (!user) {
    return <PageLogin />;
  }

  return (
    <AuthProvider user={user}>
      <BrowserRouter>
        <Routes>
          <Route path="/login" element={<PageLogin />} />

          <Route element={<LayoutBasic menu={menu} />}>
            <Route path="/" element={<PageHome />} />
            <Route path="/events" element={<PageListTickets />} />
            <Route
              path="/events/:id/tickets/tiers/:tier_id"
              element={<PageTicketDetail />}
            />
            <Route path="/events/bookings" element={<PageListBookings />} />
          </Route>

          <Route path="*" element={<h1>404 - Page Not Found</h1>} />
        </Routes>
      </BrowserRouter>
    </AuthProvider>
  );
}