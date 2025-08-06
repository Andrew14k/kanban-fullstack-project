import TaskCard from "./TaskCard";
import List from "@mui/material/List";
import Typography from "@mui/material/Typography";
import { Droppable, Draggable } from "react-beautiful-dnd";
import Button from "@mui/material/Button";
import Dialog from "@mui/material/Dialog";
import DialogTitle from "@mui/material/DialogTitle";
import DialogContent from "@mui/material/DialogContent";
import DialogActions from "@mui/material/DialogActions";
import TextField from "@mui/material/TextField";
import { useState } from "react";
import IconButton from "@mui/material/IconButton";
import DeleteOutlineIcon from "@mui/icons-material/DeleteOutline";
import { useMediaQuery } from "@mui/material";
import AddIcon from "@mui/icons-material/Add";
import "./../../App.css";
import useAuth from "../../hooks/useAuth";

const listColors = {
  todo: "from-blue-400 to-blue-600",
  inprogress: "from-yellow-400 to-yellow-600",
  done: "from-green-400 to-green-600",
};

export default function TaskList({
  id,
  user_id,
  board_id,
  name,
  tasks,
  setLists,
  lists,
  listIndex,
  onDeleteList,
  createCard,
  triggerRerender,
}) {
  //task dialog state
  const [addTask, setAddTask] = useState(false);
  const [taskTitle, setTaskTitle] = useState("");
  const [taskDesc, setTaskDesc] = useState("");
  const { token } = useAuth();
  const handleOpenAddTask = () => setAddTask(true);

  const handleCloseAddTask = () => {
    setAddTask(false);
    setTaskTitle("");
    setTaskDesc("");
  };

  const handleDeleteList = async (e) => {
    const id = tasks[0].list_id;

    await onDeleteList(e, id);
  };

  const handleCreateTask = async () => {
    const id = tasks[0].list_id;

    try {
      await createCard(taskTitle, taskDesc, id);
      handleCloseAddTask();
    } catch (err) {
      console.error(err.message);
    }
  };

  const handleDeleteTask = async (e, cardID) => {
    e.stopPropagation();

    try {
      const url = `http://localhost:8080/cards/${cardID}`;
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

  const handleEditTask = (taskId, newName, newDetails) => {
    const updatedLists = [...lists];
    updatedLists[listIndex] = {
      ...updatedLists[listIndex],
      tasks: updatedLists[listIndex].tasks.map((task) =>
        task.id === taskId
          ? { ...task, task_name: newName, task_details: newDetails }
          : task
      ),
    };
    setLists(updatedLists);
  };

  return (
    <div>
      <List
        className="rounded-2xl p-4 sm:w-20 md:w-50 lg:w-60 flex flex-col h-full"
        sx={{
          minHeight: "36rem",
          minWidth: "22rem",
          display: "flex",
          flexDirection: "column",
        }}
      >
        <div className="flex items-center justify-between mb-4">
          <Typography
            style={{
              padding: "1em",
              fontSize: "1.15em",
            }}
            sx={{
              fontFamily: "Host Grotesk",
              fontWeight: 500,
            }}
            className="font-bold text-xl mb-4 text-black tracking-wide drop-shadow"
          >
            {name}
          </Typography>
          <div style={{ marginLeft: "auto", display: "flex", gap: 0 }}>
            <Button
              startIcon={<AddIcon />}
              sx={{ color: "black" }}
              onClick={handleOpenAddTask}
            ></Button>
            <IconButton
              size="small"
              color="error"
              onClick={(e) => handleDeleteList(e)}
              aria-label="delete-list"
            >
              <DeleteOutlineIcon fontSize="small" />
            </IconButton>
          </div>
        </div>

        <Droppable droppableId={id} type="TASK">
          {(provided) => (
            <div
              ref={provided.innerRef}
              {...provided.droppableProps}
              className="flex flex-col items-center space-y-4 min-h-[50px]"
            >
              {tasks[0].card_id > 0 &&
                tasks.map((task, index) => (
                  <Draggable
                    key={task.card_id.toString()}
                    draggableId={task.card_id.toString()}
                    index={index}
                  >
                    {(provided, snapshot) => (
                      <div
                        ref={provided.innerRef}
                        {...provided.draggableProps}
                        {...provided.dragHandleProps}
                      >
                        <TaskCard
                          id={task.card_id}
                          task_name={task.card_name}
                          task_details={task.card_details}
                          list_id={task.list_id}
                          colour={"#efefee"}
                          onDelete={(e) => handleDeleteTask(e, task.card_id)}
                          onEdit={handleEditTask}
                        />
                      </div>
                    )}
                  </Draggable>
                ))}
              {provided.placeholder}
            </div>
          )}
        </Droppable>

        <Dialog open={addTask} onClose={handleCloseAddTask}>
          <DialogTitle>Add New Task</DialogTitle>
          <DialogContent>
            <TextField
              autofocus
              label="Task Title"
              fullwidth
              value={taskTitle}
              onChange={(e) => setTaskTitle(e.target.value)}
              required
              sx={{ mb: 2 }}
            />
            <TextField
              label="Task Description"
              fullwidth
              value={taskDesc}
              onChange={(e) => setTaskDesc(e.target.value)}
              multiline
              minRows={1}
            />
          </DialogContent>
          <DialogActions>
            <Button onClick={handleCloseAddTask} color="secondary">
              Cancel
            </Button>
            <Button
              onClick={handleCreateTask}
              variant="contained"
              disabled={!taskTitle.trim()}
            >
              Add
            </Button>
          </DialogActions>
        </Dialog>
      </List>
    </div>
  );
}
