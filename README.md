# How to run

```bash
go run . serve
```

## Migrations

### Apply new migrations manually

```bash
go run . migrate up
```

### Create a new migration

```bash
go run . migrate create "your_new_migration"
```

### Revert the last applied migration(s)

```bash
go run . migrate down [number]
```

### Generate a full snapshot of your current collections configuration

```bash
go run . migrate collections
```

### Remove any entry from the _migrations table that doesn't have a related migration file associated with it

```bash
go run . migrate history-sync
```
