'use strict';

// Every html-minifier-terser release up to 8.0.0 has known denial-of-service
// and script injection advisories, and none is patched. Docusaurus and
// html-webpack-plugin only use it to make the generated pages smaller, so the
// site publishes them as rendered. Remove it, with its override, when a
// patched release exists.
module.exports = { minify: async (html) => html };
