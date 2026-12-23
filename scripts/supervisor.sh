#!/system/bin/sh
export TZ=Europe/Moscow
BASE=/data/local/tmp/ya-tamagotchi
RUN="$BASE/run"
LOG="$RUN/tamagotchi.log"
SUPPID="$RUN/supervisor.pid"
APPPID="$RUN/tamagotchi.pid"
mkdir -p "$RUN"
echo $$ > "$SUPPID"

cleanup() {
    [ -f "$APPPID" ] && kill "$(cat "$APPPID" 2>/dev/null)" 2>/dev/null || true
    rm -f "$APPPID" "$SUPPID"
    exit 0
}
trap cleanup TERM INT

while true; do
    echo "[$(date "+%Y-%m-%d %H:%M:%S")] starting station-tamagotchi" >> "$LOG"
    "$BASE/station-tamagotchi" -fb /dev/graphics/fb4 -http 127.0.0.1:7055 >> "$LOG" 2>&1 &
    PID=$!
    echo "$PID" > "$APPPID"
    wait "$PID"
    RC=$?
    rm -f "$APPPID"
    echo "[$(date "+%Y-%m-%d %H:%M:%S")] station-tamagotchi exited rc=$RC" >> "$LOG"
    sleep 2
done
