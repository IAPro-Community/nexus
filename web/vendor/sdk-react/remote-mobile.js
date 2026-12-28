// SPDX-License-Identifier: MIT
import {createElement as h, useState, useSyncExternalStore} from "react";
import {RemoteScanner} from "./remote-scanner.js";
import {defaultCopy} from "./remote-mobile-locales.js";

const empty=Object.freeze({status:"READY",machines:Object.freeze([]),offer:null,code:null,selected:null,pending:false});
const serverSnapshot=()=>empty;
// States that may mean this device is no longer known by the machine.
const lost=new Set(["ALREADY_PAIRED","NOT_DISCOVERABLE","RECONCILIATION_REQUIRED","IDENTITY_LOST","SECURITY_ERROR"]);
// Idle states that are not a problem to solve.
const calm=new Set(["READY","CANCELED","LOCAL_APPROVED","ADMITTED","NOTIFY_HINT","NOTIFY_ON","NOTIFY_OFF"]);

const button=(label,onClick,{disabled=false,primary=false,name}={})=>h("button",{type:"button",onClick,disabled,
  "aria-label":name,className:primary?"iapro-remote-primary":undefined},label);

function AddMachine({controller,text,first}) {
  const [scanning,setScanning]=useState(false);
  const [link,setLink]=useState("");
  async function read(value) {
    const accepted=await controller.readLink(value);
    if(accepted){setScanning(false);setLink("");}
    return accepted;
  }
  return h("section",{className:"iapro-remote-add","aria-label":text.addMachine},
    h("h2",null,first?text.firstTitle:text.addMachine),
    scanning
      ? h(RemoteScanner,{text,onText:read,onClose:()=>setScanning(false)})
      : h("div",null,
        first?h("ol",null,h("li",null,text.step1),h("li",null,text.step2),h("li",null,text.step3)):null,
        button(text.scan,()=>setScanning(true),{primary:first})),
    h("details",null,
      h("summary",null,text.pasteLink),
      h("form",{onSubmit:event=>{event.preventDefault();void read(link);}},
        h("label",null,text.linkLabel,
          h("input",{type:"url",value:link,autoComplete:"off",autoCapitalize:"off",spellCheck:false,
            onChange:event=>setLink(event.target.value)})),
        h("button",{type:"submit",disabled:!link.trim()},text.useLink))));
}

function Machine({machine,controller,text,forgettable,notifications}) {
  const [confirming,setConfirming]=useState(false);
  const approved=machine.enrollment==="LOCAL_APPROVED";
  return h("li",{className:"iapro-remote-machine"},
    h("div",null,h("h3",null,machine.label),approved?null:h("p",null,text.unfinished)),
    // One tap opens: choosing and opening are the same intention.
    approved?button(text.connect,()=>{controller.select(machine.id);void controller.resume();},
      {primary:true,name:text.connect+" — "+machine.label}):null,
    approved&&notifications
      ? h("div",{className:"iapro-remote-notify"},
        h("p",null,machine.notified?text.notifyOn:text.notifyOff),
        button(machine.notified?text.notifyStop:text.notifyStart,
          ()=>void controller.setNotifications(machine.id,!machine.notified),
          {name:(machine.notified?text.notifyStop:text.notifyStart)+" — "+machine.label}))
      : null,
    forgettable
      ? h("div",{className:"iapro-remote-forget"},
        confirming
          ? h("div",{className:"iapro-remote-actions"},
            h("p",null,text.forgetHelp),
            button(text.cancel,()=>setConfirming(false)),
            button(text.forgetConfirm,()=>{setConfirming(false);void controller.forget(machine.id);}))
          : button(text.forget,()=>setConfirming(true),{name:text.forget+" — "+machine.label}))
      : null);
}

// One task per screen: confirm an offer, compare the code, wait, or choose a
// machine. The controller owns the credential lifecycle and never passes
// secrets to React.
export function RemoteMobileLauncher({controller,productName,copy={},scopeLabels={},standalone=false,installForNotifications=false}) {
  const state=useSyncExternalStore(controller.subscribe,controller.getSnapshot,serverSnapshot);
  const text={...defaultCopy,...copy};
  const scopeText=scope=>scopeLabels[scope]??text["scope."+scope]??scope;
  const admitted=state.status==="ADMITTED";
  const comparing=state.status==="AWAITING_APPROVAL"&&state.code;
  const idle=!state.pending&&!admitted&&!state.offer;
  const problem=idle&&!calm.has(state.status);
  const current=state.machines.find(machine=>machine.id===state.selected);
  // Nothing to announce while the person is simply choosing.
  const status=idle&&state.status==="READY"?"":text[state.status]??text.ERROR;
  let screen;
  if(state.offer) screen=h("section",{className:"iapro-remote-task","aria-label":text.confirmTitle},
    h("h2",null,text.confirmTitle),
    h("dl",null,
      h("dt",null,text.access),h("dd",null,scopeText(state.offer.scope)),
      h("dt",null,text.fingerprint),h("dd",null,h("code",null,state.offer.hostID.slice(0,16)))),
    h("div",{className:"iapro-remote-actions"},
      button(text.cancel,()=>controller.cancel()),
      button(text.confirmPair,()=>void controller.pair(),{disabled:state.pending,primary:true})));
  else if(comparing) screen=h("section",{className:"iapro-remote-task","aria-label":text.compareTitle},
    h("h2",null,text.compareTitle),
    h("strong",{className:"iapro-remote-verification-code"},state.code),
    h("div",{className:"iapro-remote-actions"},button(text.cancel,()=>controller.cancel())));
  else if(!idle) screen=h("section",{className:"iapro-remote-task","aria-label":text.connect},
    h("h2",null,current?.label??text.connecting),
    admitted?null:h("span",{className:"iapro-remote-progress","aria-hidden":true}),
    h("div",{className:"iapro-remote-actions"},
      button(admitted?text.disconnect:text.cancel,()=>controller.cancel())));
  else screen=h("div",{className:"iapro-remote-home"},
    state.machines.length>0?h("section",{className:"iapro-remote-machines","aria-label":text.machines},
      h("h2",null,text.machines),
      h("ul",null,state.machines.map(machine=>h(Machine,{key:machine.id,machine,controller,text,notifications:state.notifications===true,
        forgettable:machine.enrollment==="PENDING"||(lost.has(state.status)&&machine.id===state.selected)})))):null,
    h(AddMachine,{controller,text,first:state.machines.length===0}),
    standalone?null:h("p",{className:"iapro-remote-hint"},installForNotifications?text.installNotify:text.installHint));
  return h("main",{className:"iapro-remote-launcher","aria-busy":state.pending},
    h("header",null,h("h1",null,productName)),
    h("p",{role:"status","aria-live":"polite","data-tone":problem?"problem":"info"},status),
    screen);
}
