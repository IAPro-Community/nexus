import type {ReactElement} from "react";
import type {RemoteLabels} from "./remote-connect.js";
export interface MobileLauncherSnapshot {
  readonly status:string;
  readonly machines:readonly {id:string;label:string;enrollment:"PENDING"|"LOCAL_APPROVED";presence:"UNKNOWN"}[];
  readonly offer:{hostID:string;scope:string;expiresAt:number}|null;
  readonly code:string|null;
  readonly selected:string|null;
  readonly pending:boolean;
}
export interface MobileLauncherController {
  getSnapshot():MobileLauncherSnapshot;
  subscribe(listener:()=>void):()=>void;
  select(id:string):void;
  pair():Promise<void>;
  resume():Promise<void>;
  refresh():Promise<void>;
  checkConnection():void;
  cancel():void;
  dispose():void;
}
export function RemoteMobileLauncher(props:{controller:MobileLauncherController;productName:string;labels?:RemoteLabels;copy?:Record<string,string>}):ReactElement;
