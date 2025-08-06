import React, { useState } from "react";
import { useNavigate } from "react-router-dom";
import {
  Button,
  Popover,
  Dialog,
  DialogTitle,
  DialogContent,
  DialogActions,
  TextField,
  Typography
} from "@mui/material";
import { apiPost } from "../../utils/api";
import PersonAddIcon from '@mui/icons-material/PersonAdd';
import Tooltip from '@mui/material/Tooltip';
import IconButton from '@mui/material/IconButton';



export default function InviteUSer() {
  const [popoverAnchor, setPopoverAnchor] = useState(null);
  const openPopover = Boolean(popoverAnchor);

  const handlePopoverClick = (event) => {
    setPopoverAnchor(event.currentTarget);
  };

  const handlePopoverClose = () => {
    setPopoverAnchor(null);
  };

  const [isDialogOpen, setIsDialogOpen] = useState(false);
  const [userName, setUserName] = useState("");
  const [boardName, setBoardName] = useState("");

  const handleOpenAddTask = () => setIsDialogOpen(true);
  const handleCloseAddTask = () => {
    setIsDialogOpen(false);
    setUserName("");
    setBoardName("");
  };

  const handleCreateTask = (e) => {
    e.preventDefault();
    if (boardTitle.trim()) {
      const newTask = {
        id: Date.now(),
        title: boardTitle.trim(),
        description: boardDesc.trim()
      };
      handleCloseAddTask();
    }
  };

  const handleAddUser = async (email, boardID) => {
  try {
    await apiPost(`/profile/${boardID}/users`, { email});
  } catch (err) {
    console.error("Failed to add user:", err.message);
  }
};

  return (
    <div>
      <div>
   <Tooltip 
   title="Invite a User"
        arrow
  placement="bottom"
  componentsProps={{
    tooltip: {
      sx: {
        fontSize: '0.9rem', 
        backgroundColor: '#F6B89E',
        color: '#fff',
        borderRadius: 1,
        padding: '8px 8px',
      },
    },
    arrow: {
      sx: {
        color: '#F6B89E', 
      },
    },
  }}>
      <IconButton
  variant=""
  onClick={() => {
    handleOpenAddTask();
    handlePopoverClick();
  }}
    sx={{
   width: 50,
    height: 50,
    mt: 2,
    borderRadius: 3,
    color: '#FFFFFF',
    backgroundColor: '#F6B89E',
    textTransform: 'none',
    boxShadow: '0 4px 10px rgba(0, 0, 0, 0.1)',
    transition: '0.3s',
    '&:hover': {
      backgroundColor: '#F88B69',
      boxShadow: '0 6px 14px rgba(0, 0, 0, 0.15)',
    },
  }}
>
<PersonAddIcon/></IconButton></Tooltip>


        <Popover
          id="add-task-popover"
          open={openPopover}
          anchorEl={popoverAnchor}
          onClose={handlePopoverClose}
          anchorOrigin={{ vertical: "bottom", horizontal: "center" }}
          transformOrigin={{ vertical: "top", horizontal: "center" }}
        >
          <Typography sx={{ p: 2 }}>Quick Access Menu</Typography>
        </Popover>

        <Dialog open={isDialogOpen} onClose={handleCloseAddTask}>
          <DialogTitle>Invite New User</DialogTitle>
          <DialogContent>
            <TextField
              autoFocus
              label="User Email Address"
              fullWidth
              value={userName}
              onChange={(e) => setUserName(e.target.value)}
              required
              sx={{ mb: 2 }}
            />
            <TextField
              label="Board Name/ID"
              fullWidth
              value={boardName}
              onChange={(e) => setBoardName(e.target.value)}
              required
              minRows={2}
            />
          </DialogContent>
          <DialogActions>
            <Button onClick={handleCloseAddTask} color="secondary">
              Cancel
            </Button>
            <Button
              onClick={handleAddUser}
              variant="contained"
              disabled={!userName.trim()}
            >
              Invite
            </Button>
          </DialogActions>
        </Dialog>
      </div>
    </div>
  );
}