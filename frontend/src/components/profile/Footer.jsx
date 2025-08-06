import React from 'react';
import brandLogo from './images/brandLogo.png'; 
// Ensure correct path to your image

export default function Footer() {


    return (
        <footer className="w-full h-3 flex items-center justify-between bg-white/90 shadow-lg px-10 py-5 fixed bottom-0 left-0 z-20">
            <div className="flex items-center">
                <img
                    src={brandLogo}
                    alt="Logo"
                    className="h-6 w-auto mr-4"
                />
                <span className="text-[#C05C66] font-[Nunito sans] text-xl tracking-wide">
                     Cuatro © 2025
                </span>
            </div>

            {/* Right side: Optional content */}
            {/* <div className="text-blue-900">
                Any right-aligned content here
            </div> */}
        </footer>
    );
}
