import { useState } from "react";
import { Link, useParams } from "react-router";

import { backend } from "../../backend";
import { LoadingScreen } from "../../components/loading-screen";
import { ErrorScreen } from "../../components/error-screen";

export default function PageTicketDetail() {
    const { event_id, tier_id } = useParams();
    const eventID = Number(event_id);
    const tierID = Number(tier_id);
    const { data, isLoading, error } = backend.useTicketDetail(eventID, tierID);

    const [quantity, setQuantity] = useState(1);

    if (!Number.isInteger(eventID) || eventID <= 0 ||
        !Number.isInteger(tierID) || tierID <= 0) {
        return <ErrorScreen message="Invalid event or ticket tier ID." />;
    }

    if (isLoading) {
        return <LoadingScreen message="Loading ticket details.." />;
    }

    if (error != null) {
        return <ErrorScreen message={error.message} />;
    }

    if (!data) {
        return <ErrorScreen message="Ticket details not found." />;
    }

    // Adjust these property names if your API response uses different names.
    const { event, tier } = data;

    const availableSeats = Math.max(
        0,
        tier.total_qty - tier.reserved_qty - tier.sold_qty
    );

    const isAvailable = availableSeats > 0;

    const totalAmount = quantity * tier.price_usd_cents;

    return (
        <div className="mx-auto max-w-5xl space-y-6 p-4 sm:p-6">

            {/* Breadcrumb */}
            <div className="text-sm text-gray-500">
                <Link to="/" className="hover:text-blue-600">
                    Events
                </Link>
                <span className="mx-2">/</span>
                <span className="text-gray-700">{event.name}</span>
                <span className="mx-2">/</span>
                <span className="text-gray-900">{tier.name}</span>
            </div>

            {/* Page heading */}
            <div>
                <h1 className="text-2xl font-bold text-gray-900">
                    Ticket details
                </h1>
                <p className="mt-1 text-sm text-gray-500">
                    Review your ticket and select the quantity you want to book.
                </p>
            </div>

            <div className="grid grid-cols-1 gap-6 lg:grid-cols-3">

                {/* Event and ticket information */}
                <div className="space-y-5 lg:col-span-2">

                    {/* Event */}
                    <div className="rounded-xl border border-gray-200 bg-white p-5 shadow-sm">
                        <div className="text-xs font-semibold uppercase tracking-wider text-gray-400">
                            Event #{event.id}
                        </div>

                        <h2 className="mt-2 text-xl font-bold text-gray-900">
                            {event.name}
                        </h2>

                        <p className="mt-2 text-sm leading-relaxed text-gray-500">
                            {event.description}
                        </p>
                    </div>

                    {/* Ticket tier */}
                    <div className="rounded-xl border border-gray-200 bg-white p-5 shadow-sm">
                        <div className="flex items-start justify-between gap-4">
                            <div>
                                <div className="text-xs font-semibold uppercase tracking-wider text-gray-400">
                                    Ticket tier #{tier.id}
                                </div>

                                <h2 className="mt-2 text-xl font-bold text-gray-900">
                                    {tier.name}
                                </h2>
                            </div>

                            <span className="rounded-lg bg-blue-50 px-3 py-2 text-sm font-bold text-blue-700">
                                ${(tier.price_usd_cents / 100).toFixed(2)}
                            </span>
                        </div>

                        <p className="mt-3 text-sm leading-relaxed text-gray-500">
                            {tier.description}
                        </p>

                        <div className="mt-5 grid grid-cols-2 gap-3 sm:grid-cols-2">
                            <div className="rounded-lg bg-gray-50 p-3">
                                <div className="text-xs text-gray-400">
                                    Total seats
                                </div>
                                <div className="mt-1 text-lg font-bold text-gray-800">
                                    {tier.total_qty}
                                </div>
                            </div>

                            {/* <div className="rounded-lg bg-gray-50 p-3">
                                <div className="text-xs text-gray-400">
                                    Sold
                                </div>
                                <div className="mt-1 text-lg font-bold text-gray-800">
                                    {tier.sold_qty}
                                </div>
                            </div> */}

                            <div className={`col-span-2 rounded-lg p-3 sm:col-span-1 ${isAvailable ? "bg-green-50" : "bg-red-50"
                                }`}>
                                <div className={`text-xs ${isAvailable ? "text-green-600" : "text-red-600"
                                    }`}>
                                    Available seats
                                </div>

                                <div className={`mt-1 text-lg font-bold ${isAvailable ? "text-green-700" : "text-red-700"
                                    }`}>
                                    {availableSeats}
                                </div>
                            </div>
                        </div>
                    </div>
                </div>

                {/* Booking panel */}
                <div>
                    <div className="sticky top-6 rounded-xl border border-gray-200 bg-white p-5 shadow-sm">
                        <h3 className="text-lg font-bold text-gray-900">
                            Book tickets
                        </h3>

                        <p className="mt-1 text-sm text-gray-500">
                            Select how many tickets you need.
                        </p>

                        {/* Quantity */}
                        <div className="mt-6">
                            <label className="text-sm font-medium text-gray-700">
                                Ticket quantity
                            </label>

                            <div className="mt-2 flex items-center gap-3">
                                <button
                                    type="button"
                                    disabled={quantity <= 1}
                                    onClick={() => setQuantity(q => q - 1)}
                                    className="flex h-10 w-10 items-center justify-center rounded-lg border border-gray-200 text-lg font-semibold text-gray-700 hover:bg-gray-50 disabled:opacity-30"
                                >
                                    −
                                </button>

                                <div className="flex-1 text-center text-lg font-bold text-gray-900">
                                    {quantity}
                                </div>

                                <button
                                    type="button"
                                    disabled={!isAvailable || quantity >= availableSeats}
                                    onClick={() => setQuantity(q => q + 1)}
                                    className="flex h-10 w-10 items-center justify-center rounded-lg border border-gray-200 text-lg font-semibold text-gray-700 hover:bg-gray-50 disabled:opacity-30"
                                >
                                    +
                                </button>
                            </div>

                            <p className="mt-2 text-xs text-gray-400">
                                Maximum {availableSeats} seats available.
                            </p>
                        </div>

                        {/* Price breakdown */}
                        <div className="mt-6 space-y-3 border-t border-gray-100 pt-5">
                            <div className="flex justify-between text-sm text-gray-500">
                                <span>Price per ticket</span>
                                <span>
                                    ${(tier.price_usd_cents / 100).toFixed(2)}
                                </span>
                            </div>

                            <div className="flex justify-between text-sm text-gray-500">
                                <span>Quantity</span>
                                <span>× {quantity}</span>
                            </div>

                            <div className="flex justify-between border-t border-gray-100 pt-3">
                                <span className="font-semibold text-gray-900">
                                    Total
                                </span>

                                <span className="text-xl font-bold text-gray-900">
                                    ${(totalAmount / 100).toFixed(2)}
                                </span>
                            </div>
                        </div>

                        {/* Booking action */}
                        <button
                            type="button"
                            disabled={!isAvailable}
                            onClick={() => {
                                // TODO: Connect booking API.
                                console.log({
                                    eventID,
                                    tierID,
                                    quantity,
                                });
                            }}
                            className="mt-6 w-full rounded-lg bg-blue-600 px-4 py-3 text-sm font-semibold text-white transition hover:bg-blue-700 disabled:cursor-not-allowed disabled:bg-gray-300"
                        >
                            {isAvailable ? "Continue to booking" : "Sold out"}
                        </button>

                        <p className="mt-3 text-center text-xs text-gray-400">
                            Your tickets are not reserved until booking is confirmed.
                        </p>
                    </div>
                </div>
            </div>
        </div>
    );
}