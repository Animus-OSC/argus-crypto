#!/bin/bash
# Which word makes code/tests/shell/state.c of note 000007 fail?
#
# The test calls the shell with two keys and compares what is left in the registers. On x86-64 it takes them from an
# XSAVE image: 512 bytes of legacy state, a header of 64 bytes, then the upper halves. The header holds no register. Its
# first word, XSTATE_BV, tells which parts of the state the processor counts as in use, and a processor may set or clear
# such a bit at any time. This script builds the test twice from the note's own files: once so that it lists each word
# that differs, and once with the header left out. The control, in which the shell clears nothing, has to be caught.
set -uo pipefail
C=$PWD/code W=$(mktemp -d); trap 'rm -rf "$W"' EXIT
bad=0
say() { [ "$1" = PASS ] || bad=1; echo "$1 $2 0"; echo "    $3"; }
compare='for (int i = 0; k && i < REGS; i++) r += secret(regs0[i], regs[i]);'
[ "$(grep -cF "$compare" "$C/tests/shell/state.c")" = 1 ] || { echo "the test is not the reviewed one" >&2; exit 2; }
# An XSAVE image of REGS words: word 64 is XSTATE_BV, and words 64 to 71 are the header.
list='for (int i = 0; k \&\& i < REGS; i++) if (secret(regs0[i], regs[i])) { r++; fprintf(stderr, "%d %llx\\n", i, (unsigned long long)(regs0[i] ^ regs[i])); }'
skip='for (int i = 0; k \&\& i < REGS; i++) if (i < 64 || i > 71) r += secret(regs0[i], regs[i]);'
sed "s/^\( *\)for (int i = 0; k && i < REGS; i++) r += .*/\1$list/" "$C/tests/shell/state.c" > "$W/list.c"
sed "s/^\( *\)for (int i = 0; k && i < REGS; i++) r += .*/\1$skip/" "$C/tests/shell/state.c" > "$W/skip.c"
harden=$(sed -n 's/^HARDEN = //p' "$C/shell/Makefile")
for code in x64 c; do make -s -C "$C/shell" CODE=$code OUT="$W/$code" || { echo "the shell does not build" >&2; exit 2; }; done
build() { # build SOURCE PROGRAM SET CODE FLAGS
    gcc -w $harden $5 -DSET=$3 -I"$C/shell" -I"$C/$3/$4" "$W/$1.c" "$W/$4/code$3.o" -o "$W/$2-$3-$4" || { echo "the test does not build" >&2; exit 2; }
}
builds='44-x64 44-c 65-x64 65-c 87-x64 87-c'
for b in $builds; do for program in list skip; do build $program $program ${b/-/ } ""; done; build skip control ${b/-/ } -DCONTROL; done
runs=0 failed=0 clean=0 caught=0 controls=0
: > "$W/words"
for b in $builds; do
    for round in 1 2 3; do
        "$W/list-$b" > "$W/out" 2>> "$W/words" || failed=$((failed + 1))
        "$W/skip-$b" > "$W/out" && grep -q ' 0 register and 0 stack words differ;.* passed$' "$W/out" && clean=$((clean + 1))
        runs=$((runs + 1))
    done
    "$W/control-$b" > "$W/out"; grep -qE ' [1-9][0-9]* register and [1-9][0-9]* stack words differ;.* FAILED$' "$W/out" && caught=$((caught + 1))
    controls=$((controls + 1))
done
words=$(wc -l < "$W/words") outside=$(awk '$1 != 64' "$W/words" | wc -l) bits=$(awk '{print $2}' "$W/words" | sort -u | xargs)
if [ "$outside" = 0 ]; then say PASS xsave/only-in-use-bitmap "as written the test failed in $failed of $runs runs; all $words differing words are word 64, XSTATE_BV; bits that changed: ${bits:-none}"
else say FAIL xsave/only-in-use-bitmap "$outside of $words differing words lie outside XSTATE_BV"; fi
if [ $clean = $runs ]; then say PASS xsave/no-register-differs "without the header no register and no stack word differs in $runs runs"
else say FAIL xsave/no-register-differs "a register or stack word differs in $((runs - clean)) of $runs runs"; fi
if [ $caught = $controls ]; then say PASS xsave/control-is-caught "a shell that clears nothing is caught in all $controls builds, also without the header"
else say FAIL xsave/control-is-caught "the control is missed in $((controls - caught)) of $controls builds"; fi
[ $bad = 0 ] && echo PASS || echo FAIL
exit $bad
