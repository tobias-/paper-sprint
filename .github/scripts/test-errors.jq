# Escape workflow command values, including names supplied by subtests.
def escape: gsub("%"; "%25") | gsub("\r"; "%0D") | gsub("\n"; "%0A");
def property: escape | gsub(","; "%2C") | gsub(":"; "%3A");

group_by([.Package, .Test])[]
| select(any(.Action == "fail") and .[0].Test != null)
| .[0] as $test
| ($test.Package | ltrimstr($module) | ltrimstr("/")) as $dir
| ([.[] | select(.Action == "output") | .Output
    | capture("^\\s*(?<file>[^/\\s:]+[.]go):(?<line>[0-9]+):\\s*(?<message>.*)")] | first) as $loc
| (if $loc then
    ([$dir, $loc.file] | map(select(length > 0)) | join("/") | property) as $file
    | ",file=\($file),line=\($loc.line)"
  else "" end) as $position
| "::error title=Go test failed\($position)::\($test.Package | escape) / \($test.Test | escape)\(if $loc then " — " + ($loc.message | escape) else "" end)"
