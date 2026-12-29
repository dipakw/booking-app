import { useEffect, useState } from "react";
import { Link, useNavigate, useParams } from "react-router";

import { backend } from "../../backend";
import { LoadingScreen } from "../../components/loading-screen";
import { ErrorScreen } from "../../components/error-screen";
import { generateAlphanumericKey } from "../../utils";

const TEST_CARDS = [
    "1111111111111111",
    "2222222222222222",
    "4242424242424242",
];

const BOOKING_DURATION = 60;

export default function PageTicketDetail() {
    const { event_id, tier_id } = useParams();
    const [bookIdempotencyKey] = useState(generateAlphanumericKey(32));
    const navigate = useNavigate()

    const eventID = Number(event_id);
    const tierID = Number(tier_id);

    const { data, isLoading, error } =
        backend.useTicketDetail(eventID, tierID);

    const bookEvent = backend.useBookEvent();
    const payBooking = backend.useMakePayment();

    const [quantity, setQuantity] = useState(1);

    const [booking, setBooking] = useState<{
        id: number;
    } | null>(null);

    const [cardNumber, setCardNumber] = useState(TEST_CARDS[0]);
    const [pin, setPin] = useState("");

    const [remainingSeconds, setRemainingSeconds] = useState(60);
    const [expiresAt, setExpiresAt] = useState<number | null>(null);
    const [paymentError, setPaymentError] = useState("");

    // Countdown starts only after a successful reservation.
    useEffect(() => {
        if (!expiresAt) return;

        const updateCountdown = () => {
            const remaining = Math.max(
                0,
                Math.ceil((expiresAt - Date.now()) / 1000)
            );

            setRemainingSeconds(remaining);
        };

        updateCountdown();

        const interval = window.setInterval(
            updateCountdown,
            250
        );

        return () => window.clearInterval(interval);
    }, [expiresAt]);

    if (
        !Number.isInteger(eventID) || eventID <= 0 ||
        !Number.isInteger(tierID) || tierID <= 0
    ) {
        return <ErrorScreen message="Invalid event or ticket tier ID." />;
    }

    if (isLoading) {
        return <LoadingScreen message="Loading ticket details.." />;
    }

    if (error) {
        return <ErrorScreen message={error.message} />;
    }

    if (!data) {
        return <ErrorScreen message="Ticket details not found." />;
    }

    const { event, tier } = data;

    const availableSeats = Math.max(
        0,
        tier.total_qty - tier.reserved_qty - tier.sold_qty
    );

    const isAvailable = availableSeats > 0;
    const totalAmount = quantity * tier.price_usd_cents;

    const isExpired = remainingSeconds <= 0;

    async function handleReserve() {
        try {
            const result = await bookEvent.mutateAsync({
                eventID,
                tierID,
                quantity,
                idempotencyKey: bookIdempotencyKey,
            });

            // Start the payment window after reservation succeeds.
            setBooking({ id: result.id });
            setExpiresAt(Date.now() + BOOKING_DURATION * 1000);
            setRemainingSeconds(BOOKING_DURATION);
        } catch (err) {
            console.error(err);
        }
    }

    async function handlePayment() {
        if (!booking || isExpired || payBooking.isPending) return;

        setPaymentError("");

        try {
            await payBooking.mutateAsync({
                bookingID: booking.id,
                payload: {
                    processor: "credit_card",
                    idempotency_key: bookIdempotencyKey,
                    info: {
                        number: cardNumber,
                        pin,
                    },
                },
            });

            navigate("/events/bookings");
        } catch (err) {
            setPaymentError(
                err instanceof Error ? err.message : "Payment failed."
            );
        }
    }

    return (
        <div className="mx-auto max-w-5xl space-y-6 p-4 sm:p-6">
            <div className="text-sm text-gray-500">
                <Link to="/" className="hover:text-blue-600">
                    Events
                </Link>
                <span className="mx-2">/</span>
                <span className="text-gray-700">{event.name}</span>
                <span className="mx-2">/</span>
                <span className="text-gray-900">{tier.name}</span>
            </div>

            <div>
                <h1 className="text-2xl font-bold text-gray-900">
                    Ticket details
                </h1>
                <p className="mt-1 text-sm text-gray-500">
                    Review your ticket and select the quantity you want to book.
                </p>
            </div>

            <div className="grid grid-cols-1 gap-6 lg:grid-cols-3">
                <div className="space-y-5 lg:col-span-2">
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

                    <div className="rounded-xl border border-gray-200 bg-white p-5 shadow-sm">
                        <div className="text-xs font-semibold uppercase tracking-wider text-gray-400">
                            Ticket tier #{tier.id}
                        </div>

                        <h2 className="mt-2 text-xl font-bold text-gray-900">
                            {tier.name}
                        </h2>

                        <p className="mt-3 text-sm text-gray-500">
                            {tier.description}
                        </p>

                        <div className="mt-5 grid grid-cols-2 gap-3">
                            <div className="rounded-lg bg-gray-50 p-3">
                                <div className="text-xs text-gray-400">
                                    Total seats
                                </div>
                                <div className="mt-1 text-lg font-bold text-gray-800">
                                    {tier.total_qty}
                                </div>
                            </div>

                            <div className="rounded-lg bg-green-50 p-3">
                                <div className="text-xs text-green-600">
                                    Available seats
                                </div>
                                <div className="mt-1 text-lg font-bold text-green-700">
                                    {availableSeats}
                                </div>
                            </div>
                        </div>
                    </div>
                </div>

                <div>
                    <div className="sticky top-6 rounded-xl border border-gray-200 bg-white p-5 shadow-sm">
                        {!booking ? (
                            <>
                                <h3 className="text-lg font-bold text-gray-900">
                                    Book tickets
                                </h3>

                                <p className="mt-1 text-sm text-gray-500">
                                    Select how many tickets you need.
                                </p>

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

                                <button
                                    type="button"
                                    disabled={!isAvailable || bookEvent.isPending}
                                    onClick={handleReserve}
                                    className="mt-6 w-full rounded-lg bg-blue-600 px-4 py-3 text-sm font-semibold text-white transition hover:bg-blue-700 disabled:cursor-not-allowed disabled:bg-gray-300"
                                >
                                    {bookEvent.isPending
                                        ? "Reserving tickets..."
                                        : isAvailable
                                            ? "Continue to booking"
                                            : "Sold out"}
                                </button>

                                {bookEvent.error && (
                                    <p className="mt-3 text-sm text-red-600">
                                        {bookEvent.error.message}
                                    </p>
                                )}
                            </>
                        ) : (
                            <>
                                <div className="flex items-center justify-between">
                                    <h3 className="text-lg font-bold text-gray-900">
                                        Payment
                                    </h3>

                                    <span className={`rounded-full px-3 py-1 text-xs font-bold ${isExpired
                                        ? "bg-red-100 text-red-700"
                                        : remainingSeconds <= 10
                                            ? "bg-red-100 text-red-700"
                                            : "bg-green-100 text-green-700"
                                        }`}>
                                        {isExpired ? "Expired" : `${remainingSeconds}s left`}
                                    </span>
                                </div>

                                <p className="mt-2 text-sm text-gray-500">
                                    Complete your payment before your reservation expires.
                                </p>

                                <div className="mt-5 rounded-lg bg-gray-50 p-4">
                                    <div className="text-xs text-gray-500">
                                        Reservation #{booking.id}
                                    </div>
                                    <div className="mt-1 text-xl font-bold text-gray-900">
                                        ${(totalAmount / 100).toFixed(2)}
                                    </div>
                                </div>

                                {isExpired ? (
                                    <div className="mt-5 rounded-lg bg-red-50 p-4 text-sm text-red-700">
                                        Your reservation has expired. Please reserve your tickets again.
                                    </div>
                                ) : (
                                    <>
                                        <div className="mt-5 space-y-4">
                                            <div>
                                                <label className="block text-sm font-medium text-gray-700">
                                                    Card number
                                                </label>

                                                <select
                                                    value={cardNumber}
                                                    onChange={e => setCardNumber(e.target.value)}
                                                    className="mt-2 w-full rounded-lg border border-gray-300 bg-white px-3 py-3 text-sm text-gray-900 outline-none focus:border-blue-500 focus:ring-2 focus:ring-blue-100"
                                                >
                                                    {TEST_CARDS.map(card => (
                                                        <option key={card} value={card}>
                                                            {card}
                                                        </option>
                                                    ))}
                                                </select>
                                            </div>

                                            <div>
                                                <label className="block text-sm font-medium text-gray-700">
                                                    PIN
                                                </label>

                                                <input
                                                    type="password"
                                                    inputMode="numeric"
                                                    maxLength={4}
                                                    value={pin}
                                                    onChange={e => setPin(e.target.value)}
                                                    placeholder="Enter card PIN"
                                                    className="mt-2 w-full rounded-lg border border-gray-300 px-3 py-3 text-sm outline-none focus:border-blue-500 focus:ring-2 focus:ring-blue-100"
                                                />
                                            </div>
                                        </div>

                                        {paymentError && (
                                            <p className="mt-4 rounded-lg bg-red-50 p-3 text-sm text-red-700">
                                                {paymentError}
                                            </p>
                                        )}

                                        <button
                                            type="button"
                                            disabled={payBooking.isPending || !pin || isExpired}
                                            onClick={handlePayment}
                                            className="mt-6 w-full rounded-lg bg-blue-600 px-4 py-3 text-sm font-semibold text-white transition hover:bg-blue-700 disabled:cursor-not-allowed disabled:bg-gray-300"
                                        >
                                            {payBooking.isPending ? "Processing payment..." : "Pay now"}
                                        </button>
                                    </>
                                )}
                            </>
                        )}
                    </div>
                </div>
            </div>
        </div>
    );
}