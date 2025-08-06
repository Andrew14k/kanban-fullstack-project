import React from "react";
import { useNavigate } from "react-router-dom";
import  {Button}  from "@mui/material";
import image from "./images/profilePicture.png";


export default function Header() {
    const navigate = useNavigate();

    return (
        <>
        <div  style={{ background: "linear-gradient(#C5C9C7, #C5C6C7)", padding: "10px", width: "100%"}}>
            <p style={{textShadow: "3px 3px gray", fontSize: "20px" }}> <h1 className="text-3xl font-bold text-center text-gray-800">User X's Dashboard</h1></p> 
             <a href="/profilesettings">
             <img
                src={image}
                 style ={{width: "20%" , padding : "25px"}}
                 className="logo"
            /></a>
            </div>
            {/* <div 	className="container mx-auto">
                <h1 className="text-3xl font-bold text-center text-gray-800">User X's Dashboard</h1>
            </div>
     */}


            <div className="card">
                <div className="flex gap-2">
                    <Button variant="outlined" sx={{ color: 'black', borderColor: 'black' }} onClick={() => navigate("/Home")}>LOGOUT</Button>
                    {/* <Button variant="outlined" color="black" onClick={() => navigate("/profilesettings")}>Profile Settings</Button> */}
                </div>
            </div>
            
            

        </>
    );
}

