# Socket Unix ou port réseau : comment deux programmes se parlent

Ce document explique ce qu'est un socket, ce que veut dire « ouvrir un port », et pourquoi l'agent utilise un socket Unix pour recevoir les ordres de la commande `send`.

Pour la mise en œuvre dans le code, voir [socket-send.md](socket-send.md).

## La problématique

L'agent tourne en continu et occupe la radio sur le port série. La commande `send` est un **autre programme**, lancé dans un autre terminal, qui veut faire envoyer un message.

Deux programmes ne partagent rien : ni variables, ni mémoire. Chacun vit dans son propre processus. Pour que `send` puisse dire à l'agent « envoie ce message », il faut un **canal de communication** entre eux.

```mermaid
flowchart LR
    S["Programme send<br/>(terminal 2)"] -. "comment lui parler ?" .-> A["Agent<br/>(terminal 1)"]
    A -- "port série" --> R["Radio Meshtastic"]
```

Les deux solutions les plus courantes sont :

- **un port réseau** : l'agent écoute sur une adresse comme `127.0.0.1:8080` ;
- **un socket Unix** : l'agent écoute sur un fichier spécial comme `/tmp/meshtastic-agent.sock`.

Les deux reposent sur la même notion, le **socket**. La différence tient à **l'adresse** utilisée, et donc à **qui peut se connecter**.

## Lexique

| Terme | Définition |
|---|---|
| **Processus** | Un programme en cours d'exécution. Chaque processus a sa propre mémoire, invisible des autres. |
| **IPC** | *Inter-Process Communication* : l'ensemble des techniques qui permettent à des processus d'échanger des données (sockets, tubes, fichiers partagés…). |
| **Socket** | Une « prise » de communication fournie par le système d'exploitation. Un programme y écrit, un autre lit à l'autre bout. C'est l'outil de base de presque toute communication entre programmes. |
| **Socket Unix** | Un socket dont l'adresse est un **chemin de fichier**. Il ne fonctionne qu'entre programmes de la **même machine**. Aussi appelé *Unix domain socket* ou `AF_UNIX`. |
| **Socket réseau** | Un socket dont l'adresse est une **adresse IP et un port**. Il fonctionne sur la même machine ou à travers un réseau. On parle de socket TCP ou UDP. |
| **Adresse IP** | Le numéro qui identifie une machine, ou plus précisément une de ses interfaces réseau, comme `192.168.1.20`. |
| **Port** | Un numéro de 0 à 65535 qui identifie un service **sur** une machine. L'adresse IP désigne l'immeuble, le port désigne l'appartement. |
| **Interface réseau** | Une « porte » de la machine vers un réseau : la carte Wi-Fi, la prise Ethernet, ou l'interface de bouclage. |
| **Bouclage (loopback)** | Une interface virtuelle qui ne sort jamais de la machine. Son adresse est `127.0.0.1`, aussi appelée `localhost`. |
| **`0.0.0.0`** | Pour un serveur, « toutes les interfaces à la fois » : bouclage, Wi-Fi, Ethernet… |
| **Écouter (listen)** | Ce que fait le **serveur** : il réserve une adresse et attend des connexions. |
| **Se connecter (connect, dial)** | Ce que fait le **client** : il ouvre une connexion vers l'adresse du serveur. |
| **Serveur / client** | Le serveur attend et répond, le client initie la demande. Ici, l'agent est le serveur et `send` le client. |
| **Pare-feu (firewall)** | Un filtre qui autorise ou bloque des connexions réseau selon des règles (adresse, port…). |
| **Permissions de fichier** | Les droits de lecture et d'écriture d'un fichier, par utilisateur et par groupe. Ils s'appliquent aussi aux sockets Unix. |

## Qu'est-ce qu'un socket ?

Un socket est une **extrémité de communication** fournie par le système d'exploitation. Le programme ne manipule pas directement le réseau ou la mémoire de l'autre programme : il écrit dans son socket, et le système se charge d'acheminer les octets jusqu'au socket d'en face.

```mermaid
flowchart LR
    subgraph P1["Processus A (client)"]
        A1["Code du programme"] --> S1(("socket"))
    end
    subgraph OS["Système d'exploitation"]
        T["acheminement des octets"]
    end
    subgraph P2["Processus B (serveur)"]
        S2(("socket")) --> B1["Code du programme"]
    end
    S1 <--> T <--> S2
```

Une fois la connexion établie, les deux types de sockets s'utilisent **exactement de la même façon** : on lit et on écrit des octets. On peut même y faire passer du HTTP dans les deux cas. Ce qui change, c'est la façon de **trouver** l'autre programme, c'est-à-dire l'adresse.

**Un port n'est donc pas une alternative au socket.** Quand un programme « ouvre un port », il crée un socket réseau et lui attribue un numéro de port. Le vrai choix se fait entre deux familles de sockets.

## Les deux familles de sockets

```mermaid
flowchart TB
    SOCK["Socket"] --> UNIX["Socket Unix"]
    SOCK --> NET["Socket réseau (TCP/UDP)"]
    UNIX --> UA["Adresse : un chemin de fichier<br/>/tmp/meshtastic-agent.sock"]
    NET --> NA["Adresse : une IP et un port<br/>127.0.0.1:8080"]
    UA --> UR["Portée : la même machine uniquement"]
    NA --> NR["Portée : la machine,<br/>ou tout le réseau selon l'interface"]
```

### Le socket Unix

L'adresse est un **fichier spécial** dans l'arborescence. Quand l'agent écoute, le fichier apparaît :

```
$ ls -l /tmp/meshtastic-agent.sock
srwxr-xr-x  1 hugom  wheel  0 26 déc. 10:12 /tmp/meshtastic-agent.sock
```

Le `s` au début indique un socket. Ce fichier ne contient rien, il ne sert que de **point de rendez-vous** : les octets échangés passent par le noyau, jamais par le disque.

### Le socket réseau et le port

L'adresse est un couple **IP + port**. Le choix de l'IP sur laquelle on écoute est décisif, car il détermine qui peut se connecter :

| Le serveur écoute sur | Qui peut se connecter |
|---|---|
| `127.0.0.1:8080` | Uniquement les programmes de la machine, via l'interface de bouclage. |
| `192.168.1.20:8080` | Les machines du réseau local qui atteignent cette adresse. |
| `0.0.0.0:8080` | Tout le monde, sur toutes les interfaces : bouclage, Wi-Fi, Ethernet… |

## « Ouvrir un port » : de quoi parle-t-on ?

L'expression recouvre deux choses différentes, souvent confondues.

1. **Côté programme** : le programme crée un socket réseau, le lie à une IP et un port, puis écoute. C'est ce que fait un serveur web sur le port 80.
2. **Côté pare-feu ou box internet** : on autorise les connexions entrantes vers ce port depuis l'extérieur. C'est ce qu'on fait pour rendre un serveur de jeu accessible depuis internet.

Le premier est **nécessaire** pour qu'un service existe. Le second décide **jusqu'où** il est joignable.

```mermaid
flowchart LR
    I["Internet"] -->|"bloqué sauf règle<br/>de redirection"| BOX["Box / pare-feu"]
    L["Autre machine<br/>du réseau local"] -->|"si le serveur écoute sur<br/>0.0.0.0 ou l'IP locale"| M
    BOX --> M
    subgraph M["Ta machine"]
        P["Autre programme local"] -->|"127.0.0.1:8080"| SRV["Serveur sur le port 8080"]
    end
```

Un port réseau peut donc devenir joignable bien au-delà de ce qu'on imaginait : une écoute sur `0.0.0.0` par erreur, une règle de pare-feu trop large, et un service prévu pour un usage local se retrouve exposé.

## Comparaison

| Critère | Socket Unix | Port réseau (TCP) |
|---|---|---|
| **Adresse** | Un chemin de fichier : `/tmp/meshtastic-agent.sock` | Une IP et un port : `127.0.0.1:8080` |
| **Portée** | La même machine, toujours | La machine ou le réseau, selon l'interface d'écoute |
| **Contrôle d'accès** | Les permissions du fichier et de son dossier | Aucun par défaut : sur `127.0.0.1`, **tout utilisateur** de la machine peut se connecter |
| **Conflits** | Deux programmes ne peuvent pas utiliser le même chemin | Deux programmes ne peuvent pas utiliser le même port, et un autre logiciel peut déjà occuper le tien |
| **Performance** | Un peu plus rapide : pas de pile réseau | Très légèrement plus lent, imperceptible pour un usage comme le nôtre |
| **Nettoyage** | Le fichier peut rester après un arrêt brutal, il faut le supprimer avant de réécouter | Rien à nettoyer |
| **Accès distant** | Impossible | Possible, si on le veut |
| **Outils de test** | `curl --unix-socket`, `nc -U` | `curl`, un navigateur, `nc` |

## Le cycle de vie d'un échange

Voici comment se déroule l'envoi d'un message par `send`, une fois le socket en place :

```mermaid
sequenceDiagram
    participant S as send (client)
    participant OS as Système
    participant A as Agent (serveur)
    participant R as Radio

    A->>OS: Écoute sur /tmp/meshtastic-agent.sock
    Note over OS: Le fichier socket apparaît

    S->>OS: Connexion au fichier socket
    OS->>A: Nouvelle connexion
    S->>A: POST /send {"Message": "Salut!"}
    A->>A: Vérifie le message, le met en file
    A-->>S: 202 Accepted
    Note over S: send s'arrête
    A->>R: Envoi sur le mesh

    A->>OS: Arrêt (Ctrl+C) : fermeture et suppression du fichier
```

Si l'agent ne tourne pas, la connexion échoue immédiatement (« no such file or directory » ou « connection refused ») : `send` peut afficher clairement « agent non démarré ».

## Le piège du fichier orphelin

Si l'agent est tué brutalement (coupure de courant, `kill -9`), il n'a pas le temps de supprimer son fichier socket. Au prochain démarrage, l'écoute échoue :

```
listen unix /tmp/meshtastic-agent.sock: bind: address already in use
```

```mermaid
flowchart TB
    START["Démarrage de l'agent"] --> EXIST{"Le fichier socket<br/>existe déjà ?"}
    EXIST -- "non" --> LISTEN["Écoute sur le socket"]
    EXIST -- "oui : reste d'un arrêt brutal" --> RM["Supprimer le fichier"] --> LISTEN
    LISTEN --> RUN["L'agent tourne"]
    RUN --> STOP["Arrêt propre"] --> CLEAN["Suppression du fichier"]
```

D'où la ligne `os.Remove(socketPath)` avant l'écoute, dans la proposition de code. Elle suppose qu'un seul agent tourne à la fois. Sinon, le second supprimerait le socket du premier.

## Pourquoi un socket Unix pour l'agent

- **On ne veut parler qu'en local.** `send` tourne sur la même machine que l'agent. Un socket Unix ne peut pas être joint depuis le réseau, même par erreur de configuration.
- **Le contrôle d'accès est gratuit.** Avec un port sur `127.0.0.1`, n'importe quel utilisateur de la machine pourrait faire émettre la radio. Avec un socket Unix, ce sont les permissions du fichier qui décident.
- **Pas de numéro de port à choisir.** Pas de risque qu'un autre logiciel occupe déjà « notre » port.
- **Le code reste le même.** On garde HTTP et le `net/http` de Go, déjà utilisé pour Discord. Seule la manière de se connecter change.

## Quand préférer un port réseau

Le socket Unix ne convient plus dès qu'on veut sortir de la machine :

- piloter l'agent **depuis un autre ordinateur** ou depuis un téléphone ;
- proposer une **interface web** consultée dans un navigateur ;
- faire communiquer l'agent avec un programme dans un **autre conteneur** ou sur un autre serveur.

Il faudra alors ajouter ce que le socket Unix offrait gratuitement : une authentification (un jeton, par exemple), du chiffrement (HTTPS) si on traverse un réseau, et une écoute limitée à la bonne interface.

## Où placer le fichier socket

| Contexte | Emplacement conseillé | Pourquoi |
|---|---|---|
| Développement | `/tmp/meshtastic-agent.sock` | Simple, toujours accessible en écriture |
| Service systemd sous Linux | `/run/meshtastic-agent/agent.sock` | `/run` est vidé au redémarrage, et systemd peut créer ce dossier avec les bons droits (`RuntimeDirectory=`) |

Deux points d'attention :

- **Protéger le dossier, pas seulement le fichier.** Selon le système, les permissions du fichier socket lui-même ne sont pas toujours prises en compte. Placer le socket dans un dossier accessible uniquement à l'utilisateur de l'agent est la protection la plus sûre.
- **La longueur du chemin est limitée**, à environ 104 octets sur macOS et 108 sur Linux. Un chemin trop long fait échouer l'écoute.

## En résumé

- Un **socket** est une prise de communication fournie par le système. Ports réseau et sockets Unix sont deux façons de lui donner une adresse.
- **Ouvrir un port**, c'est créer un socket réseau sur une IP et un numéro. Selon l'interface et le pare-feu, il peut être joignable depuis la machine seule, le réseau local, ou internet.
- Un **socket Unix** a pour adresse un fichier. Il ne sort jamais de la machine, et ses permissions servent de contrôle d'accès.
- Pour faire parler `send` et l'agent sur la même machine, le socket Unix est le choix le plus simple et le plus sûr.
