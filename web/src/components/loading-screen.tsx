type LoadingScreenProps = {
    message?: string;
};

export function LoadingScreen({ message }: LoadingScreenProps) {
    return (
        <div className="min-h-screen flex flex-col items-center justify-center gap-4">
            <div className="h-10 w-10 animate-spin rounded-full border-4 border-gray-200 border-t-blue-600" />
            <p className="text-sm font-medium text-gray-600">
                {message ? message : "Loading the application..."}
            </p>
        </div>
    );
}