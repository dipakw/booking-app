import { Link, Outlet } from "react-router";
import { useAuth } from "../../context/auth";

type MenuItem = {
    label: string;
    path: string;
};

type LayoutBasicProps = {
    menu: MenuItem[];
};

const logout = () => {
    localStorage.removeItem("ticketing-user-id");
    document.location.href = "/login";
}

export default function LayoutBasic({ menu }: LayoutBasicProps) {
    const { user } = useAuth();

    return (
        <div className="min-h-screen flex flex-col bg-gray-50">
            {/* Top Navigation */}
            <header className="bg-white border-b border-gray-200">
                <div className="max-w-7xl mx-auto px-6 h-16 flex items-center justify-between">

                    {/* Left: App Name + Menu */}
                    <div className="flex items-center gap-10">
                        <Link to="/" className="text-xl font-bold text-gray-900">
                            Ticketing
                        </Link>

                        <nav className="flex items-center gap-6">
                            {menu.map((item) => (
                                <Link
                                    key={item.path}
                                    to={item.path}
                                    className="text-sm font-medium text-gray-600 hover:text-gray-900 transition-colors"
                                >
                                    {item.label}
                                </Link>
                            ))}
                        </nav>
                    </div>

                    {/* Right: User */}
                    <div className="flex items-center gap-4">
                        <span className="text-sm font-medium text-gray-700">
                            {user.name} (#{user.id})
                        </span>

                        <button
                            type="button"
                            className="text-sm font-medium text-red-600 hover:text-red-700 transition-colors"
                            onClick={logout}
                        >
                            Sign out
                        </button>
                    </div>

                </div>
            </header>

            {/* Page Body */}
            <main className="flex-1 w-full max-w-7xl mx-auto p-6">
                <Outlet />
            </main>
        </div>
    );
}