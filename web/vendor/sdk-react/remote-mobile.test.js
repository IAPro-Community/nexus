import {test} from "node:test";
import assert from "node:assert/strict";
import {createElement as h} from "react";
import {renderToStaticMarkup} from "react-dom/server";
import {RemoteMobileLauncher} from "./remote-mobile.js";
test("mobile launcher reuses machine picker without initiating effects on SSR",()=>{
  let calls=0;
  const controller={getSnapshot(){calls++;throw Error("SSR must be neutral");},subscribe(){calls++;return()=>{};},resume(){calls++;},pair(){calls++;}};
  const html=renderToStaticMarkup(h(RemoteMobileLauncher,{controller,productName:"Fixture Connect"}));
  assert.match(html,/Fixture Connect/);
  assert.match(html,/Authorized machines/);
  assert.match(html,/No authorized machines/);
  assert.doesNotMatch(html,/Secure channel admitted/);
  assert.equal(calls,0);
});
