import Card from "@mui/material/Card";
import CardContent from "@mui/material/CardContent";
import Typography from "@mui/material/Typography";
import Button from "@mui/material/Button";
import Dialog from "@mui/material/Dialog";
import DialogTitle from "@mui/material/DialogTitle";
import DialogContent from "@mui/material/DialogContent";
import DialogActions from "@mui/material/DialogActions";
import TextField from "@mui/material/TextField";
import { useState } from "react";
import IconButton from "@mui/material/IconButton";
import DeleteOutlineIcon from "@mui/icons-material/DeleteOutline";

export default function TaskCard({ id, task_name, task_details, list_id, colour, onDelete, onEdit, setCards, handleCards }) {
  const [editName, setEditName] = useState(task_name);
  const [editDetails, setEditDetails] = useState(task_details);
  const [open, setOpen] = useState(false);



  const handleClose = () => {
    setEditName(task_name);
    setEditDetails(task_details);
    setOpen(false);
  }

  const handleSave = () => {
    if (onEdit) {
      onEdit(id, editName, editDetails);
    }
    setOpen(false);
  }



  return (
    <div>
      <Card
        variant="outlined"
        sx={{
          maxWidth: 280, minWidth: 280, minHeight: 40, maxHeight: 400, borderRadius: 2,
          background: colour, boxShadow: "0 2px 12px 0 rgba(0,0,0,0.08)",
          transition: "box-shadow 0.2s",
          position: "relative",
          "&:hover": { boxShadow: "0 4px 24px 0 rgba(0,0,0,0.12)" },
        }}
      >

        <IconButton size="small" color="error" variant="outlined" onClick={e => { onDelete(e, id); }}
          sx={{ position: "absolute", top: 6, right: 6, zIndex: 2, minWidth: "unset", padding: "2px 8px", fontSize: "0.75rem", lineHeight: 1, }}
          aria-label="delete"><DeleteOutlineIcon fontSize="small" /></IconButton>

        <CardContent sx={{ p: 1.5, "&:last-child": { pb: 1.5 } }}>
          <Typography variant="h6" sx={{ fontWeight: 700, color: "#1e293b", mb: 0.5, fontSize: "1rem" }}>{task_name}</Typography>
          <Typography variant="body2" color="text.secondary">{task_details}</Typography>
        </CardContent>

      </Card>

      <Dialog open={open} onClose={handleClose}>
        <DialogTitle>Edit Task</DialogTitle>
        <DialogContent>
          <TextField autofocus label="Task Name" fullWidth value={editName} onChange={e => setEditName(e.target.value)} sx={{ mb: 2 }} />
          <TextField label="Task Details" fullWidth value={editDetails} onChange={e => setEditDetails(e.target.value)} multiline minRows={1} />
        </DialogContent>
        <DialogActions>
          <Button onClick={handleClose} color="secondary">Cancel</Button>
          <Button onClick={handleSave} variant="contained" disabled={!editName.trim()}>Save</Button>
        </DialogActions>
      </Dialog>
      


    </div>
  );
}