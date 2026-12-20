#!/bin/bash
# Speech-Enabled Boot — instala lo necesario para compilar (build) o para las pruebas
# en QEMU (e2e) en Ubuntu 24.04. Lo usa la CI; sirve también en una máquina
# propia. Go se instala aparte (versión de go.mod).
# Uso: sudo scripts/ci-deps.sh build|e2e|wine
set -euo pipefail
BUILD="gcc curl zstd cpio kmod grub-common grub-pc-bin grub-efi-amd64-bin xorriso mtools dosfstools binutils faketime"
E2E="$BUILD qemu-system-x86 ovmf exfat-fuse ntfs-3g parted python3 e2fsprogs"
case ${1:-} in
    build) PKGS=$BUILD ;;
    e2e) PKGS=$E2E ;;
    wine) PKGS=wine64 ;;
    *) echo "uso: $0 build|e2e|wine" >&2; exit 2 ;;
esac
export DEBIAN_FRONTEND=noninteractive
apt-get update -qq
# shellcheck disable=SC2086
apt-get install -y -qq --no-install-recommends $PKGS >/dev/null
