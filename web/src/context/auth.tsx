import { createContext, useContext } from "react";

export type User = {
    id: number;
    name: string;
};

type AuthContextType = {
    user: User;
};

const AuthContext = createContext<AuthContextType | null>(null);

export function AuthProvider({
    user,
    children,
}: {
    user: User;
    children: React.ReactNode;
}) {
    return (
        <AuthContext.Provider value={{ user }}>
            {children}
        </AuthContext.Provider>
    );
}

export function useAuth() {
    const context = useContext(AuthContext);

    if (context == null) {
        throw new Error("useAuth must be used within an AuthProvider");
    }

    return context;
}