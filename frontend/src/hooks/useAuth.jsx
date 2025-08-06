import { useContext } from "react";
import { CuatroContext } from "../context/cuatro-context";

export default function useAuth() {
    return useContext(CuatroContext);
}
