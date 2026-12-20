#!/usr/bin/env python3
"""Lee archivos de una ISO9660 remota con peticiones HTTP por rangos.

Sirve para inspeccionar los menús de arranque de las distribuciones sin
descargar la imagen completa.

Uso:
  isohttp.py URL ls  /ruta/dir
  isohttp.py URL cat /ruta/archivo
  isohttp.py URL get /ruta/archivo destino
"""
import struct
import sys
import urllib.request

SECTOR = 2048


class RemoteISO:
    def __init__(self, url):
        self.url = url
        self.cache = {}
        pvd = self.read(16 * SECTOR, SECTOR)
        if pvd[1:6] != b"CD001":
            raise SystemExit("no es ISO9660")
        self.root = self.parse_record(pvd[156:156 + 34])

    def read(self, off, n):
        if n <= 0:
            return b""
        key = (off, n)
        if key in self.cache:
            return self.cache[key]
        req = urllib.request.Request(self.url, headers={
            "Range": "bytes=%d-%d" % (off, off + n - 1),
            "User-Agent": "speech-enabled-boot-research"})
        with urllib.request.urlopen(req) as r:
            data = r.read()
        self.cache[key] = data
        return data

    @staticmethod
    def parse_record(b):
        ln = b[0]
        extent = struct.unpack("<I", b[2:6])[0]
        size = struct.unpack("<I", b[10:14])[0]
        flags = b[25]
        nlen = b[32]
        name = b[33:33 + nlen]
        # Nombre Rock Ridge (entrada NM) en el área de uso del sistema.
        su = 33 + nlen + (1 - nlen % 2)
        rr = None
        i = su
        while i + 4 <= ln:
            sig, l = b[i:i + 2], b[i + 2]
            if l == 0:
                break
            if sig == b"NM":
                rr = (rr or b"") + b[i + 5:i + l]
            i += l
        if rr is not None:
            nm = rr.decode("utf-8", "replace")
        elif name in (b"\x00", b"\x01"):
            nm = name.decode()
        else:
            nm = name.decode("latin-1").split(";")[0].rstrip(".")
        return {"name": nm, "extent": extent, "size": size, "dir": bool(flags & 2)}

    def listdir(self, rec):
        data = self.read(rec["extent"] * SECTOR, rec["size"])
        out, i = [], 0
        while i < len(data):
            ln = data[i]
            if ln == 0:
                i = (i // SECTOR + 1) * SECTOR
                continue
            r = self.parse_record(data[i:i + ln])
            if r["name"] not in ("\x00", "\x01"):
                out.append(r)
            i += ln
        return out

    def lookup(self, path):
        rec = self.root
        for part in [p for p in path.split("/") if p]:
            for r in self.listdir(rec):
                if r["name"].lower() == part.lower():
                    rec = r
                    break
            else:
                raise SystemExit("no existe: " + path)
        return rec


def main():
    if len(sys.argv) < 4:
        raise SystemExit(__doc__)
    iso = RemoteISO(sys.argv[1])
    cmd, path = sys.argv[2], sys.argv[3]
    rec = iso.lookup(path)
    if cmd == "ls":
        for r in iso.listdir(rec):
            print(("d " if r["dir"] else "- ") + "%10d  %s" % (r["size"], r["name"]))
    elif cmd == "cat":
        sys.stdout.write(iso.read(rec["extent"] * SECTOR, rec["size"]).decode("utf-8", "replace"))
    elif cmd == "get":
        with open(sys.argv[4], "wb") as f:
            f.write(iso.read(rec["extent"] * SECTOR, rec["size"]))


if __name__ == "__main__":
    try:
        main()
    except OSError as e:
        raise SystemExit("error de red: %s" % e)
