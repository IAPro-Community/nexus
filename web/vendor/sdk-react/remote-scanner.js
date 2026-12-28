// SPDX-License-Identifier: MIT
import {createElement as h, useEffect, useRef, useState} from "react";
import jsQR from "jsqr";

const INTERVAL = 200, MAX_SIDE = 800;

// Reads QR codes locally. Frames never leave this component, and the camera
// stops as soon as the scanner closes or a code is accepted.
export function RemoteScanner({onText, onClose, text}) {
  const video = useRef(null);
  const accept = useRef(onText);
  accept.current = onText;
  const [failed, setFailed] = useState(false);
  useEffect(() => {
    let stream, timer, stopped = false, last = "";
    const canvas = document.createElement("canvas");
    const context = canvas.getContext("2d", {willReadFrequently: true});
    async function read() {
      const source = video.current;
      if (stopped || !source) return;
      if (source.readyState >= 2 && source.videoWidth) {
        const scale = Math.min(1, MAX_SIDE / Math.max(source.videoWidth, source.videoHeight));
        canvas.width = Math.round(source.videoWidth * scale);
        canvas.height = Math.round(source.videoHeight * scale);
        context.drawImage(source, 0, 0, canvas.width, canvas.height);
        const image = context.getImageData(0, 0, canvas.width, canvas.height);
        const code = jsQR(image.data, image.width, image.height, {inversionAttempts: "dontInvert"})?.data;
        // Ask once per distinct code while it stays in front of the camera.
        if (code && code !== last) {
          last = code;
          if (await accept.current(code)) return;
        }
      }
      if (!stopped) timer = setTimeout(read, INTERVAL);
    }
    (async () => {
      try {
        const opened = await navigator.mediaDevices.getUserMedia({audio: false, video: {facingMode: "environment"}});
        if (stopped) { opened.getTracks().forEach(track => track.stop()); return; }
        stream = opened;
        video.current.srcObject = stream;
        await video.current.play();
        void read();
      } catch { if (!stopped) setFailed(true); }
    })();
    return () => {
      stopped = true;
      clearTimeout(timer);
      stream?.getTracks().forEach(track => track.stop());
    };
  }, []);
  return h("div", {className: "iapro-remote-scanner"},
    failed ? h("p", {role: "alert"}, text.cameraUnavailable)
      : h("video", {ref: video, playsInline: true, muted: true, "aria-label": text.cameraView}),
    h("button", {type: "button", onClick: onClose}, text.closeCamera));
}
