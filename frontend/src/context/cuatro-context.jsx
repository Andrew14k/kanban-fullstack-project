import { createContext, useState, useEffect } from "react";

const CuatroContext = createContext(null);

function CuatroProvider({ children }) {
    const [user, setUser] = useState(null);
    const [token, setToken] = useState(null);
    const [loading, setLoading] = useState(true);

    useEffect(() => {
        const storedToken = localStorage.getItem("access_token");
        let storedUser = localStorage.getItem("user");

        try {
            storedUser = storedUser && storedUser !== "undefined" ? JSON.parse(storedUser) : null;
        } catch (error) {
            console.error("Error parsing user data:", error);
            storedUser = null;
        }

        if (storedToken && storedUser) {
            setToken(storedToken);
            setUser(storedUser);
        }

        setLoading(false);
    }, []);

    const login = async (email, password) => {
        setLoading(true);
        try {
            const response = await fetch("http://localhost:8080/login", {
                method: "POST",
                headers: { "Content-Type": "application/json" },
                body: JSON.stringify({ email, password }),
            });

            if (!response.ok) {
                throw new Error("Login failed");
            }

            const data = await response.json();
            localStorage.setItem("access_token", data?.access_token);
            localStorage.setItem("user", JSON.stringify(data?.user));

            setToken(data?.access_token);
            setUser(data?.user);

            return {
                success: true,
                user: data?.user,
                access_token: data?.access_token,
                ...data
            };
        } catch (error) {
            console.error("Authentication error:", error);
        } finally {
            setLoading(false);
        }
    };

    const logout = () => {
        //some api call
        localStorage.removeItem("access_token");
        localStorage.removeItem("user");
        setToken(null);
        setUser(null);
    };

    return (
        <CuatroContext.Provider value={{ user, token, login, logout, loading }}>
            {children}
        </CuatroContext.Provider>
    );
}

export { CuatroProvider, CuatroContext };
