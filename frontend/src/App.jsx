import { BrowserRouter, Routes, Route, Link } from "react-router-dom";
import Home from "./pages/Home";
import Profile from "./pages/Profile";
import Board from "./pages/Board";
import { CuatroProvider } from "./context/cuatro-context.jsx";
import ValidateUser from "./components/ValidateUser.jsx";
import error404 from "./components/profile/images/error-404.jpg";
import Layout from "./layout/Layout.jsx";

import "./App.css";

function App() {
  return (
    <BrowserRouter>
      <CuatroProvider>
        <Routes>
          <Route path="/" element={<Home />} />
          <Route element={<Layout />}>
            <Route
              path="/profile/:userID"
              element={
                <ValidateUser>
                  <Profile />
                </ValidateUser>
              }
            />
            <Route
              path="/:userID/board/:boardID"
              element={
                <ValidateUser>
                  <Board />
                </ValidateUser>
              }
            />
          </Route>
          {/* <Route
            path="/board/:boardID"
            element={
              <ValidateUser>
                <Board />
              </ValidateUser>
            }
          /> */}
          <Route
            path="*"
            element={
              <div
                style={{
                  textAlign: "center",
                  marginTop: "3rem",
                  color: "black",
                }}
              >
                <img src={error404} alt="error-404" />
                <h2>Error 404 - Page Not Found</h2>
                <p>The page you're looking for doesn't exist.</p>
                <Link
                  to="/"
                  style={{ color: "#1e3a8a", textDecoration: "underline" }}
                >
                  Go back to Home
                </Link>
              </div>
            }
          />{" "}
        </Routes>
      </CuatroProvider>
    </BrowserRouter>
  );
}

export default App;
