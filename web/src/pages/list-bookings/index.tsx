
import { backend } from "../../backend";
import { ErrorScreen } from "../../components/error-screen";
import { LoadingScreen } from "../../components/loading-screen";

function formatDate(value: string) {
    if (!value) return "-";

    return new Date(value).toLocaleString();
}

function formatMoney(cents: number) {
    return `$${(cents / 100).toFixed(2)}`;
}

function BookingStatus({ status, expired }: { status: string; expired?: boolean }) {
    let className = "border-gray-200 bg-gray-100 text-gray-700";
    let label = status;

    if (expired) {
        className = "border-red-200 bg-red-50 text-red-700";
        label = "Expired";
    } else {
        switch (status.toLowerCase()) {
            case "confirmed":
            case "paid":
                className = "border-green-200 bg-green-50 text-green-700";
                break;

            case "pending":
            case "reserved":
                className = "border-yellow-200 bg-yellow-50 text-yellow-700";
                break;

            case "cancelled":
            case "failed":
                className = "border-red-200 bg-red-50 text-red-700";
                break;
        }
    }

    return (
        <span className={`inline-flex items-center gap-1.5 rounded-full border px-3 py-1 text-xs font-semibold ${className}`}>
            <span className="h-1.5 w-1.5 rounded-full bg-current" />
            {label}
        </span>
    );
}

export default function PageListBookings() {
    const {
        data,
        isLoading,
        error,
    } = backend.useBookings();

    if (isLoading) {
        return <LoadingScreen message="Loading bookings.." />;
    }

    if (error != null) {
        return <ErrorScreen message={error.message} />;
    }

    const bookings = data?.items ?? [];

    const expiredCount = bookings.filter(b => b.expired).length;
    const activeCount = bookings.length - expiredCount;

    return (
        <div className="mx-auto max-w-5xl space-y-6 p-4 sm:p-6">

            {/* Header */}
            <div>
                <h1 className="text-2xl font-bold tracking-tight text-gray-900">
                    Bookings
                </h1>

                <p className="mt-1 text-sm text-gray-500">
                    View and manage all ticket bookings.
                </p>
            </div>

            {/* Summary cards */}
            <div className="grid grid-cols-1 gap-3 sm:grid-cols-3">
                <div className="rounded-xl border border-gray-200 bg-white p-4 shadow-sm">
                    <div className="text-sm text-gray-500">
                        Total bookings
                    </div>
                    <div className="mt-2 text-2xl font-bold text-gray-900">
                        {data?.total_items ?? bookings.length}
                    </div>
                </div>

                <div className="rounded-xl border border-green-200 bg-green-50/50 p-4">
                    <div className="text-sm text-green-700">
                        Not expired
                    </div>
                    <div className="mt-2 text-2xl font-bold text-green-800">
                        {activeCount}
                    </div>
                </div>

                <div className="rounded-xl border border-red-200 bg-red-50/50 p-4">
                    <div className="text-sm text-red-700">
                        Expired
                    </div>
                    <div className="mt-2 text-2xl font-bold text-red-800">
                        {expiredCount}
                    </div>
                </div>
            </div>

            {/* Bookings */}
            {bookings.length === 0 ? (
                <div className="rounded-xl border border-dashed border-gray-300 bg-white px-4 py-16 text-center">
                    <div className="mx-auto flex h-14 w-14 items-center justify-center rounded-full bg-gray-100 text-2xl">
                        🎟️
                    </div>

                    <h2 className="mt-4 font-semibold text-gray-800">
                        No bookings yet
                    </h2>

                    <p className="mt-1 text-sm text-gray-500">
                        Bookings will appear here when they are created.
                    </p>
                </div>
            ) : (
                <div className="space-y-4">
                    {bookings.map((booking) => (
                        <div
                            key={booking.id}
                            className={`overflow-hidden rounded-xl border bg-white shadow-sm transition hover:shadow-md ${booking.expired
                                    ? "border-red-200"
                                    : "border-gray-200"
                                }`}
                        >
                            {/* Booking header */}
                            <div className="flex flex-wrap items-center justify-between gap-3 border-b border-gray-100 px-5 py-4">
                                <div>
                                    <div className="text-xs font-medium uppercase tracking-wider text-gray-400">
                                        Booking reference
                                    </div>

                                    <h2 className="mt-1 text-lg font-bold text-gray-900">
                                        #{booking.id}
                                    </h2>
                                </div>

                                <BookingStatus
                                    status={booking.status}
                                    expired={booking.expired}
                                />
                            </div>

                            <div className="space-y-4 p-5">
                                {/* Main information */}
                                <div className="grid grid-cols-2 gap-4 sm:grid-cols-4">
                                    <div>
                                        <div className="text-xs text-gray-400">
                                            Event ID
                                        </div>
                                        <div className="mt-1 font-semibold text-gray-800">
                                            #{booking.event_id}
                                        </div>
                                    </div>

                                    <div>
                                        <div className="text-xs text-gray-400">
                                            Ticket tier
                                        </div>
                                        <div className="mt-1 font-semibold text-gray-800">
                                            #{booking.ticket_tier_id}
                                        </div>
                                    </div>

                                    <div>
                                        <div className="text-xs text-gray-400">
                                            Quantity
                                        </div>
                                        <div className="mt-1 font-semibold text-gray-800">
                                            {booking.quantity} tickets
                                        </div>
                                    </div>

                                    <div>
                                        <div className="text-xs text-gray-400">
                                            Total amount
                                        </div>
                                        <div className="mt-1 text-lg font-bold text-gray-900">
                                            {formatMoney(booking.total_amount_cents)}
                                        </div>
                                    </div>
                                </div>

                                {/* Note */}
                                {booking.note && (
                                    <div className="rounded-lg bg-gray-50 p-3">
                                        <div className="text-xs font-semibold text-gray-500">
                                            Booking note
                                        </div>
                                        <p className="mt-1 text-sm text-gray-700">
                                            {booking.note}
                                        </p>
                                    </div>
                                )}

                                {/* Dates */}
                                <div className="grid grid-cols-1 gap-3 border-t border-gray-100 pt-4 sm:grid-cols-3">
                                    <div>
                                        <div className="text-xs text-gray-400">
                                            Created
                                        </div>
                                        <div className="mt-1 text-sm text-gray-700">
                                            {formatDate(booking.created_at)}
                                        </div>
                                    </div>

                                    <div>
                                        <div className="text-xs text-gray-400">
                                            Last updated
                                        </div>
                                        <div className="mt-1 text-sm text-gray-700">
                                            {formatDate(booking.updated_at)}
                                        </div>
                                    </div>

                                    <div>
                                        <div className="text-xs text-gray-400">
                                            Expires at
                                        </div>
                                        <div className={`mt-1 text-sm font-medium ${booking.expired
                                                ? "text-red-600"
                                                : "text-gray-700"
                                            }`}>
                                            {formatDate(booking.expires_at)}
                                        </div>
                                    </div>
                                </div>

                                {/* Technical reference */}
                                <div className="border-t border-gray-100 pt-3">
                                    <div className="text-xs text-gray-400">
                                        Idempotency key
                                    </div>
                                    <div className="mt-1 break-all font-mono text-xs text-gray-500">
                                        {booking.idempotency_key}
                                    </div>
                                </div>
                            </div>
                        </div>
                    ))}
                </div>
            )}
        </div>
    );
}
