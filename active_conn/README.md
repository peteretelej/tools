# active_conn

Prints the number of active MySQL connections to a database at a desired interval (default: 5seconds)

Needs DB credentials exported, for example

```
export DB_HOST=localhost
export DB_USER=demo
export DB_PASS=demo123
```

Alternatively, create a `.env` file (loaded automatically) or use `--env-file` for custom files: `./active_conn --env-file custom.env`

## Usage:

```
./active_conn -interval 10s
```

- Print number of active connections every 10 seconds

```
./active_conn -env-file custom.env -interval 30s
```

- Use custom environment file and check every 30 seconds
