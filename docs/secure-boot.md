# Arranque seguro (Secure Boot)

Muchos computadores con Windows 8 o posterior tienen activado el arranque
seguro. Ventoy funciona con él, pero la primera vez que se usa la memoria en
cada computador hay que registrar la clave de Ventoy. Ese paso lo hace un
programa del computador (MokManager) que no tiene voz. Esta guía da las
teclas exactas para hacerlo sin ver la pantalla.

Se hace **una sola vez por computador**. Después, Speech-Enabled Boot arranca y habla
como siempre.

Si tu computador no tiene arranque seguro activado, o ya registraste la clave
antes, no hace falta nada de esto: Speech-Enabled Boot habla en menos de un minuto.

## Cómo saber si hace falta

Arranca desde la memoria. Si pasa un minuto sin voz ni pitidos, y la memoria
funciona en otros computadores, probablemente el arranque seguro la está
deteniendo. Sigue los pasos.

## Pasos

Pulsa cada tecla una vez y espera un segundo entre tecla y tecla.

1. Arranca desde la memoria USB y espera 20 segundos. La pantalla muestra un
   aviso de error de verificación.
2. Pulsa **Enter**. Tienes 10 segundos para el paso siguiente.
3. Pulsa **Enter** otra vez. Se abre el menú de gestión de claves.
4. Pulsa **Flecha abajo** y **Enter**: "Registrar clave desde un disco"
   (Enroll key from disk).
5. Pulsa **Enter**: elige la memoria (su nombre es VTOYEFI).
6. Pulsa **Flecha abajo** tres veces y **Enter**: elige el archivo de la clave
   de Ventoy.
7. Pulsa **Flecha abajo** y **Enter**: "Continuar".
8. Pulsa **Flecha abajo** y **Enter**: "Sí".
9. Pulsa **Enter**: "Reiniciar".

Espera hasta un minuto: Speech-Enabled Boot debe hablar.

## Si no funciona

- Si en el paso 2 o 3 pasaron más de 10 segundos, el computador sigue solo y
  vuelve al aviso de error o se reinicia. Apágalo manteniendo el botón de
  encendido 5 segundos y empieza de nuevo.
- Si el computador tiene otros discos, en el paso 5 la lista puede tener más
  de un nombre y la memoria puede no ser el primero. Si después de reiniciar
  sigue sin voz, repite todo y en el paso 5 pulsa **Flecha abajo** una vez
  antes de **Enter**. Si en algún momento quieres salir sin cambiar nada,
  pulsa **Escape** varias veces.
- Registrar la clave equivocada no se puede hacer por error: hace falta elegir
  el archivo de la clave y confirmar con "Sí".
- Otra opción es desactivar el arranque seguro en la configuración del
  computador (BIOS/UEFI). Esa pantalla es visual y cambia en cada marca; pide
  ayuda a una persona vidente.

## Qué hace cada paso

Ventoy no está firmado por Microsoft, así que el primer programa de arranque
(shim) no lo deja continuar hasta que su clave esté en la lista de claves
permitidas del computador (MOK). Speech-Enabled Boot en sí sí arranca con la cadena
firmada de Ubuntu (shim y GRUB firmados, núcleo firmado por Canonical).

La secuencia de teclas se prueba en QEMU con
`sudo tests/e2e/secureboot_qemu.sh out`, con Ventoy 1.1.19. Otras versiones
de Ventoy pueden cambiar el orden de los archivos del paso 6.
