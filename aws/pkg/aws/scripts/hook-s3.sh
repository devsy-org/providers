# --- Hook: @NAME@ ---
if aws s3 cp @URI@ @TMP@ >> @LOG@ 2>&1; then
  chmod +x @TMP@
  /bin/sh @TMP@ >> @LOG@ 2>&1 || echo "WARNING: @NAME@ hook failed (see @LOG@)" >&2
else
  echo "WARNING: @NAME@ hook S3 download failed (see @LOG@)" >&2
fi
rm -f @TMP@
