import React from 'react';
import Button from "@mui/material/Button";
import Menu from '@mui/material/Menu';
import MenuItem from '@mui/material/MenuItem';
import Fade from '@mui/material/Fade';
import { useNavigate } from "react-router-dom";
import useAuth from '../hooks/useAuth';
import { apiLogout } from "../utils/api";
import SettingsIcon from '@mui/icons-material/Settings';
import LogoutIcon from '@mui/icons-material/Logout';
import IconButton from '@mui/material/IconButton';

export default function Nav() {
    const [anchorEl, setAnchorEl] = React.useState(null);
    const open = Boolean(anchorEl);
    const navigate = useNavigate();
    const { user, logout } = useAuth();

    const handleClick = (event) => {
        setAnchorEl(event.currentTarget);
    };

    const handleClose = () => {
        setAnchorEl(null);
    };



    if (!user || !user.id) return null;

    return (
        <nav className="w-full flex items-center justify-between bg-white/90 shadow-lg px-10 py-5 fixed top-0 left-0 z-20">
            <span className="text-2xl font-bold text-[#FCA17D] tracking-wide cursor-pointer"
                onClick={() => navigate(`/profile/${user.id}`)}
                style={{ userSelect: "none"}}
                title="Go to Profile">{user.username}</span>
            <div className="flex space-x-4">
                <IconButton sx={{ color: '#FCA17D' }} onClick={logout} aria-label="Logout"><LogoutIcon /></IconButton>
                <IconButton sx={{ color: '#FCA17D' }} aria-label="settings" id="fade-button"
                    aria-controls={open ? 'fade_menu' : undefined} aria-haspopup="true" aria-expanded={open ? 'true' : undefined}
                    onClick={handleClick}><SettingsIcon /></IconButton>

                <div>
                    <Menu
                        id="fade-menu"
                        anchorEl={anchorEl}
                        open={open}
                        onClose={handleClose}
                        TransitionComponent={Fade}
                        slotProps={{
                            list: {
                                'aria-labelledby': 'fade-button',
                            },
                        }}
                    >
                        <MenuItem onClick={handleClose}>User Name</MenuItem>
                        <MenuItem onClick={handleClose}>User Email Address</MenuItem>
                        <MenuItem onClick={handleClose}>Delete Account</MenuItem>
                    </Menu>
                </div>
            </div>
        </nav>
    );
}

