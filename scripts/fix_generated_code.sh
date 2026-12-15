#!/bin/sh
# PieChart has both `_type` and `type` properties, which openapi-generator 6.1.0 both names `Type` in Go.
# Rename the optional `type` property to `DisplayType` so the package compiles. JSON names do not change.

set -e

FILE="$1/model_pie_chart.go"

perl -0pi -e '
  $n = 0;
  $n += s/^\tType \*string (`json:"type,)/\tDisplayType *string $1/m;
  $n += s{(// GetType returns the Type field value if set.*?\to\.Type = &v\n\})}{ (my $b = $1) =~ s/Type/DisplayType/g; $b }se;
  $n += s/if o\.Type != nil \{\n\t\ttoSerialize\["type"\] = o\.Type\n/if o.DisplayType != nil {\n\t\ttoSerialize["type"] = o.DisplayType\n/;
  die "fix_generated_code.sh: expected 3 PieChart replacements in $ARGV, made $n\n" unless $n == 3;
' "$FILE"
