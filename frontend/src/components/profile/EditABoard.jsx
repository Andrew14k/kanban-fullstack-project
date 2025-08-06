import React, { useState } from "react";
import { Button, Dialog, DialogTitle, DialogContent, DialogActions, TextField } from "@mui/material";
import { apiDelete} from "../../utils/api";
import EditDocumentIcon from '@mui/icons-material/EditDocument';
import Tooltip from '@mui/material/Tooltip';
import IconButton from '@mui/material/IconButton';


//DELETE --> /boards/id


export default function EditABoard() {
  const [isDialogOpen, setIsDialogOpen] = useState(false);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [boards, setBoards] = useState([]); 

  const handleOpenDialog = () => setIsDialogOpen(true);
  const handleCloseDialog = () => setIsDialogOpen(false);

  const handleEdit = () => {
    handleCloseDialog();
  };
  const [boardTitle, setBoardTitle] = useState("");


  const handleDelete = async (boardId) => {
  if (!boardId || !window.confirm("Are you sure you want to delete this board?")) {
      return; 
  }
  setLoading(true);
  setError(''); 
  try {
      await apiDelete(`/boards/${boardId}`);
      console.log(`Board ${boardId} deleted successfully!`);
      setBoards(prevBoards => prevBoards.filter(board => board.id !== boardId)); 
  } catch (err) {
      console.error(`Failed to delete board ${boardId}:`, err.message);
      setError(err.message || "Failed to delete board.");
  } finally {
      setLoading(false);
  }
};
 

  return (
    <div className="nunito-sans-test" >
      <Tooltip
  title="Edit a Board"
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
  }}
>
      <IconButton
        onClick={handleOpenDialog}
        sx={{
    width: 50,
    height: 50,
    mt: 2,
    borderRadius: 3,
    color: '#FFFFFF',
    backgroundColor: '#F6B89E',
    textTransform: 'none',
    boxShadow: '0 4px 10px rgba(94, 79, 79, 0.1)',
    transition: '0.3s',
    '&:hover': {
      backgroundColor: '#F88B69',
      boxShadow: '0 6px 14px rgba(0, 0, 0, 0.15)',
    },
  }}
      >
     <EditDocumentIcon/> </IconButton></Tooltip>

      <Dialog open={isDialogOpen} onClose={handleCloseDialog}>
        <DialogTitle>Board Options</DialogTitle>
        <DialogContent>
          <TextField
            autoFocus
            label="Board Name/ID"
            fullWidth
            value={boardTitle}
            onChange={(e) => setBoardTitle(e.target.value)}
            required
            sx={{ mb: 2 }}
          />
        </DialogContent>
        <DialogActions sx={{ display: "flex", justifyContent: "space-around", p: 2 }}>
          <Button onClick={handleEdit} color="primary" variant="outlined">
            Edit
          </Button>
          <Button onClick={handleDelete} color="error" variant="outlined">
            Delete
          </Button>
        </DialogActions>
      </Dialog>
    </div>
  );
}
