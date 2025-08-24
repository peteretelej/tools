module github.com/peteretelej/tools/active_conn

go 1.25

require (
	github.com/go-sql-driver/mysql v1.9.3
	github.com/peteretelej/tools v0.0.0
)

require filippo.io/edwards25519 v1.1.0 // indirect

replace github.com/peteretelej/tools => ..
