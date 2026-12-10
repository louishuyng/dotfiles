#! /bin/bash
set -e

# Flat, terminal-like Rex chrome. Rex keeps appearance in its app defaults, not init.lua,
# and documents none of these keys: they come from the app binary (Rex Beta, 2026-12).
d=com.superlogical.rex

defaults write "$d" Workspace.interfaceStyle useTheme # tint the interface with the theme; was modern
defaults write "$d" Workspace.usesPaneGlass -bool false
defaults write "$d" Workspace.showsSpecularHighlights -bool false
defaults write "$d" Workspace.terminalSelectionRoundedCorners -bool false
defaults write "$d" Workspace.animationStyle snappy # was natural
