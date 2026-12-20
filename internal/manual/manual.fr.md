# Manuel d'utilisation de Speech-Enabled Boot

Version 0.0.1, décembre 2026.

Speech-Enabled Boot est un sélecteur parlant pour les clés USB avec Ventoy. Quand vous démarrez l'ordinateur sur la clé, une voix lit la liste des images (ISO, IMG, VHD, WIM, EFI) et vous choisissez au clavier laquelle démarrer. Vous n'avez pas besoin de voir l'écran.

Vous pouvez écouter ce manuel dans le programme : appuyez sur H ou F1. Flèche bas et flèche haut lisent le paragraphe suivant et le précédent. Flèche droite et flèche gauche passent à la section suivante et à la précédente. Échap ferme le manuel.

## Ce qu'il vous faut

- Une clé USB avec Ventoy. Testé avec Ventoy 1.1.19. Si votre clé n'a pas encore Ventoy, l'installateur pour Windows peut l'installer.
- Un ordinateur 64 bits (x86_64) qui démarre en mode UEFI ou BIOS classique.
- Pour entendre la voix : une carte son, un casque USB, ou un écran ou un téléviseur avec son branché en HDMI ou DisplayPort. Sans son, le programme utilise des bips du haut-parleur interne de l'ordinateur, s'il en a un.

## Installer depuis Windows

L'installateur est un programme en console, en espagnol ou en anglais ; sur un Windows en français, il utilise l'anglais. Il fonctionne avec NVDA et le Narrateur : il écrit des phrases courtes, une par ligne, et vous répondez avec un numéro et Entrée.

1. Téléchargez le fichier speech-enabled-boot-0.0.1-windows-x86_64.zip sur la page des versions (Releases) du projet sur GitHub.
2. Décompressez-le avec « Extraire tout ».
3. Si la clé n'a pas Ventoy, téléchargez aussi le ZIP de Ventoy pour Windows sur github.com/ventoy/Ventoy/releases et décompressez-le dans le dossier speech-enabled-boot-0.0.1.
4. Branchez la clé et ouvrez speech-enabled-boot.exe.
5. Choisissez une option avec son numéro et Entrée. Option 1 : installer sur une clé qui a déjà Ventoy. Option 2 : préparer une clé avec Ventoy et installer ; tout le contenu de la clé est effacé et il faut taper ERASE pour confirmer. Option 3 : retirer Speech-Enabled Boot. Option 4 : afficher l'état des clés.
6. À la fin, vous entendrez « Done ». Vous pouvez maintenant copier des images sur la clé.

Si Windows affiche « Windows a protégé votre ordinateur », le programme n'est pas signé : choisissez « Informations complémentaires » puis « Exécuter quand même ».

Installer ou retirer ne demande pas de droits d'administrateur. Seules les clés avec Ventoy sont proposées ; le disque de Windows n'apparaît jamais. L'option 2 demande les droits d'administrateur, car elle installe Ventoy.

## Installer depuis Linux

1. Téléchargez speech-enabled-boot-0.0.1-linux-x86_64.zip et son fichier .sha256 sur la page des versions du projet.
2. Vérifiez le téléchargement et décompressez-le. Dans un terminal :

```bash
sha256sum -c speech-enabled-boot-0.0.1-linux-x86_64.zip.sha256
unzip speech-enabled-boot-0.0.1-linux-x86_64.zip
```

3. Trouvez le nom du disque de la clé, par exemple avec la commande lsblk. C'est souvent /dev/sdb ou /dev/sdc.
4. Entrez dans le dossier et lancez l'installateur, en remplaçant /dev/sdX par le disque de votre clé :

```bash
cd speech-enabled-boot-0.0.1
sudo ./install.sh /dev/sdX
```

L'installateur vérifie que le disque a Ventoy. Il ne formate rien et n'efface pas vos images. Il copie le programme dans le dossier speech-enabled-boot de la clé et ajoute à la configuration de Ventoy la ligne qui le démarre, avec une copie de sauvegarde.

## Mettre à jour une version précédente

Pour mettre à jour, installez la nouvelle version sur la même clé, depuis Windows ou Linux, comme pour une installation normale.

Si la clé a la version précédente, quand le programme s'appelait Bootvoice, l'installateur la reconnaît et la remplace. Il garde vos réglages (langue, vitesse, volume, noms personnalisés des images) et la configuration précédente de Ventoy, et supprime le dossier bootvoice.

## Premier démarrage

1. Branchez la clé et allumez l'ordinateur.
2. Ouvrez le menu de démarrage de l'ordinateur et choisissez la clé USB. La touche dépend du fabricant ; les plus courantes sont F12, F11, F10, F8 et Échap. Sur beaucoup d'ordinateurs, on peut aussi mettre la clé en premier dans l'ordre de démarrage.
3. Attendez le bip. Quelques secondes plus tard, la voix vous souhaite la bienvenue.
4. Si l'ordinateur a d'autres disques avec des images, la voix demande sur quel disque chercher. Sinon, elle dit combien d'images elle a trouvées et lit la première.

Si vous n'entendez rien au bout d'une minute, voyez la section « S'il n'y a pas de son ».

## Choisir le disque

Quand l'ordinateur a plus d'un disque, la voix demande : « Sur quel disque dois-je chercher les images ? ». Chaque disque est nommé par son type, son modèle et sa taille, par exemple « Disque interne, Samsung SSD 970, 512 gigaoctets ».

- Flèche haut et flèche bas : parcourir les disques.
- Entrée : chercher sur le disque choisi.
- La dernière option est « Tous les disques » : elle cherche partout.

La première option est toujours la clé Ventoy. La fois suivante, la question commence sur le disque choisi.

Dans la liste des images, la touche Retour arrière revient à cette question pour changer de disque.

S'il n'y a que la clé Ventoy, il n'y a pas de question : le programme cherche sur la clé et l'annonce.

## Choisir et démarrer une image

La voix dit combien d'images elle a trouvées, les instructions et l'image actuelle, par exemple « 1 sur 12, Ubuntu 24.04 bureau, 64 bits ».

1. Parcourez la liste avec flèche haut et flèche bas.
2. Appuyez sur Entrée sur l'image voulue. La voix demande « Démarrer Ubuntu 24.04 bureau, 64 bits ? Entrée pour oui, Échap pour non ».
3. Appuyez de nouveau sur Entrée pour confirmer. L'ordinateur redémarre et démarre cette image une seule fois.
4. Au démarrage suivant, Speech-Enabled Boot revient, sur la dernière image choisie. Ainsi, si un installateur redémarre l'ordinateur, il suffit d'appuyer sur Entrée pour y revenir.

## Touches

- Flèche haut et flèche bas : parcourir la liste.
- Début et Fin : aller à la première ou à la dernière entrée.
- Entrée : choisir. Dans la question de confirmation, Entrée veut dire oui.
- Échap : dans la question de confirmation, veut dire non. Dans la liste, ouvre le menu normal de Ventoy.
- Une lettre : aller à l'entrée suivante qui commence par cette lettre. Pour H, L et R, qui sont des commandes, maintenez Majuscule et appuyez sur la lettre.
- R : répéter l'entrée actuelle.
- H ou F1 : ouvrir ce manuel.
- Retour arrière : revenir à la question du disque.
- Plus et moins : augmenter et diminuer la vitesse de la voix.
- Page précédente et Page suivante : augmenter et diminuer le volume.
- L : changer de langue. Elle est annoncée dans la nouvelle langue. Les langues sont l'espagnol, le français, le portugais et l'anglais.

Si aucune touche n'est pressée pendant 30 secondes, la voix répète les instructions.

Avec le verrouillage des majuscules activé, H, L et R vont aux entrées au lieu d'être des commandes. F1 ouvre toujours le manuel.

## Lire ce manuel

- H ou F1 : ouvrir le manuel. Le nombre de sections et le titre de la première sont annoncés.
- Flèche bas : paragraphe suivant. À la fin d'une section, passe au titre de la suivante.
- Flèche haut : paragraphe précédent.
- Flèche droite : section suivante.
- Flèche gauche : section précédente.
- Début : début du manuel. Fin : dernier paragraphe.
- R ou Entrée : répéter le paragraphe actuel.
- Échap, H, F1 ou Retour arrière : fermer le manuel et revenir là où vous étiez.

Les touches de vitesse et de volume fonctionnent aussi dans le manuel.

Le même manuel se trouve dans le dossier docs du fichier ZIP téléchargé, en espagnol, anglais, portugais et français.

## Images sur d'autres disques

Speech-Enabled Boot peut démarrer des images enregistrées sur les disques internes de l'ordinateur ou sur d'autres clés et disques USB, pas seulement sur la clé Ventoy. Dans la liste, elles se terminent par « sur un autre disque », par exemple « 4 sur 6, Ubuntu 24.04, sur un autre disque ».

- Il lit les disques en NTFS, exFAT, FAT, ext4 et XFS.
- Il les ouvre en lecture seule : il n'y modifie rien.
- Il cherche jusqu'à quatre dossiers de profondeur, par exemple Utilisateurs, Ana, Téléchargements, et ignore les dossiers du système, comme Windows, Program Files ou AppData.
- Une partition avec un fichier .ventoyignore dans son dossier principal n'est pas parcourue.
- Cela ne fonctionne qu'en mode UEFI. En BIOS classique, Ventoy ne peut pas démarrer une image d'un autre disque, donc seule la clé est proposée.
- Les disques chiffrés avec BitLocker ne sont pas lus, ni la partition de Windows si elle est restée en veille prolongée.

## Démarrer le système du disque interne

La dernière entrée de la liste est « Démarrer sur le disque interne ». Elle démarre le système installé sur l'ordinateur (Windows ou Linux) sans retirer la clé. C'est utile, par exemple, quand un installateur redémarre et qu'il faut continuer avec le système qui vient d'être installé.

S'il n'y a rien à démarrer sur le disque interne, Speech-Enabled Boot revient.

## Lecteur d'écran du système choisi

Speech-Enabled Boot démarre l'image telle qu'elle est. Son lecteur d'écran s'active comme ce système l'indique. Quelques raccourcis courants :

- Installation et bureau de Windows : Contrôle, Windows et Entrée active le Narrateur.
- Ubuntu, Fedora et autres bureaux GNOME : Super, Alt et S active Orca.
- Installateur de Debian : dans son menu de démarrage, la touche S puis Entrée choisit l'installation avec synthèse vocale.

## S'il n'y a pas de son

Le programme ne reste jamais silencieux volontairement. S'il ne trouve pas de carte son, il utilise des bips du haut-parleur interne de l'ordinateur. Beaucoup d'ordinateurs portables n'ont pas ce haut-parleur.

- Essayez un autre casque ou d'autres haut-parleurs, ou un casque USB.
- Si un écran ou un téléviseur est branché en HDMI ou DisplayPort, la voix sort aussi par lui.
- Augmentez le volume avec Page précédente.

Si un ordinateur reste silencieux, le programme laisse un rapport sur la clé, dans le fichier speech-enabled-boot/diag.log. Vous pouvez l'envoyer au projet pour demander de l'aide ; le guide de test du matériel, dans le dossier docs, explique comment.

## Signaux sonores

Sans carte son, les bips indiquent ce qui se passe :

- En parcourant la liste : un son, plus grave près du début et plus aigu près de la fin.
- Début ou fin de la liste : deux sons graves.
- Question de confirmation : deux sons qui montent.
- Choix accepté : trois sons qui montent.
- Erreur : un son grave et long.

## Réglages

Les préférences sont enregistrées dans le fichier speech-enabled-boot.json, dans le dossier principal de la clé. Les changements faits au clavier (langue, vitesse, volume, dernier disque et dernière image) sont enregistrés automatiquement. Pour changer d'autres options, ouvrez le fichier avec un éditeur de texte.

- language : langue : es, en, pt ou fr.
- voice : voix d'espeak-ng. Vide utilise la voix de la langue.
- rate : vitesse de la voix, de 80 à 400 mots par minute. Valeur initiale : 160.
- volume : volume, de 10 à 100. Valeur initiale : 80.
- idle_repeat_seconds : secondes sans touche avant de répéter les instructions. 0 désactive la répétition.
- local_disk_entry : true affiche l'entrée « Démarrer sur le disque interne » ; false la retire.
- remember_last : true commence la liste sur la dernière image choisie.
- other_drives : true cherche aussi des images sur les autres disques ; false seulement sur la clé, sans poser la question.
- hdmi_audio : true parle aussi par HDMI ou DisplayPort.
- aliases : un nom personnalisé pour chaque image. Par exemple, "/iso/Win11_24H2_French_x64.iso": "Windows 11 pour réinstaller".

Le programme utilise aussi les noms de menu_alias du fichier ventoy.json de Ventoy. Si une image a un nom dans les deux fichiers, c'est celui de speech-enabled-boot.json qui compte.

## Comment les noms sont lus

Sans nom personnalisé, le nom du fichier devient un texte facile à écouter. Par exemple, ubuntu-24.04.1-desktop-amd64.iso se lit « Ubuntu 24.04.1 bureau, 64 bits ».

Si un nom sonne mal, donnez-lui un nom personnalisé dans aliases.

## Résolution des problèmes

- L'ordinateur démarre Windows ou un autre système au lieu de la clé : choisissez la clé dans le menu de démarrage de l'ordinateur. En BIOS classique, la clé doit être en premier dans l'ordre de démarrage.
- Vous avez choisi une image et Speech-Enabled Boot revient avec l'avertissement « l'image choisie n'a pas pu démarrer » : l'image est peut-être endommagée. Copiez-la de nouveau sur la clé. Si l'avertissement dit que le démarrage ne peut pas écrire sur la clé, formatez la clé en exFAT, le format habituel de Ventoy, avec Ventoy.
- La voix dit « Je ne trouve pas la clé Ventoy » : la clé a été débranchée ou l'ordinateur ne la reconnaît pas. Branchez-la sur un autre port, de préférence directement sur l'ordinateur.
- Un disque n'apparaît pas dans la question : il n'a pas de système de fichiers que Ventoy sait lire, il est chiffré, ou l'ordinateur a démarré en BIOS classique.
- Une image copiée n'est pas dans la liste : vérifiez que son extension est .iso, .img, .vhd, .vhdx, .wim, .vtoy ou .efi, et qu'elle n'est pas dans un dossier du système.
- Pour utiliser le menu normal de Ventoy, appuyez sur Échap dans la liste.

## Désinstaller

Depuis Windows : ouvrez speech-enabled-boot.exe et choisissez l'option 3.

Depuis Linux, dans le dossier du ZIP :

```bash
sudo ./install.sh --uninstall /dev/sdX
```

La configuration de Ventoy redevient celle d'avant l'installation. Vos images et le fichier speech-enabled-boot.json ne sont pas supprimés.

## Confidentialité

Speech-Enabled Boot n'utilise pas Internet et n'envoie aucune donnée. Il écrit seulement sur la clé Ventoy : vos préférences, la demande de démarrage et le rapport de son diag.log, qui contient des données techniques sur l'ordinateur et n'est envoyé nulle part. Les autres disques sont ouverts en lecture seule.

## Glossaire

- Ventoy : programme libre qui permet de démarrer de nombreuses images depuis une seule clé USB.
- Image : fichier contenant un système complet, par exemple un installateur de Windows ou de Linux. La plus courante est l'ISO.
- UEFI et BIOS : les deux modes de démarrage des ordinateurs. Les ordinateurs récents utilisent l'UEFI ; les anciens, le BIOS.
- Menu de démarrage : menu de l'ordinateur pour choisir le disque de démarrage. Il s'ouvre avec une touche à l'allumage, comme F12.
- Secure Boot : protection de l'UEFI qui ne laisse démarrer que des programmes signés. Speech-Enabled Boot fonctionne avec elle.
- espeak-ng : le synthétiseur vocal utilisé par le programme.

## Aide et contact

Pour signaler un problème ou proposer une amélioration, ouvrez une « issue » sur la page du projet sur GitHub : github.com/agustinm411/speech-enabled-boot. Si le problème concerne le son, joignez le fichier diag.log.

Speech-Enabled Boot est un logiciel libre, sous licence GPL version 3.
