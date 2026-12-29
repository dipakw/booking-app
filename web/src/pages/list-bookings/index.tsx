
import { useState } from "react";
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
    let styles = "bg-gray-100 text-gray-600";
    let label = status;

    if (expired) {
        styles = "bg-red-50 text-red-700";
        label = "Expired";
    } else {
        switch (status.toLowerCase()) {
            case "confirmed":
            case "paid":
                styles = "bg-green-50 text-green-700";
                break;
            case "pending":
            case "reserved":
                styles = "bg-yellow-50 text-yellow-700";
                break;
            case "cancelled":
            case "failed":
                styles = "bg-red-50 text-red-700";
                break;
        }
    }

    return (
        <span className={`inline-flex whitespace-nowrap rounded-md px-2 py-1 text-xs font-semibold ${styles}`}>
            {label}
        </span>
    );
}

function BookingRow({ booking }: { booking: any }) {
    const [expanded, setExpanded] = useState(false);

    return (
        <div className="border-b border-gray-100 last:border-b-0">
            <button
                type="button"
                onClick={() => setExpanded(!expanded)}
                className="flex w-full flex-wrap items-center gap-x-5 gap-y-3 px-4 py-3 text-left transition hover:bg-gray-50 sm:flex-nowrap"
            >
                {/* Reference */}
                <div className="min-w-[90px]">
                    <div className="text-[11px] text-gray-400">BOOKING</div>
                    <div className="mt-0.5 font-semibold text-gray-900">
                        #{booking.id}
                    </div>
                </div>

                {/* Event and tier */}
                <div className="min-w-0 flex-1">
                    <div className="truncate text-sm font-medium text-gray-800">
                        {booking.event_name}
                    </div>
                    <div className="mt-0.5 text-xs text-gray-500">
                        {booking.tier_name}
                    </div>
                </div>

                {/* Quantity */}
                <div className="hidden min-w-[75px] sm:block">
                    <div className="text-[11px] text-gray-400">QUANTITY</div>
                    <div className="mt-0.5 text-sm font-medium text-gray-700">
                        {booking.quantity} tickets
                    </div>
                </div>

                {/* Amount */}
                <div className="min-w-[85px]">
                    <div className="text-[11px] text-gray-400">TOTAL</div>
                    <div className="mt-0.5 text-sm font-semibold text-gray-900">
                        {formatMoney(booking.total_amount_cents)}
                    </div>
                </div>

                {/* Status */}
                <div>
                    <BookingStatus
                        status={booking.status}
                        expired={booking.expired}
                    />
                </div>

                <span className="ml-auto text-gray-400">
                    <svg
                        className={`h-4 w-4 transition-transform ${expanded ? "rotate-180" : ""}`}
                        fill="none"
                        viewBox="0 0 24 24"
                        stroke="currentColor"
                    >
                        <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="m19 9-7 7-7-7" />
                    </svg>
                </span>
            </button>

            {/* Expanded details */}
            {expanded && (
                <div className="grid grid-cols-1 gap-4 bg-gray-50/70 px-4 py-4 sm:grid-cols-2 lg:grid-cols-3">
                    <div>
                        <div className="text-xs text-gray-400">Quantity</div>
                        <div className="mt-1 text-sm font-medium text-gray-700">
                            {booking.quantity} tickets
                        </div>
                    </div>

                    <div>
                        <div className="text-xs text-gray-400">Created</div>
                        <div className="mt-1 text-sm text-gray-700">
                            {formatDate(booking.created_at)}
                        </div>
                    </div>

                    <div>
                        <div className="text-xs text-gray-400">Last updated</div>
                        <div className="mt-1 text-sm text-gray-700">
                            {formatDate(booking.updated_at)}
                        </div>
                    </div>

                    <div>
                        <div className="text-xs text-gray-400">Expires at</div>
                        <div className={`mt-1 text-sm font-medium ${booking.expired ? "text-red-600" : "text-gray-700"}`}>
                            {formatDate(booking.expires_at)}
                        </div>
                    </div>

                    {booking.note && (
                        <div className="sm:col-span-2 lg:col-span-3">
                            <div className="text-xs text-gray-400">Booking note</div>
                            <div className="mt-1 text-sm text-gray-700">
                                {booking.note}
                            </div>
                        </div>
                    )}

                    <div className="sm:col-span-2 lg:col-span-3">
                        <div className="text-xs text-gray-400">Idempotency key</div>
                        <div className="mt-1 break-all font-mono text-xs text-gray-500">
                            {booking.idempotency_key}
                        </div>
                    </div>
                </div>
            )}
        </div>
    );
}

export default function PageListBookings() {
    const { data, isLoading, error } = backend.useBookings();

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
        <div className="mx-auto max-w-6xl space-y-5 p-4 sm:p-6">

            {/* Header */}
            <div>
                <h1 className="text-xl font-bold text-gray-900">
                    Bookings
                </h1>
                <p className="mt-1 text-sm text-gray-500">
                    View and manage all ticket bookings.
                </p>
            </div>

            {/* Compact statistics */}
            <div className="flex flex-wrap items-center gap-5 rounded-lg border border-gray-200 bg-white px-4 py-3">
                <div>
                    <span className="text-xs text-gray-500">Total</span>
                    <div className="text-lg font-bold text-gray-900">
                        {data?.total_items ?? bookings.length}
                    </div>
                </div>

                <div className="h-8 w-px bg-gray-200" />

                <div>
                    <span className="text-xs text-gray-500">Not expired</span>
                    <div className="text-lg font-bold text-green-700">
                        {activeCount}
                    </div>
                </div>

                <div className="h-8 w-px bg-gray-200" />

                <div>
                    <span className="text-xs text-gray-500">Expired</span>
                    <div className="text-lg font-bold text-red-600">
                        {expiredCount}
                    </div>
                </div>
            </div>

            {/* Booking list */}
            <div className="overflow-hidden rounded-lg border border-gray-200 bg-white">
                <div className="flex items-center justify-between border-b border-gray-200 px-4 py-3">
                    <h2 className="text-sm font-semibold text-gray-800">
                        All bookings
                    </h2>
                    <span className="text-xs text-gray-400">
                        {bookings.length} records
                    </span>
                </div>

                {bookings.length === 0 ? (
                    <div className="px-4 py-14 text-center">
                        <div className="text-3xl">🎟️</div>
                        <h3 className="mt-3 text-sm font-semibold text-gray-800">
                            No bookings yet
                        </h3>
                        <p className="mt-1 text-sm text-gray-500">
                            Bookings will appear here when they are created.
                        </p>
                    </div>
                ) : (
                    <>
                        {/* Column headers */}
                        <div className="hidden items-center gap-5 border-b border-gray-100 bg-gray-50 px-4 py-2 text-[10px] font-semibold uppercase tracking-wider text-gray-400 sm:flex">
                            <div className="min-w-[90px]">Reference</div>
                            <div className="flex-1">Event / Tier</div>
                            <div className="min-w-[75px]">Quantity</div>
                            <div className="min-w-[85px]">Amount</div>
                            <div className="min-w-[75px]">Status</div>
                            <div className="w-4" />
                        </div>

                        {bookings.map(booking => (
                            <BookingRow
                                key={booking.id}
                                booking={booking}
                            />
                        ))}
                    </>
                )}
            </div>
        </div>
    );
}
