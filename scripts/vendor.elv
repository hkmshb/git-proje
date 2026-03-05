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


vendor-css

echo (styled "done!" green)
