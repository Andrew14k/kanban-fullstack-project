import { Navigate } from "react-router-dom";
import useAuth from "../hooks/useAuth";

export default function ValidateUser({ children }) {
  const { user } = useAuth();

  return user ? children : <Navigate to="/" replace />;
}
