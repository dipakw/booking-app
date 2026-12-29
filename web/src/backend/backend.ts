const API_BASE_URL = `${import.meta.env.VITE_API_BASE_URL}`;
const USER_STORAGE_KEY = "ticketing-user-id";

// Types
export interface User {
    id: number;
    name: string;
}

export interface TicketTier {
    id: number;
    name: string;
    description: string;
    price_usd_cents: number;
    total_qty: number;
    reserved_qty: number;
    sold_qty: number;
}

export interface EventDetail {
    id: number;
    name: string;
    description: string;
}

export interface TicketTier {
    id: number;
    name: string;
    description: string;
    price_usd_cents: number;
    total_qty: number;
    reserved_qty: number;
    sold_qty: number;
}

export interface TicketDetail {
    event: EventDetail;
    tier: TicketTier;
}

export interface Event {
    id: number;
    name: string;
    description: string;
    starts_at: string;
    tiers: TicketTier[];
}

export interface Booking {
    id: number;
    user_id: number;
    event_id: number;
    ticket_tier_id: number;
    quantity: number;
    status: string;
    total_amount_cents: number;
    idempotency_key: string;
    note: string;
    expired?: boolean;
    created_at: string;
    updated_at: string;
    expires_at: string;
}

export interface BookingsResponse {
    items: Booking[];
    total_items: number;
    total_pages: number;
    current_page: number;
}

export interface PaymentPayload {
    processor: string;
    info: Record<string, unknown>;
    idempotency_key: string;
}

// API Error
export class APIError extends Error {
    public status: number;
    public data?: unknown;

    constructor(
        status: number,
        message: string,
        data?: unknown
    ) {
        super(message);

        this.name = "APIError";
        this.status = status;
        this.data = data;
    }
}

// HTTP Client
async function request<T>(
    path: string,
    options: RequestInit = {}
): Promise<T> {
    const userID = localStorage.getItem(USER_STORAGE_KEY);

    const headers = new Headers(options.headers);

    headers.set("Accept", "application/json");

    if (options.body) {
        headers.set("Content-Type", "application/json");
    }

    if (userID) {
        headers.set("Authorization", `Bearer ${userID}`);
    }

    const response = await fetch(`${API_BASE_URL}${path}`, {
        ...options,
        headers,
    });

    const text = await response.text();

    let data: unknown;

    try {
        data = text ? JSON.parse(text) : null;
    } catch {
        data = text;
    }

    if (!response.ok) {
        const message =
            typeof data === "object" &&
                data !== null &&
                "error" in data
                ? String(data.error)
                : `Request failed with status ${response.status}`;

        throw new APIError(response.status, message, data);
    }

    return data as T;
}

// API Methods
export const backend = {
    // Users
    getUsers(): Promise<User[]> {
        return request("/users");
    },

    getMe(): Promise<User> {
        return request("/users/me");
    },

    // Events
    getEvents(): Promise<Event[]> {
        return request("/events");
    },

    // Ticket tiers
    getTicketDetail(
        eventID: number,
        tierID: number
    ): Promise<TicketDetail> {
        return request(
            `/events/${eventID}/tickets/tier/${tierID}`
        );
    },

    // Bookings
    bookEvent(
        eventID: number,
        tierID: number,
        quantity: number,
        idempotencyKey: string,
    ): Promise<Booking> {
        return request(
            `/events/${eventID}/tickets/tier/${tierID}/book`,
            {
                method: "POST",
                body: JSON.stringify({
                    qty: quantity,
                    idempotency_key: idempotencyKey
                }),
            }
        );
    },

    getBookings(): Promise<BookingsResponse> {
        return request("/events/bookings");
    },

    // Payments
    makePayment(
        bookingID: number,
        payload: PaymentPayload
    ): Promise<unknown> {
        return request(
            `/events/bookings/${bookingID}/payment`,
            {
                method: "POST",
                body: JSON.stringify(payload),
            }
        );
    },
};
