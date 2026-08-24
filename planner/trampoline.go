package planner

import "strings"

const shTrampoline = `#!/bin/sh
__DIR="$(cd "$(dirname "$0")" && pwd)"
# Find bin/ recursively up
while [ ! -d "$__DIR/bin" ]; do
		if [ "$__DIR" = "/" ]; then
				echo "Error: bin/ directory not found in any parent directory" >&2
				exit 1
		fi
		__DIR="$(dirname "$__DIR")"
done
__M=$(uname -m)
case "$__M" in
	x86_64) __APE="ape-x86_64" ;;
	aarch64) __APE="ape-aarch64" ;;
	arm64) __APE="ape-aarch64" ;;
	*) echo "Error: unsupported architecture: $__M" >&2; exit 1 ;;
esac
if [ -d /Applications ]; then
		# macOS
		__APE="${__APE}.macho"
else
		# Linux / other BSDs
		__APE="${__APE}.elf"
fi
export GCC_EXEC_PREFIX="${__DIR}/foo/bar/"
exec "${__DIR}/bin/${__APE}" "{{ EXE }}" "$@"
`

func getShTrampoline(exe string) string {
	return strings.ReplaceAll(shTrampoline, "{{ EXE }}", exe)
}
