import Nav from "./Nav";
import { Outlet } from "react-router-dom";

export default function Layout() {
    return (
        <div>
            <Nav />
            <div style={{ paddingTop: 88 }}>
                <Outlet />
            </div>
        </div>
    )
}