#!/bin/bash
set -eo pipefail
cd "$(dirname "$0")"
node render.cjs render 0 870 | ffmpeg -y -loglevel warning -stats -f rawvideo -pixel_format rgba -video_size 1920x1080 -framerate 30 -i pipe:0 -vf 'scale=in_range=full:out_range=tv:out_color_matrix=bt709,format=yuv420p' -threads 6 -c:v libx264 -preset fast -crf 15 -g 60 -pix_fmt yuv420p -profile:v high -colorspace bt709 -color_trc bt709 -color_primaries bt709 -movflags +faststart -metadata title="Vayolaunch • 0.4.0" -an ../Vayolaunch-Clean.mp4
