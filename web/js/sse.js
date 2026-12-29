// sse.js - Server-Sent Events client for D&AI
function connectSSE(url, onMessage) {
    const source = new EventSource(url);
    source.onmessage = function (event) {
        const data = JSON.parse(event.data);
        onMessage(data);
    };
    source.onerror = function () {
        console.error('SSE connection error');
    };
    return source;
}
