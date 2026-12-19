# Reglas prototipo

Reglas en prueba, que todavía no van en Bootvoice. El workflow "Voz en ISOs
reales" (`.github/workflows/a11y.yml`) las copia a la memoria
(`/bootvoice/a11y/rules`), donde reemplazan a las incluidas con el mismo id.

- `fedora-workstation.json`: activa Orca en la sesión live de Fedora 45 (hook
  pre-pivot de dracut). Orca y speech-dispatcher arrancan y hablan al inicio,
  pero luego no responden a Tab en QEMU (unos 6 s de voz). Ver
  `docs/fase3c2-informe.md`. Mientras tanto, Bootvoice solo da el aviso
  "Súper, Alt y S".
