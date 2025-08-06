import { useParams, useNavigate } from "react-router-dom";
import { useState, useEffect, useCallback } from "react";
import Containers from "../components/board/Containers";
import Dialog from "@mui/material/Dialog";
import DialogTitle from "@mui/material/DialogTitle";
import DialogContent from "@mui/material/DialogContent";
import DialogActions from "@mui/material/DialogActions";
import TextField from "@mui/material/TextField";
import Button from "@mui/material/Button";
import Footer from "../components/profile/Footer";
import useAuth from "../hooks/useAuth";

export default function Board() {
  const { boardID } = useParams();
  const { token } = useAuth();

  const boardName = `Board ${boardID}`;

  const [lists, setLists] = useState([]);

  // Dialog state for adding a new list
  const [addList, setAddList] = useState(false);
  const [newListName, setNewListName] = useState("");
  const [refetch, setRefetch] = useState(false);

  const triggerRerender =() =>{
    setRefetch((v)=> !v)
  }

  const handleCreateCard = useCallback(async (Name, Content, ListID) => {
    try {
      const url = `http://localhost:8080/lists/${ListID}/cards`;
      const headers = {
        "Content-Type": "application/json",
        ...(token ? { Authorization: `Bearer ${token}` } : {}),
      };
     
      const response = await fetch(url, {
        method: "POST",
        headers,
        body: JSON.stringify({
          card_name: `${Name}`,
          card_details: `${Content}`,
          list_id: Number(ListID),
          colour: "blue",
        }),
      });

      const data = await response.json();
      if (response.ok) setRefetch((v) => !v);
    } catch (err) {
      console.log(err.message || "Failed to create board");
    }
  });

  useEffect(() => {
    const fetchLists = async (id) => {
      if (!id) return;

      const response = await fetch(
        `http://localhost:8080/boards/${boardID}/lists`,
        {
          method: "GET",
          headers: {
            "Content-Type": "application/json",
            Authorization: `Bearer ${token}`,
          },
        }
      );

      if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`);
      }

      return response.json();
    };

    fetchLists(boardID).then((response) => {
      setLists(response || []);
    });
  }, [boardID, refetch]);

  var l = Object.entries(lists);
  const handleAddList = () => setAddList(true);
  const handleCloseAddList = () => {
    setAddList(false);
    setNewListName("");
  };

  const handleCreateList = async () => {

    const response = await fetch(
      `http://localhost:8080/boards/${boardID}/lists`,
      {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          Authorization: `Bearer ${token}`,
        },
        body: JSON.stringify({ board_id: Number(boardID), list_name: newListName }),
      }
    );

    const data = await response.json();
    setLists(data);

    if (!response.ok) {
      throw new Error(`HTTP error! status: ${response.status}`);
    }
    handleCloseAddList();
  };

  const handleDeleteList = async(e, listId) => {
      e.stopPropagation();
  
      try {
        const url = `http://localhost:8080/lists/${listId}`;
        const headers = {
          "Content-Type": "application/json",
          Authorization: `Bearer ${token}`,
        };
  
        const response = await fetch(url, {
          method: "DELETE",
          headers,
        });
  
        if (response.ok) {
          triggerRerender();
      } else {
          console.error("Failed to delete card");
      }
  
      } catch (err) {
        console.log(err.message || "Failed to create board");
      }
    
  };

  const onDragEnd = (result) => {
    const { source, destination, type } = result;
    if (!destination) return;

    // moving list
    if (type === "COLUMN") {
      const newLists = Array.from(lists);
      const [removed] = newLists.splice(source.index, 1);
      newLists.splice(destination.index, 0, removed);
      setLists(newLists);
      return;
    }

    // moving tasks
    const sourceIndex = lists.findIndex(
      (list) => list.id === source.droppableId
    );
    const destIndex = lists.findIndex(
      (list) => list.id === destination.droppableId
    );
    if (sourceIndex === -1 || destIndex === -1) return;

    const sourceCard = Array.from(lists[sourceIndex].tasks);
    const destCard = Array.from(lists[destIndex].tasks);
    const [removeCard] = sourceCard.splice(source.index, 1);

    if (sourceIndex === destIndex) {
      //moving in list
      sourceCard.splice(destination.index, 0, removeCard);
      const newLists = Array.from(lists);
      newLists[sourceIndex] = { ...lists[sourceIndex], tasks: sourceCard };
      setLists(newLists);
    } else {
      //moving between lists
      destCard.splice(destination.index, 0, removeCard);
      const newLists = Array.from(lists);
      newLists[sourceIndex] = { ...lists[sourceIndex], tasks: sourceCard };
      newLists[destIndex] = { ...lists[destIndex], tasks: destCard };
      setLists(newLists);
    }
  };

  return (
    // <Container maxWidth={"xl"} sx={{ px: { xs: 1, sm: 2, md: 4 }, display: "flex", justifyContent: "center" }}>
    <div className="" style={{ backgroundColor: "#FFFFFF" }}>
      <Containers
        lists={lists}
        onDragEnd={onDragEnd}
        boardName={boardName}
        onAddList={handleAddList}
        canAddList={lists.length < 5}
        setLists={setLists}
        onDeleteList={handleDeleteList}
        createCard={handleCreateCard}
        triggerRerender = {triggerRerender}
      />

      <Dialog open={addList} onClose={handleCloseAddList}>
        <DialogTitle>Add New List</DialogTitle>
        <DialogContent>
          <TextField
            autoFocus
            label="List Name"
            fullWidth
            value={newListName}
            onChange={(e) => setNewListName(e.target.value)}
            required
          />
        </DialogContent>
        <DialogActions>
          <Button onClick={handleCloseAddList} color="secondary">
            Cancel
          </Button>
          <Button
            onClick={handleCreateList}
            variant="contained"
            disabled={!newListName.trim()}
          >
            Add
          </Button>
        </DialogActions>
      </Dialog>
      <Footer />
    </div>
  );
}
