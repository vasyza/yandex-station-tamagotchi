#!/system/bin/sh
BASE=/data/local/tmp/ya-tamagotchi
RUN="$BASE/run"
SUPPID="$RUN/supervisor.pid"
mkdir -p "$RUN"

if [ -f "$SUPPID" ] && kill -0 "$(cat "$SUPPID" 2>/dev/null)" 2>/dev/null; then
    exit 0
fi

nohup "$BASE/supervisor.sh" >/dev/null 2>&1 &
