'use strict';

// domutils <= 4.0.2 has known denial-of-service advisories, and domutils 4 no
// longer exports the node checks that cheerio-select 2 and css-select 5 call.
// This runs the patched release and adds back only those checks. Remove it,
// with its override, when cheerio-select supports domutils 4.
const { isTag, isCDATA, isText, isComment, isDocument, hasChildren } = require('domhandler');

module.exports = {
  ...require('domutils-patched'),
  isTag,
  isCDATA,
  isText,
  isComment,
  isDocument,
  hasChildren,
};
