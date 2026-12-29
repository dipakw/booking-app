
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";

import { backend } from "./backend";

// --------------------------------
// Query Keys
// --------------------------------
export const queryKeys = {
    users: ["users"] as const,
    loggedInProfile: ["users", "me"] as const,

    events: ["events"] as const,

    ticketDetail: (eventID: number, tierID: number) =>
        ["events", eventID, "tiers", tierID] as const,

    bookings: ["bookings"] as const,
};

// --------------------------------
// Users
// --------------------------------
function useUsers() {
    return useQuery({
        queryKey: queryKeys.users,
        queryFn: backend.getUsers,
    });
}

function useLoggedInProfile() {
    return useQuery({
        queryKey: queryKeys.loggedInProfile,
        queryFn: backend.getMe,
    });
}

// --------------------------------
// Events
// --------------------------------
function useEvents() {
    return useQuery({
        queryKey: queryKeys.events,
        queryFn: backend.getEvents,
    });
}

// --------------------------------
// Tickets
// --------------------------------
function useTicketDetail(
    eventID: number,
    tierID: number
) {
    return useQuery({
        queryKey: queryKeys.ticketDetail(eventID, tierID),
        queryFn: () => backend.getTicketDetail(eventID, tierID),
        enabled: eventID > 0 && tierID > 0,
        staleTime: 0,
    });
}

// --------------------------------
// Bookings
// --------------------------------
function useBookings() {
    return useQuery({
        queryKey: queryKeys.bookings,
        queryFn: backend.getBookings,
        staleTime: 0,
    });
}

function useBookEvent() {
    const queryClient = useQueryClient();

    return useMutation({
        mutationFn: ({
            eventID,
            tierID,
            quantity,
            idempotencyKey
        }: {
            eventID: number;
            tierID: number;
            quantity: number;
            idempotencyKey: string,
        }) =>
            backend.bookEvent(eventID, tierID, quantity, idempotencyKey),

        onSuccess: () => {
            queryClient.invalidateQueries({
                queryKey: queryKeys.bookings,
            });

            queryClient.invalidateQueries({
                queryKey: queryKeys.events,
            });
        },
    });
}

// --------------------------------
// Payments
// --------------------------------
function useMakePayment() {
    const queryClient = useQueryClient();

    return useMutation({
        mutationFn: ({
            bookingID,
            payload,
        }: {
            bookingID: number;
            payload: Parameters<typeof backend.makePayment>[1];
        }) =>
            backend.makePayment(bookingID, payload),

        onSuccess: () => {
            queryClient.invalidateQueries({
                queryKey: queryKeys.bookings,
            });
        },
    });
}

export const hooks = {
    useUsers,
    useLoggedInProfile,
    useEvents,
    useTicketDetail,
    useBookings,
    useBookEvent,
    useMakePayment,
}