#!/bin/sh
# One-time manual setup checklist: settings macOS doesn't expose via a plain
# `defaults` key on this OS version, or that would need sudo inside an
# unattended chezmoi script. Runs once per machine (chezmoi tracks it), and
# again only if this file's contents change.

cat <<'EOF'

=========================================================
  Manual macOS setup checklist (one-time, not scriptable)
=========================================================

Lock/sleep timing (System Settings > Lock Screen):
  - "Turn display off after" (currently ~5 min via pmset)
  - "Require password after screen saver begins or display
     is turned off" -> set your preferred delay
  Not stored in any readable `defaults` key on this macOS
  version, and `pmset` requires sudo, so this stays manual.

Spaces (Mission Control):
  - Ensure exactly 2 Spaces exist: work = space 1,
    personal = space 2 (matches dot_hammerspoon/apps.lua)

Trackball (LinearMouse is the only pointer manager):
  - Uninstall KensingtonWorks if it is on this machine. Its
    driver extension changes the pointer speed before
    LinearMouse gets the events, so the two stack.
  - Open LinearMouse and grant it Accessibility access.
  - Turn on "Start at login" in LinearMouse.
  The pointer speed and acceleration come from
  ~/.config/linearmouse/linearmouse.json.

Displays:
  - Connect the 6K Dell over USB-C/Thunderbolt, not HDMI.
    The M1 Pro HDMI port is HDMI 2.0, so 6K runs at 30 Hz
    and the cursor stutters.

Google Cloud login (infrastructure repo):
  - gcloud auth login
  - gcloud auth application-default login
  - gcloud auth application-default set-quota-project mklv-infrastructure
  sops decrypts the infrastructure secrets with a Cloud KMS
  key through these credentials, and tofu reads its state
  with them. There is no key file to copy.

Finder sidebar (no supported CLI on macOS 26):
  - Connect once to smb://den/storage (Cmd-K) and save
    the password in the keychain, then chezmoi apply
    again so autofs gets ~/den-storage
  - Drag ~/den-storage into the sidebar Favorites

=========================================================

EOF
