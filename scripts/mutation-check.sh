#!/usr/bin/env bash
# Mutation lane (ADR-0016): run gremlins over the shipped code and compare the
# surviving (LIVED) mutants with the committed list of known survivors.
#
#   scripts/mutation-check.sh            run gremlins, then check
#   scripts/mutation-check.sh --report R check an existing gremlins JSON report
#   scripts/mutation-check.sh --print    run gremlins, print current survivors
#
# The list only shrinks: a new survivor fails, and so does a listed survivor
# that is now killed (remove its line). Never add a line to make this pass.
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"
LIST=testdata/mutation/known-survivors.txt
REPORT="${TMPDIR:-/tmp}/gremlins-report.json"

# mode is one of: run (run gremlins, then check), report (check an existing
# report), print (run gremlins, print the survivors).
case "${1:-}" in
  "") mode=run ;;
  --report) mode=report; REPORT="${2:?usage: $0 --report FILE}" ;;
  --print) mode=print ;;
  *) echo "usage: $0 [--report FILE | --print]" >&2; exit 2 ;;
esac

if [ "$mode" != report ]; then
  gremlins unleash . \
    --exclude-files '^examples/' \
    --exclude-files '^internal/adrcheck/' \
    --confirm-kills 1 \
    --output "$REPORT" >&2
fi

lived=$(jq -r '.files[].mutations[] | select(.status == "LIVED") | .id' "$REPORT" | LC_ALL=C sort -u)

if [ "$mode" = print ]; then
  printf '%s\n' "$lived"
  exit 0
fi

known=$(grep -v '^[[:space:]]*\(#\|$\)' "$LIST" | awk '{print $1}' | LC_ALL=C sort -u)

# only_in A B prints the lines of sorted list A that are not in sorted list B.
only_in() {
  LC_ALL=C comm -23 <(printf '%s\n' "$1") <(printf '%s\n' "$2") | sed '/^$/d'
}
# indent prints each line of a newline-separated list, indented two spaces.
indent() {
  printf '%s\n' "$1" | sed 's/^/  /'
}

new=$(only_in "$lived" "$known")
gone=$(only_in "$known" "$lived")

jq -r '"Mutants: \(.mutants_total)  killed: \(.mutants_killed)  lived: \(.mutants_lived)  not covered: \(.mutants_not_covered)  efficacy: \(.test_efficacy)%  coverage: \(.mutations_coverage)%"' "$REPORT"

status=0
if [ -n "$new" ]; then
  echo "New surviving mutants (no test notices these changes):"
  indent "$new"
  echo "Rule: no new surviving mutant in shipped code (ADR-0016)."
  echo "Fix: add or tighten a test so the mutant is killed (gremlins unleash --mutant <id> reruns one)."
  echo "Escalate: an equivalent mutant (no behaviour can tell it apart) is listed only in a reviewed PR that"
  echo "          gives the reason on its line in $LIST. Never list a mutant just to pass (ADR-0010)."
  status=1
fi
if [ -n "$gone" ]; then
  echo "Listed survivors that are now killed or gone; delete their lines from $LIST:"
  indent "$gone"
  echo "Rule: the known-survivors list only shrinks and never goes stale (ADR-0016)."
  status=1
fi
[ "$status" -eq 0 ] && echo "Mutation lane: survivors match $LIST."
exit "$status"
