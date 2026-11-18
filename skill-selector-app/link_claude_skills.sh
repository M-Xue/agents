#!/bin/sh

# Points Claude Code's personal config at this workspace:
#
#   $CLAUDE_DIR/skills     -> <workspace>/skills     (default CLAUDE_DIR=~/.claude)
#   $CLAUDE_DIR/CLAUDE.md  -> <workspace>/AGENTS.md
#
# Claude Code loads personal skills from ~/.claude/skills only; it does not
# scan ~/.agents/skills. Replacing that directory with a symlink to the
# workspace's skills/ makes every skill the selector exposes available to
# Claude Code too. Anything already at ~/.claude/skills is moved to
# ~/.claude/skills-old rather than deleted; an empty directory is simply
# removed.
#
# A backup never overwrites an earlier one: when skills-old is taken the next
# free name of skills-old-2, skills-old-3, ... is used, and likewise for
# CLAUDE.md-old. So a conflict never stops the script.
#
# Likewise Claude Code reads global instructions from ~/.claude/CLAUDE.md,
# while other agents read AGENTS.md. Linking the former to the workspace's
# AGENTS.md keeps a single copy. If AGENTS.md does not exist yet, an existing
# CLAUDE.md is moved there so its content is kept; failing that an empty
# AGENTS.md is created. If both exist, CLAUDE.md is moved to CLAUDE.md-old
# rather than deleted.
#
# Re-running is a no-op once the links are in place.
#
# install.sh runs this after building the selector; it can also be run on its
# own from any directory.

set -eu

CLAUDE_DIR="${CLAUDE_DIR:-$HOME/.claude}"

# This script sits in skill-selector-app/, whose parent is the agents
# workspace root.
app_dir=$(CDPATH='' cd -- "$(dirname -- "$0")" && pwd)
workspace_root=$(dirname "$app_dir")

exposed_dir="$workspace_root/skills"
claude_skills="$CLAUDE_DIR/skills"

agents_md="$workspace_root/AGENTS.md"
claude_md="$CLAUDE_DIR/CLAUDE.md"

# Canonical path of a directory, or empty when it does not resolve to one.
resolve_dir() {
    (CDPATH='' cd -P -- "$1" 2>/dev/null && pwd -P)
}

unused_backup_path() {
    candidate="$1-old"
    suffix=2
    while [ -L "$candidate" ] || [ -e "$candidate" ]; do
        candidate="$1-old-$suffix"
        suffix=$((suffix + 1))
    done
    printf '%s\n' "$candidate"
}

move_to_backup() {
    backup=$(unused_backup_path "$1")
    mv "$1" "$backup"
    printf '%s\n' "moved existing $1 to $backup"
}

mkdir -p "$exposed_dir" "$CLAUDE_DIR"

# --- skills directory -------------------------------------------------------

if [ -L "$claude_skills" ] && [ "$(resolve_dir "$claude_skills")" = "$(resolve_dir "$exposed_dir")" ]; then
    printf '%s\n' "correct symlink already exists: $claude_skills -> $exposed_dir"
else
    if [ -L "$claude_skills" ] || [ -e "$claude_skills" ]; then
        if [ ! -L "$claude_skills" ] && [ -d "$claude_skills" ] && [ -z "$(ls -A "$claude_skills")" ]; then
            rmdir "$claude_skills"
        else
            move_to_backup "$claude_skills"
        fi
    fi

    ln -s "$exposed_dir" "$claude_skills"
    printf '%s\n' "linked $claude_skills -> $exposed_dir"
fi

# --- CLAUDE.md -> AGENTS.md -------------------------------------------------

# Already linked to the right place: nothing to do. Compare the raw link
# target, since AGENTS.md is a file and may not exist yet.
if [ -L "$claude_md" ] && [ "$(readlink "$claude_md")" = "$agents_md" ]; then
    printf '%s\n' "correct symlink already exists: $claude_md -> $agents_md"
    exit 0
fi

if [ -L "$claude_md" ] || [ -e "$claude_md" ]; then
    if [ -L "$claude_md" ]; then
        # A link to somewhere else; drop it, nothing of value is lost.
        rm "$claude_md"
        printf '%s\n' "removed stale symlink $claude_md"
    elif [ -f "$claude_md" ] && [ ! -e "$agents_md" ]; then
        # No AGENTS.md yet: adopt the existing CLAUDE.md as it.
        mv "$claude_md" "$agents_md"
        printf '%s\n' "moved existing $claude_md to $agents_md"
    else
        move_to_backup "$claude_md"
    fi
fi

if [ ! -e "$agents_md" ]; then
    : > "$agents_md"
    printf '%s\n' "created empty $agents_md"
fi

ln -s "$agents_md" "$claude_md"
printf '%s\n' "linked $claude_md -> $agents_md"
