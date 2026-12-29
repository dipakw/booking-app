import { Link } from "react-router";

type Props = {
    eventID: number;
    tier: {
        id: number;
        name: string;
        description: string;
        price_usd_cents: number;
        total_qty: number;
        reserved_qty: number;
        sold_qty: number;
    };
};

export function TicketTierCard({ eventID, tier }: Props) {
    const availableSeats = Math.max(
        0,
        tier.total_qty - tier.reserved_qty - tier.sold_qty
    );

    const isAvailable = availableSeats > 0;

    return (
        <Link
            to={`/events/${eventID}/tickets/tiers/${tier.id}`}
            className="block w-full rounded-xl border border-gray-200 bg-white p-4 text-left transition hover:border-blue-400 hover:bg-blue-50/40 hover:shadow-md focus:outline-none focus:ring-2 focus:ring-blue-500"
        >
            <div className="flex items-start justify-between gap-3">
                <div className="min-w-0">
                    <h4 className="font-semibold text-gray-900">
                        {tier.name}
                    </h4>

                    <p className="mt-1 text-xs text-gray-400">
                        Tier #{tier.id}
                    </p>
                </div>

                <span className="shrink-0 rounded-md bg-blue-50 px-2 py-1 text-xs font-medium text-blue-700">
                    ${(tier.price_usd_cents / 100).toFixed(2)}
                </span>
            </div>

            {tier.description && (
                <p className="mt-3 text-sm text-gray-500">
                    {tier.description}
                </p>
            )}

            <div className="mt-5 flex items-center justify-between border-t border-gray-100 pt-3">
                <span className="text-sm text-gray-500">
                    Available seats
                </span>

                {isAvailable ? (
                    <span className="rounded-full border border-green-300 bg-green-100 px-3 py-1 text-xs font-bold text-green-800">
                        ● {availableSeats} seats available
                    </span>
                ) : (
                    <span className="rounded-full border border-red-300 bg-red-100 px-3 py-1 text-xs font-bold text-red-800">
                        ● Sold out
                    </span>
                )}
            </div>
        </Link>
    );
}