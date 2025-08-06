import React, { useState } from "react";
import {
  Button,
  Popover,
  Dialog,
  DialogTitle,
  DialogContent,
  DialogActions,
  TextField,
  Typography,
} from "@mui/material";
import useAuth from "../../hooks/useAuth";
import AddToPhotosIcon from "@mui/icons-material/AddToPhotos";
import Tooltip from "@mui/material/Tooltip";
import IconButton from "@mui/material/IconButton";

export default function CreateBoard(props) {
  const { createBoard } = props;
  const [popoverAnchor, setPopoverAnchor] = useState(null);
  const openPopover = Boolean(popoverAnchor);

  const handlePopoverClick = (event) => {
    setPopoverAnchor(event.currentTarget);
  };

  const handlePopoverClose = () => {
    setPopoverAnchor(null);
  };

  const [isDialogOpen, setIsDialogOpen] = useState(false);
  const [boardTitle, setBoardTitle] = useState("");
  const [boardDesc, setBoardDesc] = useState("");
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);


  const { user } = useAuth();
  const handleOpenAddTask = () => setIsDialogOpen(true);

  const handleCloseAddTask = () => {
    setIsDialogOpen(false);
    setBoardTitle("");
    setError("");
  };

  const handleCreateBoard = async (e) => {
    e.preventDefault();
    setError("");
    if (!boardTitle.trim()) return;

    if (!user || !user.id) {
      setError("You must be logged in to create a board.");
      return;
    }

    setLoading(true);
    try {
      await createBoard(e, boardTitle, handleCloseAddTask);
    } catch (err) {
      setError(err.message || "Failed to create board");
    } finally {
      setLoading(false);
    }
  };

  return (
    <div>
      <Tooltip
        title="Add a Board"
        arrow
        placement="bottom"
        slotProps={{
          tooltip: {
            sx: {
              fontSize: "0.9rem",
              backgroundColor: "#F6B89E",
              color: "#fff",
              borderRadius: 1,
              padding: "8px 8px",
            },
          },
          arrow: {
            sx: {
              color: "#F6B89E",
            },
          },
        }}
      >
        <IconButton
          onClick={(e) => {
            handleOpenAddTask();
            handlePopoverClick(e);
          }}
          sx={{
            width: 50,
            height: 50,
            mt: 2,
            borderRadius: 3,
            color: "#FFFFFF",
            backgroundColor: "#F6B89E",
            textTransform: "none",
            boxShadow: "0 4px 10px rgba(0, 0, 0, 0.1)",
            transition: "0.3s",
            "&:hover": {
              backgroundColor: "#F88B69",
              boxShadow: "0 6px 14px rgba(0, 0, 0, 0.15)",
            },
          }}
        >
          {" "}
          <AddToPhotosIcon />
        </IconButton>
      </Tooltip>

      <Popover
        id="add-task-popover"
        open={openPopover}
        anchorEl={popoverAnchor}
        onClose={handlePopoverClose}
        anchorOrigin={{ vertical: "bottom", horizontal: "center" }}
        transformOrigin={{ vertical: "top", horizontal: "center" }}
      ></Popover>

      <Dialog open={isDialogOpen} onClose={handleCloseAddTask}>
        <DialogTitle>Add a new Board</DialogTitle>
        <DialogContent>
          <TextField
            autoFocus
            label="Board Title"
            fullWidth
            value={boardTitle}
            onChange={(e) => setBoardTitle(e.target.value)}
            required
            sx={{ mb: 2 }}
            disabled={loading}
          />

          {error && (
            <Typography color="error" sx={{ mt: 1 }}>
              {error}
            </Typography>
          )}
        </DialogContent>
        <DialogActions>
          <Button
            onClick={handleCloseAddTask}
            color="secondary"
            disabled={loading}
          >
            Cancel
          </Button>
          <Button
            onClick={handleCreateBoard}
            variant="contained"
            disabled={!boardTitle.trim() || loading}
          >
            {loading ? "Creating..." : "Create"}
          </Button>
        </DialogActions>
      </Dialog>
    </div>
  );
}
