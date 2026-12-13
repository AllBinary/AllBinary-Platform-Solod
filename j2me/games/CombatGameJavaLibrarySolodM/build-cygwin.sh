#!/usr/bin/env bash

# Own converter and runtime (2026-12): the Solod files now come from the Solod converter's own XSL (converter/solod),
# not from the Goose output translated as said below, and the runtime class files in worksolod J2SEForSolodLibrarySolodM are
# Solod source (the Goose route that first made them is retired: planned_language_build/solod/retired_goose_route).
# Checks (and when a C compiler is given builds and runs) the Solod files the Solod converter generated. The Solod files
# were once the Goose converter's output translated to Solod (the strict subset of Go that translates to C), so a project is one
# program like Goose, Jule and Mach: the hand written runtime, the Solod sources of the dependencies (META-INF/solod/src
# of their jars) and this project are copied to one tree and SolodProgramGenerator writes jprog/main.go (package main, one
# file: class ids, String literal vars, the runtime, every file, method dispatchers, field accessors, and a main that runs
# the static initializer of every class; classes of dependencies Maven does not add are reported). jprog is a Go module
# (go.mod requires solod.dev, replaced by the Solod source folder of so.exe). so translate checks it: the full Go type
# check (an undefined name, a type or argument count error, an unused local) plus Solod's own rules fail the project.
# The flags name the C compiler (MinGW gcc): so build builds the C it writes and the program runs every static initializer.
# Solod integration s1 (2026-12-12, C3/Teal/Mach/ASM check standard): the generator prints "Solod static initializers to
# run: N" and "Solod static initializers key: R" (R random per generation); the run's output (CR dropped) must END with
# exactly the line "Solod static initializers key: R" and then "Solod static initializers run: N (K left an exception)" with
# the generator's N and K = the number of "Solod static initializer X left exception ..." reports it printed (a Java
# throwable an initializer leaves is reported and the run goes on, as Java run without a device). A generator failure, a
# so translate (Go type) error, a generator finding, a gcc error, a crash or panic, a nonzero exit, a timeout
# (SOLOD_RUN_TIMEOUT, default 300 s), System.exit in an initializer (no key/count line) or a missing or fake count line
# fails the project; there are no retries. A build without the native build and run (no compiler in the flags or
# SOLOD_NATIVE=0) fails too: a check that runs nothing is not the check.
# This project's sources are written to <output>/src.
# Arguments: source_dir output_dir object_dir dependency_dir runtime_dir compiler "flags" artifactId fail_on_error
# SOLOD_EXE in the environment overrides the compiler (so.exe can move);
# SOLOD_GOCACHE is the Go build cache (default <object_dir>/go-cache: so translate runs go list, which needs one);
# GO_BIN is the folder of go.exe (default C:/Go/bin).

set -uo pipefail

export PATH="/usr/local/bin:/usr/bin:/bin:$PATH"
export LC_ALL=C

source_dir="$(cygpath -u "$1")"
output_dir="$(cygpath -u "$2")"
object_dir="$(cygpath -u "$3")"
dependency_dir="$(cygpath -u "$4")"
runtime_dir="$(cygpath -u "$5")"
compiler="$(cygpath -u "${SOLOD_EXE:-$6}")"
read -r -a native_flags <<< "$7"
artifact="$8"
fail_on_error="${9:-true}"
generator="G:/mnt/bc/mydev/work/allbinary_src/JavaAsXmlToLanguageLibraryM/src/main/java/org/allbinary/converter/solod/SolodProgramGenerator.java"

if [ ! -d "$source_dir" ]; then
    echo "No Solod sources: $source_dir"
    exit 0
fi

rm -rf "$output_dir" "$object_dir"
tree="$object_dir/tree"
mkdir -p "$output_dir/src" "$output_dir/modules/$artifact" "$tree"
cp -R "$source_dir/." "$output_dir/src/"
# The sources again under modules/<artifactId>: all dependency jars are unpacked into one folder, so a class two modules
# have (a platform variant and its No*/Null*/None* stub) is only told apart there
cp -R "$source_dir/." "$output_dir/modules/$artifact/"
cp -R "$runtime_dir/." "$tree/"
if [ -d "$dependency_dir/src" ]; then
    cp -R "$dependency_dir/src/." "$tree/"
fi
# A file more dependency modules have: the one of a module that is not a No*/Null*/None* stub, else the one with more
# functions (a superset satisfies code written against the smaller one), as for Goose, Jule and Mach
if [ -d "$dependency_dir/modules" ]; then
    perl -e '
        use strict;
        my ($modules, $target) = @ARGV;
        my %candidates;
        opendir(my $dir, $modules) or exit 0;
        my @names = sort grep { !/^\./ && -d "$modules/$_" } readdir($dir);
        closedir($dir);
        for my $module (@names) {
            my @stack = ("");
            while (@stack) {
                my $relative = shift @stack;
                my $path = $relative eq "" ? "$modules/$module" : "$modules/$module/$relative";
                if (-d $path) {
                    opendir(my $sub, $path) or next;
                    push @stack, map { $relative eq "" ? $_ : "$relative/$_" } grep { !/^\./ } readdir($sub);
                    closedir($sub);
                } elsif ($relative =~ /\.go$/) {
                    push @{$candidates{$relative}}, $module;
                }
            }
        }
        sub stub { return $_[0] =~ /^(No|Null|None)[A-Z]/ ? 1 : 0; }
        sub members {
            my ($file) = @_;
            open(my $in, "<", $file) or return 0;
            my $count = 0;
            while (my $line = <$in>) { $count++ if $line =~ /^func /; }
            close($in);
            return $count;
        }
        for my $relative (sort keys %candidates) {
            my @list = @{$candidates{$relative}};
            next if @list < 2;
            my $best = $list[0];
            for my $module (@list[1..$#list]) {
                my ($a, $b) = (stub($best), stub($module));
                if ($a != $b) {
                    $best = $module if $a;
                } elsif (members("$modules/$module/$relative") > members("$modules/$best/$relative")) {
                    $best = $module;
                }
            }
            print "Solod duplicate file $relative: using $best (of @list)\n";
            system("cp", "$modules/$best/$relative", "$target/$relative");
        }
    ' "$dependency_dir/modules" "$tree"
fi
cp -R "$source_dir/." "$tree/"
echo "Solod files: $(find "$source_dir" -type f -name '*.go' | wc -l)"

# A deep project folder plus a deep package can pass the Windows 260 character path limit, so the program is made in a
# short temporary copy of the tree. The program is the only Go file of the module folder jprog.
short_tree="$(mktemp -d /tmp/solodXXXXXX)"
trap 'rm -rf "$short_tree"' EXIT
cp -R "$tree/." "$short_tree/"
cd "$short_tree" || exit 1
generated="$(java "$generator" . jprog/main.go -clinits 2>&1)"
generator_status=$?
generated="$(echo "$generated" | tr -d '\r')"
if [ "$generator_status" != "0" ] || [ ! -f jprog/main.go ]; then
    echo "$generated" | tail -60
    echo "Solod generator failed: exit $generator_status"
    echo "Solod build failed: $artifact" >&2
    exit 1
fi
echo "$generated" | grep -v -E '^Solod program: (same name interface|a class of another package)|^Solod static initializers key: ' | head -60
to_run="$(echo "$generated" | grep -E '^Solod static initializers to run: [0-9]+$' | grep -o -E '[0-9]+$')"
key_line="$(echo "$generated" | grep -E '^Solod static initializers key: [0-9a-f]+$')"
# The classes the program has, so an optional dependency adder adds only classes no file defines
grep -h -o -E "^// j(class|interface) [A-Za-z0-9_]+" -r --include='*.go' . | grep -o -E '[A-Za-z0-9_]+$' | sort -u > "$object_dir/defined.txt"
cp jprog/main.go "$object_dir/"

# The Go module: solod.dev is the Solod source folder next to so.exe (its standard library: math, mem, strconv, time)
solod_root="$(cygpath -m "$(dirname "$compiler")")"
printf 'module jprog\n\ngo 1.22\n\nrequire solod.dev v0.0.0\n\nreplace solod.dev => %s\n' "$solod_root" > jprog/go.mod
go_bin="$(cygpath -u "${GO_BIN:-C:/Go/bin}")"
export PATH="$go_bin:$PATH"
gocache="${SOLOD_GOCACHE:-$(cygpath -m "$object_dir")/go-cache}"
mkdir -p "$(cygpath -u "$gocache")"
export GOCACHE="$gocache" GOFLAGS=-mod=mod GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local

# so translate: the Go type check of the whole program and its translation to C. Any error fails the project.
cd jprog || exit 1
output="$(timeout 1800 "$compiler" translate -o out . < /dev/null 2>&1)"
status=$?
echo "$output" | head -200
errors=0
if [ "$status" != "0" ]; then
    errors="$(echo "$output" | grep -c -E '\.go:[0-9]+:[0-9]+: ')"
    [ "$errors" = "0" ] && errors=1
fi
if [ "$errors" = "0" ] && [ ! -f out/main.c ]; then
    echo "Solod translate wrote no out/main.c"
    errors=1
fi
# A class no file of the program defines (an optional dependency of a dependency or a Java library class the runtime
# does not have), a member the program does not have or a function two files define: the project fails, so the
# dependency is added or the converter is fixed
findings="$(echo "$generated" | grep -c -E '^Solod (missing class|unresolved|duplicate function):')"
errors=$((errors + findings))
run_status=0
if [ "$errors" = "0" ] && { [ "${#native_flags[@]}" = "0" ] || [ "${SOLOD_NATIVE:-1}" = "0" ]; }; then
    echo "Solod check without the native build and run (no C compiler in the flags or SOLOD_NATIVE=0): not a check"
    run_status=1
elif [ "$errors" = "0" ]; then
    # The C Solod wrote built by the C compiler of the flags (its folder on the PATH for as and ld; MinGW needs
    # winpthreads for clock_gettime) with a distinctive executable name in the temporary tree, then run: it sets up the
    # runtime and runs the static initializer of every class
    cc="$(cygpath -u "${native_flags[0]}")"
    exe="allbinary_solod_${artifact}_clinits.exe"
    build="$(PATH="$(dirname "$cc"):$PATH" CC="$(basename "$cc" .exe)" CFLAGS="-O0" LDFLAGS="-lpthread" timeout 1800 "$compiler" build -panic=exit -o "$exe" . < /dev/null 2>&1)"
    build_status=$?
    if [ "$build_status" = "0" ] && [ -f "$exe" ]; then
        run_timeout="${SOLOD_RUN_TIMEOUT:-300}"
        run_output="$(timeout "$run_timeout" "./$exe" < /dev/null 2>&1)"
        run_status=$?
        run_output="$(echo "$run_output" | tr -d '\r')"
        # (the runtime writes System.err lines as "[stderr] " + text on the one output stream)
        reports="$(echo "$run_output" | grep -E '^(\[stderr\] )?Solod static initializer .* left exception ')"
        echo "$reports" | grep -v '^$'
        report_count="$(echo "$reports" | grep -c -v '^$')"
        last_line="$(echo "$run_output" | grep -v -E '^[[:space:]]*$' | tail -1)"
        before_last="$(echo "$run_output" | grep -v -E '^[[:space:]]*$' | tail -2 | head -1)"
        run_problem=""
        if [ "$run_status" != "0" ]; then
            run_problem="Solod run failed: exit $run_status$([ "$run_status" = "124" ] && echo " (timeout $run_timeout s)")"
        elif [ -z "$to_run" ] || [ -z "$key_line" ]; then
            run_problem="Solod generator printed no 'Solod static initializers to run: N' or key line"
        elif [ "$last_line" != "Solod static initializers run: $to_run ($report_count left an exception)" ]; then
            run_problem="Solod the last run line is not 'Solod static initializers run: $to_run ($report_count left an exception)'"
        elif [ "$before_last" != "$key_line" ]; then
            run_problem="Solod the line before the count line is not this build's key line"
        fi
        if [ -n "$run_problem" ]; then
            echo "$run_output" | grep -v -E '^(\[stderr\] )?Solod static initializer .* left exception |^Solod static initializers key: ' | tail -20
            echo "$run_problem"
            run_status=1
        else
            echo "$last_line"
        fi
    else
        echo "$build" | grep -v -E '^\s*$' | tail -20
        echo "Solod build failed: no executable (so build exit $build_status)"
        run_status=1
    fi
    rm -f "$exe"
fi
if [ "$errors" = "0" ] && [ "$run_status" = "0" ]; then
    echo "Solod compiled: $artifact"
    exit 0
fi
echo "Solod errors: $errors (generator findings $findings, so translate exit $status, build and run exit $run_status)"
echo "Solod build failed: $artifact" >&2
if [ "$fail_on_error" = "true" ]; then
    exit 1
fi
exit 0
