#!/bin/sh
# Puts Geer into your home folder. Needs no admin rights and no network.
#   sh install.sh            install or update
#   sh install.sh --remove   take it away again
set -eu

here=$(cd "$(dirname "$0")" && pwd)
home="${XDG_DATA_HOME:-$HOME/.local/share}/geer"
bin="$HOME/.local/bin"

forget() {
    # Only what this script put there.
    for part in bin engine docs examples; do
        rm -rf "${home:?}/$part"
    done
    rmdir "$home" 2>/dev/null || true
    if [ "$(readlink "$bin/geer" 2>/dev/null)" = "$home/bin/geer" ]; then
        rm -f "$bin/geer"
    fi
}

if [ "${1:-}" = "--remove" ]; then
    forget
    rm -rf "${XDG_CACHE_HOME:-$HOME/.cache}/geer"
    rm -rf "${XDG_CONFIG_HOME:-$HOME/.config}/geer"
    echo "Geer is gone."
    exit 0
fi

if [ "$here" = "$home" ]; then
    echo "Geer already lives in this folder. Run install.sh from the unpacked download." >&2
    exit 1
fi
if [ -e "$bin/geer" ] && [ ! -L "$bin/geer" ]; then
    echo "$bin/geer is another program, so I left it alone. Move it away and try again." >&2
    exit 1
fi

forget
mkdir -p "$home" "$bin"
for part in bin engine docs examples; do
    cp -R "$here/$part" "$home/"
done
ln -sf "$home/bin/geer" "$bin/geer"

echo "Checking that everything works. The first time takes a moment."
"$bin/geer" doctor

case ":$PATH:" in
    *":$bin:"*) echo "Ready. Try: geer run $home/examples/guess.geer" ;;
    *) echo "Ready. $bin is not on your PATH yet. Add this line to ~/.profile and open a new terminal:"
       echo "    export PATH=\"\$HOME/.local/bin:\$PATH\"" ;;
esac
