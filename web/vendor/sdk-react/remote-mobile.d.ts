import type {ReactElement} from "react";
export interface MobileLauncherSnapshot {
  readonly status:string;
  readonly machines:readonly {id:string;label:string;enrollment:"PENDING"|"LOCAL_APPROVED";presence:"UNKNOWN";notified?:boolean}[];
  readonly offer:{hostID:string;scope:string;expiresAt:number}|null;
  readonly code:string|null;
  readonly selected:string|null;
  readonly pending:boolean;
  readonly notifications?:boolean;
}
export interface MobileLauncherController {
  getSnapshot():MobileLauncherSnapshot;
  subscribe(listener:()=>void):()=>void;
  select(id:string):void;
  pair():Promise<void>;
  resume():Promise<void>;
  readLink(text:string):Promise<boolean>;
  forget(id:string):Promise<void>;
  setNotifications(id:string,on:boolean):Promise<void>;
  refresh():Promise<void>;
  checkConnection():void;
  cancel():void;
  dispose():void;
}
export function RemoteMobileLauncher(props:{controller:MobileLauncherController;productName:string;copy?:Record<string,string>;scopeLabels?:Record<string,string>;standalone?:boolean;installForNotifications?:boolean}):ReactElement;
