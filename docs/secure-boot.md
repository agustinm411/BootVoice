# Arranque seguro (Secure Boot)

Muchas computadoras con Windows 8 o posterior tienen activado el arranque
seguro. Ventoy funciona con él, pero la primera vez que se usa la memoria en
cada computadora hay que registrar la clave de Ventoy. Ese paso lo hace un
programa de la computadora (MokManager) que no tiene voz. Esta guía da las
teclas exactas para hacerlo sin ver la pantalla.

Se hace **una sola vez por computadora**. Después, Speech-Enabled Boot arranca y habla
como siempre.

Si su computadora no tiene arranque seguro activado, o ya registró la clave
antes, no hace falta nada de esto: Speech-Enabled Boot habla en menos de un minuto.

## Cómo saber si hace falta

Arranque desde la memoria. Si pasa un minuto sin voz ni pitidos, y la memoria
funciona en otras computadoras, probablemente el arranque seguro la está
deteniendo. Siga los pasos.

## Pasos

Pulse cada tecla una vez y espere un segundo entre tecla y tecla.

1. Arranque desde la memoria USB y espere 20 segundos. La pantalla muestra un
   aviso de error de verificación.
2. Pulse **Enter**. Tiene 10 segundos para el paso siguiente.
3. Pulse **Enter** otra vez. Se abre el menú de gestión de claves.
4. Pulse **Flecha abajo** y **Enter**: "Registrar clave desde un disco"
   (Enroll key from disk).
5. Pulse **Enter**: elige la memoria (su nombre es VTOYEFI).
6. Pulse **Flecha abajo** tres veces y **Enter**: elige el archivo de la clave
   de Ventoy.
7. Pulse **Flecha abajo** y **Enter**: "Continuar".
8. Pulse **Flecha abajo** y **Enter**: "Sí".
9. Pulse **Enter**: "Reiniciar".

Espere hasta un minuto: Speech-Enabled Boot debe hablar.

## Si no funciona

- Si en el paso 2 o 3 pasaron más de 10 segundos, la computadora sigue sola y
  vuelve al aviso de error o se reinicia. Apáguela manteniendo el botón de
  encendido 5 segundos y empiece de nuevo.
- Si la computadora tiene otros discos, en el paso 5 la lista puede tener más
  de un nombre y la memoria puede no ser el primero. Si después de reiniciar
  sigue sin voz, repita todo y en el paso 5 pulse **Flecha abajo** una vez
  antes de **Enter**. Si en algún momento quiere salir sin cambiar nada,
  pulse **Escape** varias veces.
- Registrar la clave equivocada no se puede hacer por error: hace falta elegir
  el archivo de la clave y confirmar con "Sí".
- Otra opción es desactivar el arranque seguro en la configuración de la
  computadora (BIOS/UEFI). Esa pantalla es visual y cambia en cada marca; pida
  ayuda a una persona vidente.

## Qué hace cada paso

Ventoy no está firmado por Microsoft, así que el primer programa de arranque
(shim) no lo deja continuar hasta que su clave esté en la lista de claves
permitidas de la computadora (MOK). Speech-Enabled Boot en sí sí arranca con la cadena
firmada de Ubuntu (shim y GRUB firmados, núcleo firmado por Canonical).

La secuencia de teclas se prueba en QEMU con
`sudo tests/e2e/secureboot_qemu.sh out`, con Ventoy 1.1.19. Otras versiones
de Ventoy pueden cambiar el orden de los archivos del paso 6.
