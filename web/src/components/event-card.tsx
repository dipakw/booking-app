import { TicketTierCard } from "./ticket-tier-card";

type TicketTier = {
    id: number;
    name: string;
    description: string;
    price_usd_cents: number;
    total_qty: number;
    reserved_qty: number;
    sold_qty: number;
};

type Props = {
    event: {
        id: number;
        name: string;
        description: string;
        tiers: TicketTier[];
    };
};

export function EventCard({ event }: Props) {
    return (
        <div className="overflow-hidden rounded-xl border border-gray-200 bg-white shadow-sm">
            {/* Event header */}
            <div className="border-b border-gray-100 bg-gray-50 px-5 py-4">
                <div className="flex items-start justify-between gap-4">
                    <div>
                        <div className="text-xs font-medium uppercase tracking-wider text-gray-400">
                            Event #{event.id}
                        </div>

                        <h2 className="mt-1 text-lg font-semibold text-gray-900">
                            {event.name}
                        </h2>

                        {event.description && (
                            <p className="mt-1 text-sm text-gray-500">
                                {event.description}
                            </p>
                        )}
                    </div>

                    <span className="shrink-0 rounded-full bg-blue-50 px-3 py-1 text-xs font-semibold text-blue-700">
                        {event.tiers.length} Tiers
                    </span>
                </div>
            </div>

            {/* Ticket tiers */}
            <div className="p-5">
                <h3 className="mb-3 text-sm font-semibold text-gray-700">
                    Ticket Tiers
                </h3>

                {event.tiers.length === 0 ? (
                    <p className="rounded-lg border border-dashed border-gray-200 px-4 py-6 text-center text-sm text-gray-400">
                        No ticket tiers available.
                    </p>
                ) : (
                    <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3">
                        {event.tiers.map((tier) => (
                            <TicketTierCard
                                key={tier.id}
                                eventID={event.id}
                                tier={tier}
                            />
                        ))}
                    </div>
                )}
            </div>
        </div>
    );
}