package web

// maxRequestBody bounds a request that is not an upload.
const maxRequestBody = 16 << 20

// maxTerminalMessage bounds one message sent by a terminal client.
const maxTerminalMessage = 8 << 20
