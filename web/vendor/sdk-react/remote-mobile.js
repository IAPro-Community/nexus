// SPDX-License-Identifier: MIT
import {createElement as h, useSyncExternalStore} from "react";
import {RemoteMachinePicker, RemotePairingPanel} from "./remote-connect.js";

const messages = {
  READY:"Choose an authorized machine to connect.",
  PAIR_OFFER:"Confirm that you scanned this offer from the local owner's display.",
  PAIRING:"Establishing the restricted pairing channel.",
  AWAITING_APPROVAL:"Compare the code with the local owner.",
  LOCAL_APPROVED:"Local approval saved. Discovery may still be synchronizing.",
  ADMITTED:"Secure channel admitted. Product workspace integration is not available yet.",
  CONNECTING:"Verifying the machine and requesting admission.",
  OFFLINE:"The authorized machine is offline.",
  NOT_DISCOVERABLE:"Machine cannot be discovered. Check authorization on the host.",
  RECONCILIATION_REQUIRED:"Check the local owner approval before trying again.",
  IDENTITY_LOST:"Local device identity is unavailable.",
  RATE_LIMITED:"Discovery rate limit reached. Try again later.",
  SECURITY_ERROR:"Connection could not be authenticated.",
  ERROR:"Remote Connect unavailable.",
  FAILED:"Connection unavailable.",
  UNAVAILABLE:"Registry temporarily unavailable.",
  CANCELED:"Connection canceled.",
};
const empty=Object.freeze({status:"READY",machines:Object.freeze([]),offer:null,code:null,selected:null,pending:false});
const serverSnapshot=()=>empty;

// Client presentation reuses the shared picker and comparison panel. The
// controller owns the credential lifecycle and never passes secrets to React.
export function RemoteMobileLauncher({controller,productName,labels,copy={}}) {
  const state=useSyncExternalStore(controller.subscribe,controller.getSnapshot,serverSnapshot);
  const admitted=state.status==="ADMITTED";
  const waiting=state.pending;
  const text={...messages,...copy};
  const rows=state.machines.filter(m=>m.enrollment==="LOCAL_APPROVED").map(m=>({
    id:m.id,label:m.label,presence:"UNKNOWN",allowed_actions:!waiting&&!admitted&&!state.offer?["SELECT_MACHINE"]:[],
  }));
  const button=(label,onClick,disabled=false)=>h("button",{type:"button",onClick,disabled},label);
  return h("main",{className:"iapro-remote-launcher","aria-busy":waiting},
    h("header",null,h("h1",null,productName)),
    h("p",{role:"status","aria-live":"polite"},text[state.status]??text.ERROR),
    state.offer?h(RemotePairingPanel,{labels,pairing:{id:"mobile-offer",phase:"OFFER",allowed_actions:[]},
      pairingContent:h("div",null,
        h("p",null,"Host fingerprint: ",state.offer.hostID.slice(0,16)),
        h("p",null,"Requested access: ",state.offer.scope),
        button("Confirm and pair",()=>void controller.pair(),waiting),
        button("Cancel",()=>controller.cancel()))}):null,
    state.status==="AWAITING_APPROVAL"&&state.code?h(RemotePairingPanel,{labels,
      pairing:{id:"mobile-comparison",phase:"APPROVAL",verification_code:state.code,allowed_actions:[]}}):null,
    h(RemoteMachinePicker,{labels,machines:rows,available:true,selectedMachineId:state.selected,pending:waiting,
      onAction:action=>{if(action.kind==="SELECT_MACHINE")controller.select(action.machine_id);}}),
    state.machines.some(m=>m.enrollment==="PENDING")?h("p",null,"A pending identity requires local reconciliation. No key will be replaced automatically."):null,
    h("div",{className:"iapro-remote-actions"},
      !admitted&&!state.offer?button("Connect",()=>void controller.resume(),waiting||!state.selected):null,
      waiting||admitted?button(waiting?"Cancel":"Disconnect",()=>controller.cancel()):null,
      button("Refresh",()=>void controller.refresh(),waiting)));
}
