import { useState } from "react";
import Button from "@mui/material/Button";
import { useNavigate } from "react-router-dom";
import useAuth from "../../hooks/useAuth";

export default function Login() {
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const { login, loading } = useAuth();
  const navigate = useNavigate();

  const handleSubmit = async (e) => {
    e.preventDefault();
    setError("");

    try {
      const result = await login(email, password);
      console.log("Login result:", result);

      if (result && result.user?.id) {
        console.log("Navigating to profile with user ID:", result.user.id);
        navigate(`/profile/${result.user.id}`);
      } else {
        console.error("No user ID found in result");
        setError("Login successful but user data incomplete");
      }
    } catch (err) {
      console.error("Login error:", err);
      setError(err.message || "Login failed");
    }
  };

  return (
    <form onSubmit={handleSubmit} className="flex flex-col gap-4">
      <h2 className="text-2xl font-bold mb-2 text-[#C05C66]">Log In</h2>
      <input
        type="email"
        placeholder="Email"
        className="border rounded-md px-4 py-2"
        value={email}
        onChange={(e) => setEmail(e.target.value)}
        required
      />
      <input
        type="password"
        placeholder="Password"
        className="border rounded-md px-4 py-2"
        value={password}
        onChange={(e) => setPassword(e.target.value)}
        required
      />

      <Button 
      type="submit" 
      variant="contained"
        sx={{
          backgroundColor: "#FCA17D",
          color: "fff",
          fontWeight: "bold",
          textTransform: "none",
          "&:hover": { backgroundColor: "1e40af" },
        }}
       disabled={loading}>
        {loading ? "Logging in..." : "Log In"}
      </Button>

      {error && <p className="text-red-500">{error}</p>}
    </form>
  );
}
