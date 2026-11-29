#compdef figlet-font-preview

_arguments -S \
  '--center[centre the rendered text in the preview]' \
  '--right[right-align the rendered text in the preview]' \
  '--no-fill[start with Fill background off]' \
  '--theme=[colours for a light or dark terminal]:theme:(auto light dark)' \
  '*--font-dir=[extra directory to search for fonts]:directory:_files -/' \
  '--version[print version and exit]' \
  '(- *)--help[print usage and exit]'
