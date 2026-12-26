# Contexte : go-meshtastic-agent

Agent écrit en Go, connecté à une radio [Meshtastic](https://meshtastic.org), qui :

- écoute le réseau mesh et relaie les messages texte reçus sur Discord via un webhook ;
- permet d'envoyer des messages sur le mesh avec la sous-commande `send`.

« Agent » désigne un programme qui tourne en continu, pas un agent IA.

Dernière mise à jour de ce fichier : 26/12/2026.

## Travailler avec l'utilisateur

- Échanger en **français**. Le code et ses commentaires sont en anglais.
- L'utilisateur **apprend Go** : goroutines, `context`, errgroup, channels et Cobra/Viper sont récents pour lui. Expliquer simplement, avec le « pourquoi », de petits exemples et ce qui casserait sans.
- Il code **souvent lui-même**. Ne modifier le code que s'il le demande explicitement (« je te laisse corriger », « rajoute ça », « modifie-le »). « Regarde », « relis », « ne touche à rien » ou « sans modifier » veulent dire : expliquer seulement.
- Relectures : il demande souvent « relis mon code » ou « fais une checklist ». Lancer `go build ./...` et `go vet ./...`, puis répondre par une checklist triée (bloquant, fonctionnel, sécurité). **La propreté (fautes, nommage, gofmt…) est hors sujet pour l'instant**, sauf s'il la demande.
- Documentation : les docs vont dans `docs/`, en Markdown, avec un lexique, une problématique, du contexte plutôt que du code, et des schémas Mermaid.
- Quand il demande d'être concis, l'être vraiment.

## Lancer le projet

```sh
set -a; source .env; set +a      # .env doit exporter DISCORD_WEBHOOK_URL (sinon Discord est désactivé)
go run . --radiodevpath /dev/cu.usbserial-0001 --debug                       # l'agent
go run . send --radiodevpath /dev/cu.usbserial-0001 --message "Salut!"       # envoi (agent arrêté !)
```

- `.env` est ignoré par git ; `.env.exemple` sert de modèle.
- Le nom du flag est `--radiodevpath`, en minuscules (constante `RadioDevPath` dans `cmd/consts.go`).
- Tant que le socket n'existe pas, **ne pas lancer `send` pendant que l'agent tourne** : les deux ouvrent le port série et se volent les octets (`send` échoue avec `failed to get radio info`).

## Architecture

| Package | Rôle |
|---|---|
| `main.go` | Appelle `cmd.Execute()`, logue l'erreur finale. |
| `cmd/` | CLI Cobra + Viper. `root.go` : commande racine (= l'agent) et `send`. `agentrun.go` : démarrage de l'agent. `sendrun.go` : envoi d'un message. |
| `radioconn/` | Tout ce qui touche la radio (lib `github.com/lmatte7/gomesh` v0.2.1) : connexion, boucle d'écoute (`GetNetworkData`), table des nœuds (`infonodes.go`), types `MeshtasticMessage` et `MeshtasticNodeName` (`structs.go`). |
| `discord/` | Envoi au webhook (`SendMessageToWebhook`, 5 essais, délai de 10 s par requête) et goroutine `Worker` qui vide une file de messages. Ne connaît que du **texte** (`string`). |
| `ficheroprinter/` | Hors périmètre pour l'instant (voir plus bas). |

**Règle des imports : ils descendent, jamais ne remontent.** `main → cmd → radioconn / discord`. `discord` ne doit pas importer `radioconn`, ni `radioconn` importer `cmd`. Deux cycles ont déjà été rencontrés et corrigés ainsi : on passe les valeurs en paramètres, et `discord` reçoit un `string` déjà formaté par `msg.GenerateDiscordMessage()`.

### Goroutines de l'agent (`cmd/agentrun.go`)

```
signal.NotifyContext (Ctrl+C, SIGTERM) → sigCtx
errgroup.NewContext(sigCtx)            → group, ctx

group.Go → radioconn.GetNetworkData(ctx, discordQueue)   lit la radio, seul lecteur
group.Go → discord.Worker(ctx, url, discordQueue)        seulement si DISCORD_WEBHOOK_URL est défini
return group.Wait()
```

- `discordQueue` est un `chan string` de 50 places. `GetNetworkData` y pousse **sans attendre** (`select` avec `default`) : si Discord est en panne et la file pleine, le message est abandonné avec un avertissement, mais la radio continue d'être lue.
- Une goroutine **renvoie** une erreur grave (radio perdue) : l'errgroup annule `ctx` et tout s'arrête proprement. Les erreurs passagères (Discord) sont loguées, pas renvoyées.
- Si Discord est en panne au moment d'un Ctrl+C, l'arrêt peut prendre jusqu'à ~60 s (essais en cours, `SendMessageToWebhook` n'a volontairement pas de `ctx`).

### Boucle d'écoute (`radioconn/connect.go`)

1. Au démarrage : `Radio.GetRadioInfo()` une seule fois, et chaque réponse passe dans `getNodeInfos` pour remplir `MeshtasticNodes` (`map[uint32]MeshtasticNodeName`, clé = numéro du nœud).
2. Boucle : `ctx.Err()` vérifié à chaque tour, puis `Radio.ReadResponse(false)`.
3. Pour chaque réponse : `getNodeInfos(response)` **avant** le test `packet == nil` (les `NodeInfo` de la radio ne sont pas des paquets), puis traitement des `TEXT_MESSAGE_APP` par `messageRecieved` : log et file Discord.
4. `lookupNode(num)` renvoie le nom connu, ou `!xxxxxxxx` (format Meshtastic) si le nœud est inconnu. `MeshtasticNodeName.String()` affiche « Nom long (COURT) ».

### CLI (`cmd/root.go`)

- La commande racine **est** l'agent (pas de sous-commande `run`). `send` est la seule sous-commande.
- Flags persistants : `--config`, `--jsonLog`, `--radiodevpath` (obligatoire), `--debug`. Flags de `send` : `--message` (obligatoire), `--channel`, `--receiver` (0 = tout le monde).
- Viper est lié **dans `PersistentPreRunE`, avec `cmd.Flags()`** : seuls les flags de la commande lancée sont liés. Lier deux flags du même nom dans `init()` faisait écraser l'un par l'autre (bug déjà rencontré : chemin radio vide).
- Une sous-commande ne doit pas définir son propre `PersistentPreRunE` : avec Cobra, il remplace celui de la racine.
- `SilenceErrors` et `SilenceUsage` sont activés : c'est `main.go` qui affiche l'erreur, une seule fois.

## Contraintes techniques

### Meshtastic / gomesh

- `gomesh` accepte un port série ou une adresse IP (TCP, port 4403), pas un nom d'hôte.
- `ReadResponse(timeout bool)` : **le paramètre est ignoré** par la lib. La lecture rend la main après un silence (100 ms en série, 2 s en TCP), ce qui permet de vérifier `ctx` régulièrement.
- **Une seule goroutine lit la radio, une seule écrit.** `GetRadioInfo` lit elle aussi : ne l'appeler qu'au démarrage, jamais dans la boucle (elle avalerait les messages reçus).
- Deux programmes ne peuvent pas partager le port série (macOS laisse les deux l'ouvrir, mais ils se volent les données).
- Un message envoyé est limité à 240 octets.
- La radio ne renvoie pas au client ses propres messages envoyés : pour tester la réception, il faut un **autre** nœud.
- Paquets courants dans les logs debug :
  - `ROUTING_APP` de sa propre radio vers elle-même, `request_id` = id du message envoyé : accusé de réception. `payload "\x18\x00"` = succès (relayé par un voisin), `"\x18\x05"` = `MAX_RETRANSMIT` (personne n'a relayé).
  - `packet: <nil>` juste après un envoi : réponse qui n'est pas un paquet (probablement `QueueStatus`).
- `packet.GetChannel()` est l'**index** du canal sur la radio locale (0 = primaire), pas un identifiant global.

### Discord

- L'URL du webhook est un secret : jamais dans git, jamais dans les logs. Les erreurs réseau de Go contiennent l'URL : `postOnce` ne garde que `urlErr.Err`.
- `allowed_mentions` avec `parse` vide : les `@everyone` venant du mesh sont neutralisés.
- `content` est limité à 2000 caractères (pas un souci avec 240 octets côté mesh).
- Non géré : le délai `retry_after` des réponses `429`, et les erreurs définitives (400) sont réessayées inutilement.

## État actuel

Le projet compile, `go vet` passe.

- [x] Écoute du mesh et affichage des messages texte reçus.
- [x] Relais Discord.
- [x] `send` : envoi d'un message (canal et destinataire au choix), **agent arrêté uniquement**.
- [x] Arrêt propre sur Ctrl+C ou erreur radio (errgroup + context).
- [ ] Codé mais pas encore confirmé avec la radio : table des nœuds (noms des expéditeurs) chargée au démarrage et mise à jour en continu, et Discord dans une goroutine séparée avec file d'attente (refonte du 25/12).

## Prochaine étape : le socket Unix

Pour que `send` fonctionne pendant que l'agent tourne : l'agent écoute sur un socket Unix (`/tmp/meshtastic-agent.sock`), `send` devient un client HTTP qui lui transmet le message, et une goroutine `SendLoop` est la seule à écrire sur la radio.

Plan détaillé et code proposé : [docs/socket-send.md](docs/socket-send.md). Explication du concept : [docs/socket-vs-port.md](docs/socket-vs-port.md). Rien n'est encore codé.

## Décisions ouvertes

- [ ] **Messages directs** : aujourd'hui, les messages privés reçus par la radio sont aussi relayés sur Discord. Les exclure ?
- [ ] **Canaux relayés** : tous les canaux que la radio déchiffre sont relayés, y compris les privés. Ajouter une liste autorisée ?
- [ ] Afficher le **nom du canal** sur Discord (via `Radio.GetChannels()`) au lieu de son numéro.
- [ ] `send` annonce le succès dès que la radio a reçu le message, sans attendre l'accusé de réception.
- [ ] Autres événements à notifier (nouveau nœud, batterie faible, position) ?
- [ ] Machine cible (Raspberry Pi = build arm64) et mode de déploiement (service systemd ?).

Déjà tranché : webhook par variable d'environnement `DISCORD_WEBHOOK_URL` ; Discord en texte Markdown ; en cas de panne Discord, 5 essais puis abandon ; envoi via la sous-commande `send` (puis via le socket).

## Sécurité

- [ ] **À vérifier par l'utilisateur** : l'URL d'un ancien webhook a été commitée dans `discord/consts.go` (commit `3c61626`, poussé sur GitLab). Elle n'est plus dans le code, mais reste dans l'historique : le webhook doit avoir été supprimé côté Discord.

## Propreté (basse priorité, ne pas en parler sans demande)

- Configuration des logs dupliquée (`agentRun` et `PreRun` de `send`) : `send` ignore `--debug` et `--jsonLog`. À déplacer dans `PersistentPreRunE`.
- `main.go` logue avec zerolog avant que le format console soit configuré : les erreurs de flags sortent en JSON.
- Erreurs de `MarkFlagRequired` ignorées (le linter `errcheck` le signalerait).
- Les valeurs du YAML ne satisfont pas les flags obligatoires (Cobra vérifie que le flag a été tapé).
- `MeshtasticNodes` exportée alors que seul `radioconn` l'utilise.
- Fautes : *Recieved*, *recieved*, *sended*, *as been*.
- La CI GitLab, GoReleaser et le paquet Debian ont été retirés du repo (« I will put CI later »). À leur retour : la version injectée par les ldflags doit viser `cmd.tag` et `cmd.commit`, et les fichiers portaient encore le nom d'un autre projet (`api1`).

## Hors périmètre pour l'instant

- **fichero** : impression des messages reçus sur une petite imprimante d'étiquettes, via un projet Python (`fichero text "<message>"`) lancé avec `os/exec`. Le code est dans `ficheroprinter/ptdrCRigolo.go`, non branché, avec un chemin en dur vers `fichero-printer/` (dossier Python non versionné, avec son propre `.git` et `.venv`). Si on le reprend : appeler le binaire du `.venv` avec `cmd.Dir` au lieu d'`activate`, ajouter `--` avant le message (sinon `--copies=99` venant du mesh devient une option), et filtrer les expéditeurs.
- Écrire sur le mesh depuis Discord : un webhook ne marche que dans un sens, il faudrait un bot Discord.

## Documentation (`docs/`)

| Fichier | Sujet |
|---|---|
| `context-errgroup.md` + `schema-context-errgroup.svg` | Rôle de `context.Background()`, `defer stop()` et `ctx` dans le démarrage de l'agent |
| `fonction-compatible-context.md` | Écrire une boucle compatible avec `ctx` : `select` ou `if ctx.Err()`, renvoyer une erreur |
| `socket-send.md` | Proposition de socket Unix pour `send` : code et plan en 4 étapes |
| `socket-vs-port.md` | Qu'est-ce qu'un socket, différence avec un port réseau (lexique, schémas Mermaid) |

`notes.md` contient les notes personnelles de l'utilisateur.
