Baseline Widely available \*

This feature is well established and works across many devices and browser versions. It’s been available across 
browsers since July 2015.

\* Some parts of this feature may have varying levels of support.

- [Learn more](https://developer.mozilla.org/en-US/docs/Glossary/Baseline/Compatibility)
- [See full compatibility](#browser_compatibility)

**Note:** This feature is available in [Web Workers](https://developer.mozilla.org/en-US/docs/Web/API/Web_Workers_API).

The `WebSocket` object provides the API for creating and managing a 
[WebSocket](https://developer.mozilla.org/en-US/docs/Web/API/WebSockets_API) connection to a server, as well as for 
sending and receiving data on the connection.

To construct a `WebSocket`, use the 
[`WebSocket()`](https://developer.mozilla.org/en-US/docs/Web/API/WebSocket/WebSocket) constructor.

**Note:** The `WebSocket` API has no way to apply 
[backpressure](https://developer.mozilla.org/en-US/docs/Web/API/Streams_API/Concepts#backpressure), therefore when 
messages arrive faster than the application can process them, the application will either fill up the device's memory 
by buffering those messages, become unresponsive due to 100% CPU usage, or both. For an alternative that provides 
backpressure automatically, see [`WebSocketStream`](https://developer.mozilla.org/en-US/docs/Web/API/WebSocketStream).

<svg viewBox="-1 -1 650 42" preserveAspectRatio="xMinYMin meet"><a style="text-decoration: none;" 
href="https://developer.mozilla.org/en-US/docs/Web/API/EventTarget"><rect x="0" y="0" width="88" height="25" 
fill="#fff" stroke="#D4DDE4" stroke-width="2px"></rect><text x="44" y="16" font-size="10px" fill="#4D4E53" 
text-anchor="middle">EventTarget </text></a><line x1="88" y1="14" x2="118" y2="14" stroke="#D4DDE4"></line><polyline 
points="88,14 98,9 98,19 88,14" stroke="#D4DDE4" fill="#fff"></polyline><a style="text-decoration: none;" 
href="https://developer.mozilla.org/en-US/docs/Web/API/WebSocket" aria-current="page"><rect x="118" y="0" width="75" 
height="25" fill="#F4F7F8" stroke="#D4DDE4" stroke-width="2px"></rect><text x="155.5" y="16" font-size="10px" 
fill="#4D4E53" text-anchor="middle">WebSocket</text></a></svg>

## Constructor

[`WebSocket()`](https://developer.mozilla.org/en-US/docs/Web/API/WebSocket/WebSocket "WebSocket()")

Returns a newly created `WebSocket` object.

## Instance properties

[`WebSocket.binaryType`](https://developer.mozilla.org/en-US/docs/Web/API/WebSocket/binaryType)

The binary data type used by the connection.

[`WebSocket.bufferedAmount`](https://developer.mozilla.org/en-US/docs/Web/API/WebSocket/bufferedAmount) Read only

The number of bytes of queued data.

[`WebSocket.extensions`](https://developer.mozilla.org/en-US/docs/Web/API/WebSocket/extensions) Read only

The extensions selected by the server.

[`WebSocket.protocol`](https://developer.mozilla.org/en-US/docs/Web/API/WebSocket/protocol) Read only

The sub-protocol selected by the server.

[`WebSocket.readyState`](https://developer.mozilla.org/en-US/docs/Web/API/WebSocket/readyState) Read only

The current state of the connection.

[`WebSocket.url`](https://developer.mozilla.org/en-US/docs/Web/API/WebSocket/url) Read only

The absolute URL of the WebSocket.

## Instance methods

[`WebSocket.close()`](https://developer.mozilla.org/en-US/docs/Web/API/WebSocket/close)

Closes the connection.

[`WebSocket.send()`](https://developer.mozilla.org/en-US/docs/Web/API/WebSocket/send)

Enqueues data to be transmitted.

## Events

Listen to these events using `addEventListener()` or by assigning an event listener to the `oneventname` property of 
this interface.

[`close`](https://developer.mozilla.org/en-US/docs/Web/API/WebSocket/close_event "close")

Fired when a connection with a `WebSocket` is closed. Also available via the `onclose` property

[`error`](https://developer.mozilla.org/en-US/docs/Web/API/WebSocket/error_event "error")

Fired when a connection with a `WebSocket` has been closed because of an error, such as when some data couldn't be 
sent. Also available via the `onerror` property.

[`message`](https://developer.mozilla.org/en-US/docs/Web/API/WebSocket/message_event "message")

Fired when data is received through a `WebSocket`. Also available via the `onmessage` property.

[`open`](https://developer.mozilla.org/en-US/docs/Web/API/WebSocket/open_event "open")

Fired when a connection with a `WebSocket` is opened. Also available via the `onopen` property.

## Examples

```js
// Create WebSocket connection.
const socket = new WebSocket("ws://localhost:8080");

// Connection opened
socket.addEventListener("open", (event) => {
  socket.send("Hello Server!");
});

// Listen for messages
socket.addEventListener("message", (event) => {
  console.log("Message from server ", event.data);
});
```

## Specifications

Specification[WebSockets  
\# the-websocket-interface](https://websockets.spec.whatwg.org/#the-websocket-interface)

## Browser compatibility
