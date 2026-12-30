#!/bin/sh
set -eu
magick -size 477x729 xc:white -fill black \
  -draw "path 'M61 132 Q145 107 228 154 V380 Q149 339 61 360 Z M249 154 Q332 107 416 132 V360 Q328 339 249 380 Z'" \
  -draw "path 'M34 166 H46 V380 Q134 357 216 397 H261 Q343 357 431 380 V166 H443 V400 Q345 382 267 417 H210 Q132 382 34 400 Z'" \
  -fill white -draw 'polygon 100,110 145,110 145,225 122,207 100,225' \
  -draw 'translate 341,212 rotate 30
         circle 0,0 46,0 rectangle -17,0 17,110 circle 0,110 17,110
         fill black polygon -21,-54 21,-54 21,3 0,16 -21,3
         circle 0,110 7,110' \
  -fill black -font /System/Library/Fonts/Supplemental/Georgia.ttf -gravity North \
  -pointsize 100 -annotate +0+447 Kindle -annotate +0+548 Tools \
  -alpha off -strip -define png:exclude-chunk=all "PNG24:$1"
