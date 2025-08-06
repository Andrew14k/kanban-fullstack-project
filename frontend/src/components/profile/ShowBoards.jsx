import React from "react";
import { useNavigate } from "react-router-dom";
import { Card, CardContent, Typography, Box } from "@mui/material";

export default function ShowBoards(props) {
  const { boards } = props;
  const navigate = useNavigate();

  const handleClick = (userID, boardID) => {
    navigate(`/${userID}/board/${boardID}`); // define route
  };

  return (
    <Box display="flex" flexWrap="wrap" gap={2}>
    {boards.map((board) => (
      <Card
        key={board.board_id}
        sx={{
          minWidth: 220,
          cursor: "pointer",
          transition: "0.2s",
          "&:hover": { boxShadow: 6, bgcolor: "#000" },
        }}
        onClick={()=>handleClick(board?.user_id, board?.board_id)}      >
        <CardContent>
          <Typography variant="h6" color="primary">
            {board.board_name}
          </Typography>
        </CardContent>
      </Card>
    ))}
  </Box>
  );
}
