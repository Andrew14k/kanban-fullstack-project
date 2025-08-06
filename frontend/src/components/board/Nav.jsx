import Button from "@mui/material/Button";
import { useNavigate } from "react-router-dom";
import { apiLogout } from "../../utils/api";
import "./../../App.css";

export default function Nav({ profileName, onProfile, onLogout }) {
  const navigate = useNavigate();
  const handleLogout = async () => {
    try {
      await apiLogout();
      navigate("/");
    } catch (err) {
      console.error("logout failed:", err);
    }
  };

  return (
    <nav className="w-full flex items-center justify-between bg-white/90 shadow-lg px-10 py-5 fixed top-0 left-0 z-20">
      <div
        sx={{
          fontFamily: "Host Grotesk",
          fontWeight: 500,
        }}
        className="text-2xl font-bold text-orange-600 tracking-wide"
      >
        {profileName}
      </div>
      <div className="flex space-x-4">
        <Button
          variant="outlined"
          color="primary"
          onClick={() => navigate("/profile/:userId")}
          style={{
            textTransform: "none",
          }}
          sx={{
            "&:active": {
              backgroundColor: "rgba(234, 88, 12, 0.1)",
              border: "1px solid rgb(234 88 12)",
            },
            "&: hover": {
              backgroundColor: "rgba(234, 88, 12, 0.1)",
              border: "1px solid rgb(234 88 12)",
            },
            color: "rgb(234 88 12)",
            border: "1px solid rgb(234 88 12)",
          }}
        >
          Profile
        </Button>
        <Button
          variant="outlined"
          color="primary"
          onClick={handleLogout}
          style={{ textTransform: "none" }}
          sx={{
            "&:active": {
              backgroundColor: "rgba(234, 88, 12, 0.1)",
              border: "1px solid rgb(234 88 12)",
            },
            "&: hover": {
              backgroundColor: "rgba(234, 88, 12, 0.1)",
              border: "1px solid rgb(234 88 12)",
            },
            color: "rgb(234 88 12)",
            border: "1px solid rgb(234 88 12)",
          }}
        >
          Logout
        </Button>
      </div>
    </nav>
  );
}
