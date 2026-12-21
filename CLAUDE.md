# Contexte : go-meshtastic-agent

## Objectif

Agent écrit en Go, connecté à une radio [Meshtastic](https://meshtastic.org), qui :

- écoute le réseau mesh et envoie des notifications sur Discord via un webhook ;
- permet d'envoyer des messages sur le mesh.

```
Réception : réseau mesh (LoRa) → radio Meshtastic → agent Go → webhook Discord → salon
Envoi     : utilisateur → agent Go → radio Meshtastic → réseau mesh (LoRa)

Liaison agent ↔ radio : USB série ou TCP
```

« Agent » désigne ici un programme qui tourne en continu, pas un agent IA.

**Phase actuelle : cadrage.** Ne pas écrire de code tant que ce n'est pas demandé.

## Périmètre

Première version :

- recevoir les messages texte du mesh ;
- les publier sur Discord avec l'expéditeur, le canal et l'heure ;
- envoyer des messages texte sur le mesh via l'agent ;
- rester en marche si la radio ou Discord est momentanément indisponible.

Hors périmètre pour l'instant : écrire sur le mesh depuis Discord. Un webhook ne fonctionne que dans un sens, il faudrait un bot Discord.

## Existant

| Élément | Rôle |
|---|---|
| `main.go` | Point d'entrée |
| `cmd/` | CLI (cobra), configuration (viper), logs (zerolog) |
| `radioconn/` | Connexion à la radio et envoi d'un message, via `github.com/lmatte7/gomesh` |
| `.gitlab-ci.yml` | Lint, puis release sur tag `vX.Y.Z` |
| `.goreleaser.yaml` | Binaire linux/amd64 et paquet `.deb` |

Options actuelles : `--config` (fichier YAML), `--radioDevPath`, `--message`, `--jsonLog`, `--debug`.

Aujourd'hui, le programme se connecte, envoie un message sur le mesh, puis s'arrête. L'envoi de base existe donc déjà, mais seulement en diffusion sur le canal 0. La réception, la boucle d'écoute et Discord restent à faire.

## Contraintes techniques

### Meshtastic / gomesh

- `gomesh` accepte un port série (`/dev/...`) ou une adresse IP (TCP, port 4403), mais pas un nom d'hôte.
- La réception passe par `ReadResponse`, à appeler en boucle : pas de callback ni de channel Go.
- `gomesh` ne protège pas les accès concurrents à la radio : lectures et écritures sont à coordonner.
- Un paquet reçu ne contient que le numéro de l'expéditeur. Pour afficher un nom, il faut garder une table des nœuds, alimentée par les paquets `NodeInfo`.
- Un message envoyé est limité à 240 octets par `gomesh`.

### Discord

- L'URL du webhook est un secret : jamais dans git ni dans les logs.
- `content` est limité à 2000 caractères.
- En cas de réponse `429`, respecter le délai `retry_after`.
- Les messages du mesh sont du contenu non fiable : désactiver les mentions (`allowed_mentions` avec `parse` vide) pour bloquer les `@everyone`.
- Publier sur Discord sort les messages du mesh, y compris ceux des canaux chiffrés : choisir explicitement les canaux relayés.

## Problèmes connus

- `cmd/root.go` : sans `--message`, un message vide est quand même envoyé sur le mesh.
- `cmd/root.go` : si l'envoi échoue, le log affiche `errConn` au lieu de `errSendMessage`.
- `cmd/root.go` : `--radioDevPath` ou `--message` doit être passé en ligne de commande, même si la valeur est dans le YAML.
- `.goreleaser.yaml` : la version est injectée dans `main.*`, alors que le code lit `cmd.tag` et `cmd.commit`. La version affichée est donc vide.
- `.goreleaser.yaml` et `debian/changelog` : contiennent encore le nom et la description d'un autre projet (`api1`).

## Décisions à prendre

- [ ] Événements à notifier : messages texte seulement, ou aussi nouveau nœud, batterie faible, position ?
- [ ] Canaux à relayer, et faut-il inclure les messages directs ?
- [ ] Connexion à la radio : USB, TCP ou les deux ?
- [ ] Machine cible : un Raspberry Pi demanderait un build arm64, désactivé pour l'instant.
- [ ] Format Discord : texte simple ou embed ?
- [ ] Discord indisponible : abandonner la notification, réessayer ou la mettre en file d'attente ?
- [ ] Webhook : variable d'environnement ou fichier de configuration ?
- [ ] Envoi de messages : par quelle interface (option `--message` actuelle, sous-commande, API HTTP locale) ? L'agent en marche occupe déjà le port série : une seconde commande lancée à côté devrait passer par lui.
- [ ] Destinataires possibles : diffusion seulement, ou aussi choix du canal et message direct à un nœud ?
