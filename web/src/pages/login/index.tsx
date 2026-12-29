
import { useState, useEffect } from "react";
import { backend } from "../../backend";

export default function PageLogin() {
    const {
        data: users,
        isLoading,
        isError,
        error,
        refetch,
    } = backend.useUsers();

    const [userID, setUserID] = useState("");

    // Select the first available user by default.
    useEffect(() => {
        if (users && users.length > 0) {
            setUserID((current) => {
                // Preserve selection if it still exists.
                if (users.some((user) => String(user.id) === current)) {
                    return current;
                }

                return String(users[0].id);
            });
        }
    }, [users]);

    function handleLogin() {
        if (!userID) return;
        localStorage.setItem("ticketing-user-id", userID);
        document.location.href = "/";
    }

    const selectedUserExists = users?.some(
        (user) => String(user.id) === userID
    );

    return (
        <div className="min-h-screen flex items-center justify-center bg-gray-100 px-4">
            <div className="w-full max-w-md rounded-xl bg-white p-8 shadow-lg">

                {/* Header */}
                <div className="mb-8 text-center">
                    <h1 className="text-3xl font-bold text-gray-900">
                        Ticketing
                    </h1>

                    <p className="mt-2 text-sm text-gray-500">
                        Select a user to continue
                    </p>
                </div>

                {/* Login Form */}
                <div className="space-y-5">
                    <div>
                        <label
                            htmlFor="user"
                            className="mb-2 block text-sm font-medium text-gray-700"
                        >
                            Select User
                        </label>

                        <select
                            id="user"
                            value={userID}
                            onChange={(e) => setUserID(e.target.value)}
                            disabled={isLoading || isError || !users?.length}
                            className="w-full rounded-lg border border-gray-300 bg-white px-4 py-3 text-sm text-gray-900 outline-none focus:border-blue-500 focus:ring-2 focus:ring-blue-100 disabled:cursor-not-allowed disabled:bg-gray-100"
                        >
                            {!users?.length && (
                                <option value="">
                                    {isLoading
                                        ? "Loading users..."
                                        : "No users available"}
                                </option>
                            )}

                            {users?.map((user) => (
                                <option key={user.id} value={user.id}>
                                    {user.name}
                                </option>
                            ))}
                        </select>
                    </div>

                    {/* Loading */}
                    {isLoading && (
                        <div className="flex items-center justify-center gap-2 text-sm text-gray-500">
                            <div className="h-4 w-4 animate-spin rounded-full border-2 border-gray-300 border-t-blue-600" />
                            Loading available users...
                        </div>
                    )}

                    {/* Error */}
                    {isError && (
                        <div className="rounded-lg bg-red-50 p-3 text-sm text-red-700">
                            <p>
                                Failed to load users.
                            </p>

                            <p className="mt-1 text-xs text-red-500">
                                {error instanceof Error
                                    ? error.message
                                    : "Something went wrong."}
                            </p>

                            <button
                                type="button"
                                onClick={() => refetch()}
                                className="mt-2 font-semibold underline"
                            >
                                Try again
                            </button>
                        </div>
                    )}

                    {/* Empty state */}
                    {!isLoading && !isError && users?.length === 0 && (
                        <p className="text-sm text-gray-500">
                            No users have been registered yet.
                        </p>
                    )}

                    <button
                        type="button"
                        onClick={handleLogin}
                        disabled={
                            isLoading ||
                            isError ||
                            !userID ||
                            !selectedUserExists
                        }
                        className="w-full rounded-lg bg-blue-600 px-4 py-3 text-sm font-semibold text-white transition-colors hover:bg-blue-700 disabled:cursor-not-allowed disabled:opacity-50"
                    >
                        Login
                    </button>
                </div>

                <p className="mt-6 text-center text-xs text-gray-400">
                    Development mode · Mock authentication
                </p>
            </div>
        </div>
    );
}
