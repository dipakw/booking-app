import { backend } from "../../backend";
import { ErrorScreen } from "../../components/error-screen";
import { LoadingScreen } from "../../components/loading-screen";
import { EventCard } from "../../components/event-card";

export default function PageListTickets() {
    const { data: events, isLoading, error } = backend.useEvents();

    if (isLoading) {
        return <LoadingScreen message="Loading events.." />;
    }

    if (error != null) {
        return <ErrorScreen message={error.message} />;
    }

    const theEvents = events ?? [];

    if (theEvents.length === 0) {
        return (
            <div className="py-20 text-center">
                <div className="text-3xl">🎟️</div>
                <h2 className="mt-3 font-semibold text-gray-800">
                    No events available
                </h2>
                <p className="mt-1 text-sm text-gray-500">
                    There are currently no events to display.
                </p>
            </div>
        );
    }

    return (
        <div className="mx-auto max-w-5xl space-y-6 p-4 sm:p-6">
            <div>
                <h1 className="text-2xl font-bold text-gray-900">
                    Events
                </h1>

                <p className="mt-1 text-sm text-gray-500">
                    Browse events and select a ticket tier to continue.
                </p>
            </div>

            <div className="space-y-5">
                {theEvents.map((event) => (
                    <EventCard
                        key={event.id}
                        event={event}
                    />
                ))}
            </div>
        </div>
    );
}