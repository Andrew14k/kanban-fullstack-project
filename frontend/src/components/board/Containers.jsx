import { DragDropContext, Droppable, Draggable } from "react-beautiful-dnd";
import TaskList from "./TaskList";
import Button from "@mui/material/Button";
import  AddIcon from "@mui/icons-material/Add";

export default function Containers({
  lists,
  onDragEnd,
  boardName,
  onAddList,
  canAddList,
  setLists,
  onDeleteList,
  createCard, 
  triggerRerender
}) {
  return (
    <div className="" >
      {/* <div className="mb-2"> <span className="text-black text-lg font-semibold">{boardName}</span> </div> */}
      <DragDropContext
        className="min-height: 100vh, min-width: 100vw"
        onDragEnd={onDragEnd}
      >
        <Droppable droppableId="board" direction="horizontal" type="COLUMN">
          {(provided) => (
            <div
              className="flex  space-x-8  "
              ref={provided.innerRef}
              {...provided.droppableProps}
            >
              {lists.map((list, index) => (
                <Draggable key={list.id} draggableId={list.id} index={index}>
                  {(provided, snapshot) => (
                    <div
                      ref={provided.innerRef}
                      {...provided.draggableProps}
                      {...provided.dragHandleProps}
                      className={`transition-shadow ${
                        snapshot.isDragging ? "shadow-2xl scale-105" : ""
                      } 
          pr-4 relative 
          ${
            index !== lists.length - 1
              ? "border-r-2 border-dashed border-gray-300"
              : ""
          }
        `}
                    >
                      <TaskList
                        id={list.id}
                        user_id={list.user_id}
                        board_id={list.board_id}
                        name={list.list_name}
                        tasks={list.cards}
                        setLists={setLists}
                        lists={lists}
                        listIndex={index}
                        onDeleteList={onDeleteList}
                        createCard = {createCard}
                        triggerRerender= {triggerRerender}
                      />
                    </div>
                  )}
                </Draggable>
              ))}
              {canAddList && (
                <div className="flex items-center"
                  style={{
                    paddingLeft: "2vw",
                    marginLeft: "0px",
                    backgroundImage: "linear-gradient(to bottom,#FDFDFD,#f5f4f4)",
                  }}
                >
                  <Button
                    startIcon={<AddIcon />}
                    variant=""
                    color="black"
                    onClick={onAddList}
                    sx={{
                      width: 50,
                      height: 50,
                      paddingLeft:"28px",
                      backgroundColor: "#FCA17D",
                      color: "#D6CRC7",
                      borderRadius: 3,
                      borderStyle: "bold",
                      fontWeight: 400,
                      "&:hover": { backgroundColor: "#808588" },
                    }}
                  ></Button>
                </div>
              )}
              {provided.placeholder}
            </div>
          )}
        </Droppable>
      </DragDropContext>
    </div>
  );
}