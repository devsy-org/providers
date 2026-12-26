# --- Hook: @NAME@ ---
echo "@ENCODED@" | base64 -d > @TMP@
chmod +x @TMP@
/bin/sh @TMP@ >> @LOG@ 2>&1 || echo "WARNING: @NAME@ hook failed (see @LOG@)" >&2
rm -f @TMP@
