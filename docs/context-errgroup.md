# `context.Background()`, `defer stop()` et `ctx` dans `mainRun`

Le code concerné, dans `cmd/root.go` :

```go
sigCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
defer stop()

group, ctx := errgroup.NewContext(sigCtx)

group.Go(func() error { return radioconn.GetMessage(ctx) })
group.Go(func() error { return radioconn.SendMessage(ctx, viper.GetString(Message)) })

return group.Wait()
```

Il y a trois pièces, chacune avec un rôle précis. Le plus parlant est de regarder ce qui casserait sans chacune.

Schéma d'ensemble : [schema-context-errgroup.svg](schema-context-errgroup.svg).

## `context.Background()` : la racine

Un contexte se crée toujours **à partir d'un autre**, son parent. Il faut donc un point de départ, et c'est `context.Background()` : un contexte vide, qui n'est **jamais annulé** et ne porte aucune information.

```go
signal.NotifyContext(context.Background(), ...)
//                   └── « pars de rien »
```

Tu ne l'utilises pas pour lui-même, uniquement comme base pour construire le premier vrai contexte. On l'écrit en général une seule fois, tout en haut du programme, ici dans `mainRun`.

**Sans lui :** impossible, `NotifyContext` exige un parent.

## `defer stop()` : le nettoyage

`signal.NotifyContext` renvoie deux choses : le contexte `sigCtx`, et une fonction `stop`. Pendant que le programme tourne, Go **intercepte** Ctrl+C pour annuler `sigCtx`, au lieu de laisser le système tuer le programme. Appeler `stop()`, c'est dire « arrête d'intercepter, rends à Ctrl+C son comportement normal ». Ça annule aussi `sigCtx`, s'il ne l'était pas déjà.

Le `defer` signifie : « exécute ça **à la sortie** de la fonction, quelle qu'en soit la raison ». C'est le même principe que `defer radioconn.Radio.Close()` : on ouvre une ressource, et on programme tout de suite sa fermeture pour ne pas l'oublier.

**Sans lui :** ça marche, mais une ressource reste ouverte. Le cas concret : si l'arrêt se bloque (une radio qui ne répond plus, par exemple) et que tu refais Ctrl+C, ce second appui est intercepté lui aussi et **ne fait rien**. Avec `stop()`, une fois l'arrêt lancé, un second Ctrl+C tue vraiment le programme. Et `go vet` signale l'oubli de `stop`.

## `ctx` : le contexte que les goroutines surveillent

C'est le seul contexte **donné** à `GetMessage` et `SendMessage`. Il réunit les deux raisons de s'arrêter :

```
ctx annulé  =  Ctrl+C ou SIGTERM (hérité de sigCtx)
            OU une goroutine a renvoyé une erreur (ajouté par l'errgroup)
```

Les goroutines n'ont pas à savoir **pourquoi** elles doivent s'arrêter. Elles surveillent un seul signal, `ctx.Done()`, et sortent quand il arrive.

**Si on donnait `sigCtx` à la place :** Ctrl+C marcherait toujours, mais quand `GetMessage` échoue, `SendMessage` ne serait **jamais prévenue**. Elle continuerait d'envoyer indéfiniment, `group.Wait()` l'attendrait pour toujours, et le programme ne s'arrêterait jamais.

## En résumé

| Élément | Rôle | Sans lui |
|---|---|---|
| `context.Background()` | Point de départ de la chaîne | Impossible de créer le premier contexte |
| `defer stop()` | Rend Ctrl+C à la normale en sortant | Un second Ctrl+C serait sans effet |
| `ctx` | Le signal d'arrêt unique des goroutines | Une goroutine en erreur ne préviendrait pas l'autre |
