#!/usr/bin/env python3
"""Muestra las cabeceras de un archivo cpio "newc" (una línea por entrada).

Sirve para comparar dos initramfs que deberían ser idénticos.
Uso: zstd -dc initrd.img | python3 tools/cpio-headers.py
"""
import sys

FIELDS = ("ino", "mode", "uid", "gid", "nlink", "mtime", "size",
          "devmaj", "devmin", "rdevmaj", "rdevmin", "namesize", "check")

data = sys.stdin.buffer.read()
off = 0
while off < len(data):
    if data[off:off + 6] != b"070701":
        sys.exit("cabecera inválida en %d" % off)
    vals = [int(data[off + 6 + 8 * i: off + 14 + 8 * i], 16) for i in range(13)]
    h = dict(zip(FIELDS, vals))
    name = data[off + 110: off + 110 + h["namesize"] - 1].decode("utf-8", "replace")
    print(" ".join("%s=%x" % (k, h[k]) for k in FIELDS if k != "namesize"), name)
    off += 110 + h["namesize"]
    off = (off + 3) & ~3
    off += h["size"]
    off = (off + 3) & ~3
    if name == "TRAILER!!!":
        break
print("fin en", off, "de", len(data))
