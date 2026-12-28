import {test} from "node:test";
import assert from "node:assert/strict";
import {createElement as h} from "react";
import {renderToStaticMarkup} from "react-dom/server";
import {RemoteMobileLauncher} from "./remote-mobile.js";
import {mobileLocale,mobileLocales} from "./remote-mobile-locales.js";
test("mobile launcher explains the first run without initiating effects on SSR",()=>{
  let calls=0;
  const controller={getSnapshot(){calls++;throw Error("SSR must be neutral");},subscribe(){calls++;return()=>{};},resume(){calls++;},pair(){calls++;}};
  const html=renderToStaticMarkup(h(RemoteMobileLauncher,{controller,productName:"Fixture Connect"}));
  assert.match(html,/Fixture Connect/);
  assert.match(html,/Connect your computer/);
  assert.doesNotMatch(html,/Your computers/);
  assert.doesNotMatch(html,/Connected/);
  assert.equal(calls,0);
});
test("every launcher language covers the same text",()=>{
  const keys=Object.keys(mobileLocales.en.copy).sort();
  for(const locale of Object.values(mobileLocales)) {
    assert.deepEqual(Object.keys(locale.copy).sort(),keys);
    assert.ok(Object.values(locale.copy).every(value=>value.trim()));
  }
  assert.equal(mobileLocale(["fr-FR","pt-PT"]).lang,"pt-BR");
  assert.equal(mobileLocale(["es-MX"]).lang,"es");
  assert.equal(mobileLocale(undefined).lang,"en");
});
