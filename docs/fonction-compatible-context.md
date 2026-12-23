# Écrire une fonction en boucle compatible avec le `ctx`

Pour tourner dans le groupe de `mainRun`, une fonction en boucle a besoin de trois choses : recevoir le `ctx`, le surveiller à chaque tour, et renvoyer une `error`.

## Le modèle

```go
func Bidon(ctx context.Context) error {
	for {
		// ... le travail de chaque tour ...
		log.Info().Msg("bidon tourne")

		select {
		case <-ctx.Done():
			return nil // arrêt demandé : on sort proprement
		case <-time.After(2 * time.Second):
			// pause entre deux tours
		}
	}
}
```

Puis dans `mainRun`, une ligne de plus :

```go
group.Go(func() error { return radioconn.Bidon(ctx) })
```

| Élément | Pourquoi |
|---|---|
| `ctx context.Context` en paramètre | Pour recevoir le signal d'arrêt |
| `case <-ctx.Done(): return nil` | Pour sortir dès que le `ctx` est annulé |
| `error` en retour | Pour que `group.Go` l'accepte, et pouvoir signaler une panne avec `return fmt.Errorf(...)` |

## `select` ou `if ctx.Err()` : comment choisir

Tout dépend de **l'endroit où ta boucle passe son temps à attendre**. Le `ctx` doit être surveillé *pendant* cette attente, sinon l'arrêt est retardé d'autant.

### Ta boucle fait une pause que tu choisis → `select`

Une pause, un minuteur ou la lecture d'un channel : c'est toi qui décides d'attendre. Le `select` attend **en même temps** la fin de la pause et l'ordre d'arrêt, et réagit au premier des deux.

```go
select {
case <-ctx.Done():
	return nil
case <-time.After(5 * time.Second):
}
```

Exemple : `SendMessage`, qui envoie toutes les 5 secondes. Avec un `time.Sleep` à la place, un Ctrl+C attendrait jusqu'à 5 secondes avant d'être pris en compte.

### Ta boucle attend déjà un appel qui rend la main tout seul → `if ctx.Err()`

L'attente se passe dans un appel que tu ne contrôles pas, et qui n'accepte pas de `ctx`. Il rend quand même la main régulièrement. Tu ne peux pas l'interrompre : tu vérifies donc le `ctx` entre deux appels.

```go
for {
	if ctx.Err() != nil {
		return nil
	}
	responses, err := Radio.ReadResponse(false)
	// ...
}
```

Exemple : `GetMessage`. `ReadResponse` rend la main dès que la radio se tait, donc l'arrêt prend au plus la durée d'un appel.

### L'appel bloquant accepte un `ctx` → donne-le-lui

Beaucoup de fonctions de la bibliothèque standard prennent un `ctx` et s'interrompent d'elles-mêmes à l'annulation. C'est la meilleure option quand elle existe :

```go
exec.CommandContext(ctx, "fichero", "text", message)
http.NewRequestWithContext(ctx, "POST", webhookURL, body) // pour Discord
```

### Le piège : un appel qui bloque pour toujours sans accepter de `ctx`

Ni le `select` ni le `if` n'y peuvent rien, puisque la boucle n'atteint jamais la vérification. Il faut alors trouver un moyen de débloquer l'appel, par exemple en fermant la connexion, ou choisir une autre fonction.

### En résumé

| Où ta boucle attend | Outil |
|---|---|
| Une pause ou un channel que tu choisis | `select` avec `case <-ctx.Done()` |
| Un appel qui rend la main seul, sans `ctx` | `if ctx.Err() != nil` en début de tour |
| Un appel qui accepte un `ctx` | Lui passer le `ctx` |

Une boucle **qui ne regarde jamais le `ctx`** ne s'arrêtera jamais, et `group.Wait()` l'attendra pour toujours.

## Renvoyer une erreur

Oui, il suffit de la renvoyer : c'est l'appelant qui s'en occupe. Ici, le chemin est le suivant :

```
ta fonction → group.Go → group.Wait() → mainRun → main.go, qui l'affiche
```

Trois règles :

- **Ajoute du contexte** avec `fmt.Errorf("lecture radio : %w", err)`, pour savoir d'où vient l'erreur en lisant le log.
- **Logue ou renvoie, pas les deux**, sinon l'erreur apparaît en double.
- **Ne renvoie que ce qui est grave.** Dans le groupe, une erreur renvoyée annule le `ctx` et arrête **tout** l'agent. Une erreur passagère, comme un webhook Discord qui échoue une fois, se logue et la boucle continue.
