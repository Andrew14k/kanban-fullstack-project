export async function apiPost(url, data, method) {
    try {
        const response = await fetch(url, {
            method: `${method}`,
            headers: { "Content-Type": "application/json" },
            credentials: "include",
            body: JSON.stringify(data),
        });

        const responseText = await response.text();
        
        if (!responseText) {
            if (!response.ok) {
                throw new Error(`HTTP ${response.status}: ${response.statusText}`);
            }
            return { 
                success: true, 
                message: response.status === 201 ? "Registration successful" : "Operation successful"
            };
        }

        let responseData;
        try {
            responseData = JSON.parse(responseText);
        } catch (jsonError) {
            if (responseText.includes('<html>') || responseText.includes('<!DOCTYPE')) {
                throw new Error(`Server returned HTML instead of JSON. Status: ${response.status}`);
            }
            throw new Error(`Invalid JSON response: ${responseText.substring(0, 100)}...`);
        }

        if (!response.ok) {
            const errorMessage = responseData.message || responseData.error || `HTTP ${response.status}: ${response.statusText}`;
            throw new Error(errorMessage);
        }

        return responseData;

    } catch (error) {
        if (error.name === 'TypeError' && error.message.includes('Failed to fetch')) {
            throw new Error('Network error: Unable to connect to server. Please check if the server is running.');
        }
        
        throw error;
    }
}

export async function apiGet(url) {
    const response = await fetch(url, {
        method: "GET",
        credentials: "include",
    });
    if (!response.ok) throw new Error(await response.text());
    return response.json();
}

export async function apiDelete(url) {
    const response = await fetch(url, {
        method: "DELETE",
        credentials: "include",
    });
    if (!response.ok) throw new Error(await response.text());
    return response.json();
}

export async function apiPut(url, data) {
    const response = await fetch(url, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        credentials: "include",
        body: JSON.stringify(data),
    });
    if (!response.ok) throw new Error(await response.text());
    return response.json();
}

export async function apiLogout() {
    const response = await fetch("/api/logout", {
        method: "POST",
        credentials: "include",
    });
    if (!response.ok) throw new Error(await response.text());
    return response.json();
};