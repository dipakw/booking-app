type ErrorScreenProps = {
    message: string;
};

export function ErrorScreen({ message }: ErrorScreenProps) {
    return (
        <div className="min-h-screen flex flex-col items-center justify-center gap-3 px-4">
            <div className="flex h-14 w-14 items-center justify-center rounded-full bg-red-100">
                <svg
                    className="h-7 w-7 text-red-600"
                    fill="none"
                    viewBox="0 0 24 24"
                    stroke="currentColor"
                    strokeWidth={2}
                >
                    <path
                        strokeLinecap="round"
                        strokeLinejoin="round"
                        d="M12 9v3m0 4h.01M10.29 3.86L1.82 18a2 2 0 001.71 3h16.94a2 2 0 001.71-3L13.71 3.86a2 2 0 00-3.42 0z"
                    />
                </svg>
            </div>

            <h2 className="text-lg font-semibold text-gray-900">
                Something went wrong
            </h2>

            <p className="max-w-md text-center text-sm text-gray-600">
                {message}
            </p>
        </div>
    );
}