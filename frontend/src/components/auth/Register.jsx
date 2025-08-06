import { useState } from "react";
import Button from "@mui/material/Button";
import { apiPost } from "../../utils/api";

export default function Register({ handleRegister }) {
  const [username, setUsername] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");

  const fetchUserData = async () => {
    setLoading(true);
    setError("");
    try {
      const data = await apiPost("http://localhost:8080/register", {
        username,
        email,
        password,
      }, "POST");


      handleRegister();
    } catch (err) {
      console.error("Registration error:", err);

      setError(err.message);
    } finally {
      setLoading(false);
    }
  };

  const handleSubmit = (e) => {
    e.preventDefault();
    fetchUserData();
  };

  return (
    <form onSubmit={handleSubmit} className="flex flex-col gap-4">
      <h2 className="text-2xl font-bold mb-2 text-[#C05C66]">Sign Up</h2>
      <input
        type="text"
        placeholder="Username"
        className="border rounded-md px-4 py-2"
        value={username}
        onChange={(e) => setUsername(e.target.value)}
        required
      />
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
      >
        Sign Up
      </Button>
    </form>
  );
}
