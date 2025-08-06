import React from 'react';
import Button from "@mui/material/Button";
import Menu from '@mui/material/Menu';
import MenuItem from '@mui/material/MenuItem';
import Fade from '@mui/material/Fade';
import { useNavigate } from "react-router-dom";
import { apiLogout } from "../../utils/api";
import { useState } from "react";
import {
  Dialog,
  DialogTitle,
  DialogContent,
  DialogActions,
  TextField,
  Typography
} from "@mui/material";


export default function Nav({ profileName, onLogout }) {
  const navigate = useNavigate();

  const [anchorEl, setAnchorEl] = useState(null);
  const open = Boolean(anchorEl);

  const [isDialogOpen, setIsDialogOpen] = useState(false);
  const [isDeleteDialogOpen, setIsDeleteDialogOpen] = useState(false);
  const [currentPassword, setCurrentPassword] = useState("");
  const [newPassword, setNewPassword] = useState("");
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);

  const handleMenuClick = (event) => setAnchorEl(event.currentTarget);
  const handleMenuClose = () => setAnchorEl(null);

  const handleOpenChangePassword = () => {
    setIsDialogOpen(true);
    handleMenuClose();
  };

  const handleCloseDialog = () => {
    setIsDialogOpen(false);
    setCurrentPassword("");
    setNewPassword("");
    setError("");
  };

  const handleChangePassword = async () => {
    if (!currentPassword || !newPassword) {
      setError("Both fields are required.");
      return;
    }

    setLoading(true);
    try {
      // Replace with actual API call
      console.log("Changing password:", { currentPassword, newPassword });
      handleCloseDialog();
    } catch (err) {
      setError("Failed to change password.");
    } finally {
      setLoading(false);
    }
  };

    const handleOpenDeleteDialog = () => {
    setIsDeleteDialogOpen(true);
    handleMenuClose();
  };

  const handleCloseDeleteDialog = () => setIsDeleteDialogOpen(false);

  const handleDeleteAccount = async () => {
    try {
      // Replace with real API call
      console.log("Deleting account...");
      navigate("/  ");
    } catch (err) {
      console.error("Failed to delete account");
    }
  };

  
  return (
    <nav className="w-full flex items-center justify-between bg-white/90 shadow-lg px-10 py-5 fixed top-0 left-0 z-20">
      <div className="text-2xl font-bold fontFamily-nunito text-[#C05C66] tracking-wide">Cuatro</div>
      <div className="flex space-x-4">
        <Button
          variant="outlined"
          color="primary"
          onClick={handleLogout}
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
        
          Logout
        </Button>
        <div>
          <Button
            variant="outlined"
            color="primary"
            id="fade-button"
            aria-controls={open ? 'fade-menu' : undefined}
            aria-haspopup="true"
            aria-expanded={open ? 'true' : undefined}
            onClick={handleMenuClick}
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
            Settings
          </Button>
          <Menu
            id="fade-menu"
            anchorEl={anchorEl}
            open={open}
            onClose={handleMenuClose}
            TransitionComponent={Fade}
          >
            <MenuItem disabled>user@emailaddress.com</MenuItem>
            <MenuItem onClick={handleOpenChangePassword}>Change Password</MenuItem>
            <MenuItem onClick={handleOpenDeleteDialog}>Delete Account</MenuItem>
          </Menu>
        </div>
      </div>

      <Dialog open={isDialogOpen} onClose={handleCloseDialog}>
        <DialogTitle>Change Password</DialogTitle>
        <DialogContent>
          <TextField
            autoFocus
            label="Current Password"
            fullWidth
            type="password"
            value={currentPassword}
            onChange={(e) => setCurrentPassword(e.target.value)}
            required
            sx={{ mb: 2 }}
          />
          <TextField
            label="New Password"
            fullWidth
            type="password"
            value={newPassword}
            onChange={(e) => setNewPassword(e.target.value)}
            helperText="Must include a number, lowercase, uppercase, and symbol"
          />
          {error && <Typography color="error" sx={{ mt: 1 }}>{error}</Typography>}
        </DialogContent>
        <DialogActions>
          <Button onClick={handleCloseDialog} color="secondary">Cancel</Button>
          <Button
            onClick={handleChangePassword}
            variant="contained"
            disabled={loading || !currentPassword.trim()}
          >
            {loading ? "Submitting..." : "Submit"}
          </Button>
        </DialogActions>
      </Dialog>

        <Dialog open={isDeleteDialogOpen} onClose={handleCloseDeleteDialog}>
        <DialogTitle>Are you sure?</DialogTitle>
        <DialogContent>
          <Typography>
            Are you sure you want to delete your account? This action is irreversible.
          </Typography>
        </DialogContent>
        <DialogActions>
          <Button onClick={handleCloseDeleteDialog} color="primary">
            Cancel
          </Button>
          <Button onClick={handleDeleteAccount} color="error" variant="contained">
            Yes, Delete
          </Button>
        </DialogActions>
      </Dialog>
    </nav>
  );
}
