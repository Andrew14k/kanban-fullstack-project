import { useParams } from "react-router-dom";
import CreateBoard from "../components/profile/CreateBoard.jsx";
import InviteUser from "../components/profile/InviteUser.jsx";
import EditABoard from "../components/profile/EditABoard.jsx";
import Container from "@mui/material/Container";
import useAuth from "../hooks/useAuth.jsx";
import { useCallback, useEffect, useState } from "react";

import ShowBoards from "../components/profile/ShowBoards";
import Typography from "@mui/material/Typography";
import Footer from "../components/profile/Footer";
import Box from "@mui/material/Box";
import profilePicture from "../components/profile/images/profilePicture.jpg";

export default function Profile() {
  const { userID } = useParams();
  const { user, token } = useAuth();

  const [boards, setBoards] = useState([]);

  const handleCreateBoard = useCallback(
    async (e, boardTitle, closeFunction) => {
      if (e?.preventDefault) e.preventDefault();

      if (!user || !user.id) {
        console.log("You must be logged in to create a board.");
        return;
      }

      try {
        const url = `http://localhost:8080/users/${user.id}/boards`;
        const headers = {
          "Content-Type": "application/json",
          ...(token ? { Authorization: `Bearer ${token}` } : {}),
        };

        const response = await fetch(url, {
          method: "POST",
          headers,
          body: JSON.stringify({ board_name: boardTitle.trim() }),
        });

        const data = await response.json();
        setBoards(data);
        closeFunction();
      } catch (err) {
        console.log(err.message || "Failed to create board");
      }
    }
  );

  useEffect(() => {
    const fetchUserBoards = async (id) => {
      if (!id) return;

      const response = await fetch(`http://localhost:8080/users/${id}/boards`, {
        method: "GET",
        headers: {
          "Content-Type": "application/json",
          Authorization: `Bearer ${localStorage.getItem("access_token")}`,
        },
      });

      if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`);
      }

      return response.json();
    };

    fetchUserBoards(userID).then((response) => {
      setBoards(response || []);
    });
  }, [userID]);


  return (
    <div>
 

      <Container maxWidth="xl" sx={{ mt: 10 }}>
        <Box
          display="flex"
          justifyContent="center"
          alignItems="center"
          minHeight="40vh"
        >
          <Box
            sx={{
              width: 300,
              height: 350,
              backgroundColor: "#ffffff",
              borderRadius: 3,
              padding: 3,
              boxShadow: "1",
              display: "flex",
              flexDirection: "column",
              alignItems: "center",
              justifyContent: "center",
              gap: 2,
            }}
          >
            <img
              src={profilePicture}
              alt="User"
              style={{
                height: 100,
                width: 100,
                borderRadius: 300,
              }}
            />
            <Typography
              sx={{
                fontWeight: 400,
                fontFamily: "Nunito sans",
                fontSize: "1.7rem",
                color: "#F47C64",
              }}
            >
            </Typography>
            <Typography
              sx={{
                fontWeight: 400,
                fontFamily: "Nunito sans",
                fontSize: "1rem",
                color: "#C05C66",
              }}
            >
              Total Boards : {boards?.length || 0}
            </Typography>
          </Box>
        </Box>
        <Box
          display="flex"
          justifyContent="center"
          alignItems="flex-start"
          minHeight="60vh"
          mt={5}
        >
          <Box
            sx={{
              width: "98vw",
              maxWidth: "1200px",
              borderRadius: "1.5rem",
              boxShadow: "1",
              px: 5,
              py: 5,
              display: "flex",
              gap: 3,
              flexWrap: "wrap",
              backgroundColor: "#fff",
            }}
          >
            <CreateBoard createBoard={handleCreateBoard} /> <InviteUser />
            <EditABoard />
            <ShowBoards boards={boards} />
          </Box>
        </Box>
      </Container>

      <Footer />
    </div>
  );
}
