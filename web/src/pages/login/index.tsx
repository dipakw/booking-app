import { useState } from "react";
import { useNavigate } from "react-router";

type User = {
    id: number;
    name: string;
};

const users: User[] = [
    { id: 1, name: "John Doe" },
];

export default function PageLogin() {
    const navigate = useNavigate();

    const [userID, setUserID] = useState<string>(
        users.length > 0 ? String(users[0].id) : ""
    );

    function handleLogin() {
        if (!userID) return;

        localStorage.setItem("ticketing-user-id", userID);

        navigate("/");
    }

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
                            className="w-full rounded-lg border border-gray-300 bg-white px-4 py-3 text-sm text-gray-900 outline-none focus:border-blue-500 focus:ring-2 focus:ring-blue-100"
                        >
                            {users.map((user) => (
                                <option key={user.id} value={user.id}>
                                    {user.name}
                                </option>
                            ))}
                        </select>
                    </div>

                    <button
                        type="button"
                        onClick={handleLogin}
                        disabled={!userID}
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