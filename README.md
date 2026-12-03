# Linkbox

Kleiner Uptime-Monitor, gebaut mit [Laravel for Go](https://laravel.com/go/docs) (Beta), Inertia, React und SQLite.

- Registrierung, Login, Logout (Session-Auth)
- Link hinzufügen: sofort eine erste Prüfung, danach jede Minute
- Jede Prüfung wird gespeichert (`link_checks`): Status, Antwortzeit, Fehler
- Dashboard: letzte Antwortzeit, Durchschnitt und p99 der letzten 24 h, Uptime
- Nur öffentliche http(s)-Adressen werden akzeptiert

## Starten

```sh
cp .env.example .env
laravel key:generate
laravel migrate
laravel dev            # Server, Queue-Worker, Vite
laravel schedule:work  # zweites Terminal: stößt jede Minute die Prüfungen an
```

Im Betrieb braucht der Scheduler einen Cron-Eintrag: `* * * * * cd /pfad && ./app schedule:run`.

## Tests

```sh
go test ./...
npm run types:check && npm run check
```

## Aufbau

| Pfad | Inhalt |
| --- | --- |
| `jobs/check_link.go` | Ruft die URL ab und speichert das Ergebnis |
| `commands/schedule.go` | Verteilt jede Minute einen Job pro Link |
| `support/monitoring/` | Statistik (Durchschnitt, p99) und URL-Prüfung |
| `handlers/` | Links, Login, Registrierung |
| `resources/js/pages/` | React-Seiten (Inertia) |
