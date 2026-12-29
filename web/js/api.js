// api.js - HTTP client utilities for D&AI
const API_BASE = '';

async function apiGet(path) {
    const resp = await fetch(API_BASE + path);
    return resp.json();
}

async function apiPost(path, body) {
    const resp = await fetch(API_BASE + path, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(body),
    });
    return resp.json();
}
