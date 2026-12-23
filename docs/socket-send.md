# Envoyer des messages via l'agent : le socket Unix

## Le problème

L'agent lit la radio en continu sur le port série. Quand `send` ouvre le même port pour envoyer un message, les deux programmes se volent les octets : l'agent récupère les réponses destinées à `send`, et `send` échoue avec `failed to get radio info`.

Deux programmes ne peuvent pas partager un port série. Il faut donc qu'**un seul** programme parle à la radio : l'agent. `send` doit lui **demander** d'envoyer le message.

## Le principe

Un socket Unix est un **fichier spécial**, par exemple `/tmp/meshtastic-agent.sock`, qui sert de point de rendez-vous entre deux programmes sur la même machine. L'agent l'ouvre et écoute, `send` s'y connecte et parle. On y fait passer du HTTP, comme pour le webhook Discord, mais tout reste local.

```
send ──HTTP sur socket──→ agent : serveur ──channel──→ agent : envoi radio ──→ mesh
                          agent : lecture radio ──→ Discord
```

### Le trajet d'un message

1. Tu lances `send --message Salut!`.
2. `send` se connecte au socket et envoie `POST /send` avec le JSON `{"Message":"Salut!", ...}`.
3. Le serveur de l'agent vérifie le message, le pousse dans le channel `outbox`, puis répond `202 Accepted`.
4. La goroutine d'envoi radio lit le channel et appelle `Radio.SendTextMessage`.
5. `send` reçoit le `202` et s'arrête, en moins d'une seconde.

`send` ne touche jamais le port série : il n'y a plus de conflit possible.

### Ce que ça apporte

- Plus de conflit sur le port série.
- `send` répond instantanément, sans les quelques secondes d'initialisation de la radio.
- On applique enfin la règle « une seule goroutine écrit sur la radio ».
- La même porte d'entrée pourra servir plus tard à d'autres commandes, comme `status` ou la liste des nœuds.

## Côté agent : deux goroutines de plus

### L'envoi radio

C'est la seule goroutine qui écrit sur la radio :

```go
// radioconn
func SendLoop(ctx context.Context, outbox <-chan parsing.MeshtasticMessage) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case msg := <-outbox:
			if err := SendMessage(msg); err != nil {
				log.Error().Err(err).Msg("envoi radio échoué")
			}
		}
	}
}
```

### Le serveur

Dans un nouveau package, par exemple `control` :

```go
func Serve(ctx context.Context, socketPath string, outbox chan<- parsing.MeshtasticMessage) error {
	os.Remove(socketPath) // un socket laissé par un ancien lancement bloquerait l'écoute
	listener, err := net.Listen("unix", socketPath)
	if err != nil {
		return fmt.Errorf("socket %s : %w", socketPath, err)
	}
	defer os.Remove(socketPath)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /send", func(w http.ResponseWriter, r *http.Request) {
		var msg parsing.MeshtasticMessage
		if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&msg); err != nil {
			http.Error(w, "JSON invalide", http.StatusBadRequest)
			return
		}
		if msg.Message == "" || len(msg.Message) > 240 {
			http.Error(w, "message vide ou plus long que 240 octets", http.StatusBadRequest)
			return
		}
		select {
		case outbox <- msg:
			w.WriteHeader(http.StatusAccepted)
		default:
			http.Error(w, "file d'envoi pleine", http.StatusServiceUnavailable)
		}
	})

	server := &http.Server{Handler: mux}
	go func() { <-ctx.Done(); server.Close() }() // Ctrl+C arrête le serveur
	if err := server.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
```

- `io.LimitReader` empêche un client d'envoyer un corps énorme.
- Le `select` avec `default` refuse le message si la file est pleine, au lieu de bloquer la requête.

### Dans `agentRun`

On crée le channel et on lance les trois goroutines :

```go
outbox := make(chan parsing.MeshtasticMessage, 10)

group.Go(func() error { return radioconn.GetMessage(ctx, os.Getenv(DiscordWebhookUrl)) })
group.Go(func() error { return radioconn.SendLoop(ctx, outbox) })
group.Go(func() error { return control.Serve(ctx, viper.GetString(Socket), outbox) })
```

## Côté `send` : un client HTTP

```go
func sendRun() error {
	packet := parsing.MeshtasticMessage{ /* comme aujourd'hui */ }
	body, err := json.Marshal(packet)
	if err != nil {
		return err
	}

	client := &http.Client{
		Timeout: 5 * time.Second,
		Transport: &http.Transport{
			DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
				var d net.Dialer
				return d.DialContext(ctx, "unix", viper.GetString(Socket))
			},
		},
	}

	resp, err := client.Post("http://agent/send", "application/json", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("agent injoignable, est-il démarré ? %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusAccepted {
		reason, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("refusé par l'agent : %s", bytes.TrimSpace(reason))
	}
	log.Info().Msg("message transmis à l'agent")
	return nil
}
```

Plus de `Connect`, plus de `Close`, plus de `--radioDevPath` pour `send`. L'hôte `agent` dans l'URL est fictif : le `DialContext` envoie tout dans le socket.

## Les détails à connaître

- **Le flag `--socket`** devient un `PersistentFlag` de `rootCmd`, avec `/tmp/meshtastic-agent.sock` par défaut, pour que l'agent et `send` parlent du même fichier. `--radioDevPath` passe alors en `rootCmd.Flags()`, réservé à l'agent.
- **Ce que veut dire `202 Accepted`** : « mis en file d'attente », pas « parti sur le mesh ». Si l'envoi radio échoue ensuite, c'est l'agent qui le logue. Pour que `send` attende le vrai résultat, il faudrait renvoyer une réponse à travers le channel. On peut le faire plus tard.
- **La sécurité** : se connecter à un socket Unix exige le droit d'écriture sur le fichier. Avec les droits par défaut, seul ton utilisateur peut envoyer des messages. Personne sur le réseau n'y a accès.
- **Les noms dans le JSON** : sans tags, les clés sont `"Message"`, `"Channel"`… Ajoute des tags (`json:"message"`) à la struct si tu veux des minuscules, par exemple pour tester avec `curl`.
- **Lecture et écriture en parallèle** : `GetMessage` lit la radio pendant que `SendLoop` écrit. Ce n'est pas un problème : il y a un seul lecteur et un seul écrivain.

## Plan de mise en place

Chaque étape se teste seule.

1. **`SendLoop`** : ajouter la goroutine et le channel `outbox` dans `agentRun`. Tester en poussant un message dans le channel au démarrage.
2. **Le serveur** : ajouter le package `control` et la goroutine `Serve`. Tester avec `curl`, agent lancé :

   ```sh
   curl --unix-socket /tmp/meshtastic-agent.sock -d '{"Message":"coucou"}' http://agent/send
   ```

3. **`send`** : remplacer `Connect` et `SendMessage` par le client HTTP. Tester avec l'agent lancé, puis arrêté, pour vérifier le message « agent injoignable ».
4. **Les flags** : ajouter `--socket` en `PersistentFlag`, et passer `--radioDevPath` en flag réservé à l'agent.
