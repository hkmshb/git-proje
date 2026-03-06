#!/usr/bin/env elvish

var node-dir    = ./node_modules
var vendor-dir  = ./assets/vendor


fn vendor-css {
  echo (styled "vendoring css ..." yellow)

  # clear
  rm -rf $vendor-dir/{css,fonts}
  mkdir -p $vendor-dir/{css,fonts}

  cp -r $node-dir/bulma/css/bulma.min.css $vendor-dir/css/
  cp -r $node-dir/@mdi/font/css/materialdesignicons.min.css $vendor-dir/css/mdi.min.css
  cp -r $node-dir/@mdi/font/fonts/* $vendor-dir/fonts
}

fn vendor-js {
  echo (styled "vendoring js ..." yellow)

  # clear & re-cache
  rm -rf $vendor-dir/js
  mkdir -p $vendor-dir/js

  cp -r $node-dir/htmx.org/dist/htmx.min.js $vendor-dir/js/
  cp -r $node-dir/alpinejs/dist/module.esm.min.js $vendor-dir/js/alpinejs.esm.min.js
}


vendor-css
vendor-js

echo (styled "done!" green)
