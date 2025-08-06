import React, { useEffect, useState } from 'react';
import { BrowserRouter as Router, Routes, Route } from "react-router-dom";
import ProtectedRoute from "./routes/ProtectedRoute";
import { AuthProvider } from "./routes/authentication";
import Layout from "./routes/Layout";

import LoginPage from "./pages/Home";
import Dashboard from "./pages/Profile";
import HomePage from "./pages/Board";

function App() {
  const [data, setData] = useState([]);

  useEffect(() => {
    fetch('/api/data')
      .then(response => response.json())
      .then(data => setData(data));
  }, []);

  return (
    <div className="App">

                <HomePage />
     
              <LoginPage />
   
                <Dashboard />
        
    </div>
  );
}

export default App;