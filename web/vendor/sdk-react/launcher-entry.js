// Shared production entry source; bundle as browser ESM, leaving /assets/*
// imports external. No runtime dependency on a CDN or product repository.
import {createElement as h} from "react";
import {createRoot} from "react-dom/client";
import {RemoteMobileLauncher} from "./remote-mobile.js";

export async function mount({config,fragment,loadRuntime}) {
  const {openRemoteIdentityStore}=await import("/assets/identity-store.mjs");
  const {createMobileLauncher}=await import("/assets/mobile-launcher.mjs");
  const store=await openRemoteIdentityStore(config.origin);
  let controller;
  try {
    controller=await createMobileLauncher({origin:config.origin,fragment,store,loadRuntime});
    const root=createRoot(document.getElementById("root"));
    root.render(h(RemoteMobileLauncher,{controller,productName:config.productName}));
    // Poll only local state to observe channel closure, not the registry.
    const timer=setInterval(()=>controller.checkConnection(),2000);
    addEventListener("pagehide",()=>{clearInterval(timer);controller.dispose();root.unmount();},{once:true});
    // A restored bfcache page has no live controller. Reload the stable URL.
    addEventListener("pageshow",event=>{if(event.persisted)location.reload();});
  } catch(error) {
    controller?.dispose();
    store.close();
    throw error;
  }
}
