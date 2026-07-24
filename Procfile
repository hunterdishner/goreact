migrate: bash -c "go run ./cmd/migrate; tail -f /dev/null"
frontend: npm run dev --prefix frontend
api: air
stripe: stripe listen --forward-to localhost:9000/stripe/webhook
