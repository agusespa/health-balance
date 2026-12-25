<p align="center"> <img src="web/static/icons/icon-192-36074ac33339.png" alt="Health Balance icon" width="128"> </p>

# Health Balance

A self-hosted web app that tracks your **Biological Reserve Score**, a weekly estimate of your long-term health reserve, from your health data and gym log.

- **Weekly score**: built from health markers (such as VO2 max and blood pressure) and behaviours (such as sleep and exercise). **Profile → How it works** in the app explains it.
- **Nutrition**: energy balance, macros, fiber and water over the last 7 days.
- **Trends**: 90-day and 2-year charts of the daily measures.
- **AI insights**: a summary of the latest week, written by Claude when you ask for it.
- **Integrations**: an HTTP endpoint for sending health data, and read-only MCP for AI assistants.

## Hosting

You need a server with Docker Compose and a domain on Cloudflare. The provided [`docker-compose.yml`](docker-compose.yml) runs `ghcr.io/agusespa/health-balance` next to `cloudflared`. It also joins the Docker network of a Claude Code container, used for AI insights; without one, remove the `claude` network and the `CLAUDE_*` variables from the file.

1. In Cloudflare Zero Trust, create a tunnel and copy its token. Add a public hostname to it, e.g. `health.example.com`, pointing to `http://health-balance:8080`.
2. Protect that hostname with Access, as described in [Authentication](#authentication).
3. On the server, put `docker-compose.yml` in a folder, with a `.env` next to it:

   ```dotenv
   TUNNEL_TOKEN=<your tunnel token>
   CLAUDE_NETWORK=<the network your Claude container is on>
   ```

4. Run `docker compose up -d`, open `https://health.example.com` on your phone, add it to your home screen and fill in your profile in **Settings**.

To update, run `docker compose pull && docker compose up -d`.

## Authentication

Health Balance has no login of its own, and that includes its API and MCP. Cloudflare Access is what protects it:

> [!IMPORTANT]
> Never publish the container's port. Anything that can reach it directly can read and change your data, including other containers on the same Docker network, so only run services you trust there.

- **You, in the browser**: create a self-hosted Access application covering the whole hostname, with an Allow policy for your own email address.
- **Automations on the same Docker network** (e.g. n8n): call `http://health-balance:8080` directly. No credentials are needed.
- **Scripts and MCP clients elsewhere**: create an Access service token, allow it with a **Service Auth** policy, and send its `CF-Access-Client-Id` and `CF-Access-Client-Secret` headers with every request.
- **AI assistants that log in with OAuth** (e.g. Claude on the web or phone): turn on **Managed OAuth** in the Access application's advanced settings and add the assistant's callback URL to the allowed redirect URIs. For Claude, these are `https://claude.ai/api/mcp/auth_callback` and `https://claude.com/api/mcp/auth_callback`. Then add `https://health.example.com/mcp` as a custom connector, leaving the OAuth client fields empty.

## Configuration

| Variable | Default | Purpose |
| --- | --- | --- |
| `CLAUDE_RUN_URL` | `http://claude:8080/run` in compose | Claude Code container used for AI insights. |
| `CLAUDE_RUN_MODEL` | `sonnet` | Its model. |
| `ANTHROPIC_API_KEY` | unset | Alternative to `CLAUDE_RUN_URL`: insights through the Claude API. |
| `ANTHROPIC_MODEL` | `claude-sonnet-5-5` | Model used with the API key. |
| `DB_PATH` | `/app/data/health.db` | Database file. |
| `PORT` | `8080` | Listen port. |

With AI insights on, your profile, scores and daily values are sent to Claude.

## Sending health data

Post the last 7 days once a day, for example from an iPhone Shortcut through n8n. Days already stored are overwritten.

```
POST /api/ingest/health
Content-Type: application/json

{"rows": "KEY;value;unit;start;end;source\n…"}
```

Send one sample per line, with ISO 8601 times including the UTC offset. Remove duplicates first: every line counts.

| KEY | Measure | Units | Daily value |
| --- | --- | --- | --- |
| `RHR` | Resting heart rate | count/min, bpm | latest |
| `VO2` | VO2 max | mL/(kg·min) | latest |
| `CR` | Cardio recovery | count/min, bpm | latest |
| `HRV` | Heart rate variability | ms | mean |
| `WEIGHT` | Weight | kg, g, lb | mean |
| `WAIST` | Waist | cm, mm, m, in | mean |
| `BPSYS` | Systolic blood pressure | mmHg | mean |
| `BPDIA` | Diastolic blood pressure | mmHg | mean |
| `STEPS` | Steps | count | sum* |
| `EXMIN` | Exercise | min, h, s | sum* |
| `SETS` | Gym working sets | count | sum* |
| `SLEEP` | Sleep stage segment | ignored | see below |
| `MIND` | Mindfulness session | ignored | sessions and minutes |
| `KCAL` | Dietary energy | kcal, Cal, kJ | sum*† |
| `PROTEIN` | Protein | g, mg | sum*† |
| `CARBS` | Carbohydrates | g, mg | sum*† |
| `FAT` | Total fat | g, mg | sum*† |
| `FIBER` | Fiber | g, mg | sum*† |
| `WATER` | Water | mL, cL, dL, L, fl oz | sum*† |
| `ACTIVE` | Active energy burned | kcal, Cal, kJ | sum* |
| `RESTING` | Resting energy burned | kcal, Cal, kJ | sum* |

\* The sum of every line for that day. The oldest day in each request is skipped for summed and averaged measures, since it's usually incomplete.

† Days without a sample are cleared when the request contains the key, so entries deleted from your food diary are deleted here too.

`SLEEP` takes the stage as its value (`inbed`, `asleep`, `core`, `deep`, `rem` or `awake`) and counts toward the day you wake up.

To load older data, copy an Apple Health `export.xml` into `./data` and run:

```bash
docker exec health-balance ./backfill-health -export /app/data/export.xml -db /app/data/health.db
```

## Backups

Everything is in `./data/health.db` (SQLite). Back it up with `sqlite3` rather than by copying the file, which can miss recent changes:

```bash
sqlite3 ./data/health.db ".backup '/path/to/backup.db'"
```

To restore, stop the app, delete `health.db-wal` and `health.db-shm`, copy the backup over `health.db` and start the app again.
