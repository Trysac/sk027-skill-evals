#!/bin/sh
# Append one case to a cases file.
# Usage: sh new-case.sh cases.jsonl <id> <positive|negative|quality> "<prompt>" <criterion>[,<criterion>...]
# Prints the line it appended. Exit 2 on bad input. No network, no environment reads.
[ $# -eq 5 ] || { echo "usage: new-case.sh cases.jsonl id kind prompt criteria" >&2; exit 2; }
file=$1; id=$2; kind=$3; prompt=$4; crit=$5
case $kind in positive|negative|quality) ;; *) echo "new-case.sh: kind must be positive, negative or quality" >&2; exit 2 ;; esac
case $id in *[!A-Za-z0-9._-]*|"") echo "new-case.sh: id may use letters, digits, dot, dash and underscore" >&2; exit 2 ;; esac
if [ -f "$file" ] && grep -q "\"id\":\"$id\"" "$file"; then echo "new-case.sh: id $id already exists in $file" >&2; exit 2; fi
esc=$(printf '%s' "$prompt" | sed 's/\\/\\\\/g; s/"/\\"/g')
list=$(printf '%s' "$crit" | sed 's/[^A-Za-z0-9._,-]//g; s/,/","/g')
line=$(printf '{"id":"%s","kind":"%s","prompt":"%s","criteria":["%s"]}' "$id" "$kind" "$esc" "$list")
printf '%s\n' "$line" >> "$file"
printf '%s\n' "$line"
