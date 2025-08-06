import { useState, useEffect } from "react";
import useAuth from "../hooks/useAuth";
import Login from "../components/auth/Login";
import Register from "../components/auth/Register";
import Button from "@mui/material/Button";
import Container from "@mui/material/Container";
import Footer from "../components/profile/Footer";
import brandLogo from "../components/profile/images/brandLogo.png";
import mascot from "../components/profile/images/cornerCat.png";
import Tooltip from "@mui/material/Tooltip";
import { useNavigate } from "react-router-dom";

export default function Home() {
  const [showRegister, setShowRegister] = useState(true);
  const { user, logout } = useAuth();
  const navigate = useNavigate();

  useEffect(() => {
    if (user) {
      navigate(`/profile/${user.id}`, { replace: true });
    }
  }, [user, navigate]);

  return (
    <div className="flex flex-col justify-between">
      <div className="flex flex-1 py- 40 justify-center items-center">
        <p
          style={{
            fontWeight: 500,
            fontFamily: "Newsreader",
            fontSize: "9rem",
            color: "#C05C66",
            padding: 50,
          }}
        >
          {" "}
          Cuatro{" "}
        </p>
        <img src={brandLogo} alt="Logo" height="300" width="300" />
      </div>
      <Container maxWidth="xl ">
        <div className="min-h-[380px] flex flex-col md:flex-row">
          <div className="hidden md:flex flex-col justify-center items-start w-1/2 px-16 bg-[#FCA17D] text-white">
            <p
              style={{
                fontWeight: 400,
                fontFamily: "Nunito Sans",
                fontStyle: "sans-serif",
                fontSize: "2rem",
                color: "#FFFFFF",
              }}
            >
              Organize your work, collaborate with your team, get things done
              efficiently.
            </p>
          </div>

          <div className="flex flex-col justify-center items-center w-full md:w-1/2 bg-white ">
            <div>
              {user ? (
                <>
                  <h2>Welcome!</h2>
                  <Button variant="contained" color="primary" onClick={logout}>
                    Logout
                  </Button>
                </>
              ) : showRegister ? (
                <>
                  <Register handleRegister={() => setShowRegister(false)} />
                  <p>
                    Already have an account?{" "}
                    <Button
                      variant="text"
                      color="primary"
                      sx={{ textTransform: "capitalize" }}
                      onClick={() => setShowRegister(false)}
                    >
                      Login
                    </Button>
                  </p>
                </>
              ) : (
                <>
                  <Login />
                  <p>
                    Don't have an account?{" "}
                    <Button
                      variant="text"
                      color="primary"
                      sx={{ textTransform: "capitalize" }}
                      onClick={() => setShowRegister(true)}
                    >
                      Sign Up
                    </Button>
                  </p>
                </>
              )}
            </div>
          </div>
        </div>
      </Container>
      <Footer />
    </div>
  );
}
