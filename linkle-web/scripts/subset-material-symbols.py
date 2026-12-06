#!/usr/bin/env python3
"""Subset Material Symbols Outlined TTF to the exact icon ligatures used by Linkle.

Usage (requires fonttools + brotli, e.g. via uv):
    uv run --with fonttools --with brotli python scripts/subset-material-symbols.py /path/to/MaterialSymbolsOutlined.ttf
"""

import os
import sys
from pathlib import Path
from fontTools.subset import Options, Subsetter
from fontTools.ttLib import TTFont

ICONS = sorted({
    "account_circle",
    "add",
    "add_circle",
    "admin_panel_settings",
    "album",
    "arrow_upward",
    "bolt",
    "cancel",
    "chat",
    "chat_bubble",
    "check",
    "checklist",
    "chevron_left",
    "chevron_right",
    "close",
    "cloud_off",
    "dark_mode",
    "delete",
    "dns",
    "dock_to_right",
    "download",
    "drag_indicator",
    "edit",
    "equalizer",
    "expand_less",
    "expand_more",
    "favorite",
    "folder_open",
    "format_align_center",
    "format_align_left",
    "format_align_right",
    "graphic_eq",
    "grid_view",
    "group",
    "hourglass_empty",
    "keyboard_arrow_down",
    "library_add",
    "library_music",
    "light_mode",
    "link",
    "lock",
    "lyrics",
    "meeting_room",
    "movie",
    "music_note",
    "picture_in_picture_alt",
    "play_arrow",
    "play_circle",
    "playlist_add",
    "playlist_add_check",
    "queue_music",
    "refresh",
    "remove",
    "restart_alt",
    "search",
    "send",
    "settings",
    "sync",
    "terminal",
    "touch_app",
    "tune",
    "videocam_off",
    "view_column",
})


def main() -> None:
    if len(sys.argv) < 2:
        sys.exit("Usage: subset-material-symbols.py <source-ttf> [output-woff2]")
    src = Path(sys.argv[1])
    dst = Path(sys.argv[2]) if len(sys.argv) > 2 else Path(__file__).resolve().parent.parent / "src/assets/fonts/material-symbols-outlined.woff2"

    font = TTFont(src)
    cmap = font.getBestCmap()
    icon_sequences = {tuple(cmap[ord(ch)] for ch in name): name for name in ICONS}

    found = {}
    for lookup in font["GSUB"].table.LookupList.Lookup:
        for raw_sub in lookup.SubTable:
            sub = getattr(raw_sub, "ExtSubTable", raw_sub)
            if not hasattr(sub, "ligatures"):
                continue
            new_ligs = {}
            for first_glyph, lig_list in sub.ligatures.items():
                kept = []
                for lig in lig_list:
                    seq = (first_glyph,) + tuple(lig.Component)
                    if seq in icon_sequences:
                        kept.append(lig)
                        found[icon_sequences[seq]] = lig.LigGlyph
                if kept:
                    new_ligs[first_glyph] = kept
            sub.ligatures = new_ligs

    missing = set(ICONS) - set(found.keys())
    if missing:
        sys.exit(f"Missing icons in source font: {sorted(missing)}")

    opts = Options()
    opts.flavor = "woff2"
    opts.layout_features = ["*"]
    opts.desubroutinize = True
    opts.hinting = True
    opts.glyph_names = False

    subsetter = Subsetter(options=opts)
    subsetter.populate(text="".join(sorted(set("".join(ICONS) + " "))))
    subsetter.subset(font)
    font.save(dst)
    print(f"Wrote {dst} ({os.path.getsize(dst)} bytes, {len(ICONS)} icons)")


if __name__ == "__main__":
    main()
