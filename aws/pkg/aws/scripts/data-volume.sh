# Mount secondary data volume. On Nitro instances, resolve NVMe device names.
# See: https://docs.aws.amazon.com/ebs/latest/userguide/nvme-ebs-volumes.html
DATA_DEV="@DEVICE@"
SNAPSHOT_ID="@SNAPSHOT_ID@"
VOLUME_ID="@VOLUME_ID@"

EXPECTED_SHORT=$(echo "$DATA_DEV" | sed 's|^/dev/||')
VOL_SERIAL=$(echo "$VOLUME_ID" | tr -d '-')
TRIES=0
while [ "$TRIES" -lt 30 ]; do
  if [ -b "$DATA_DEV" ]; then break; fi
  if command -v ebsnvme-id >/dev/null 2>&1; then
    for nvmedev in /dev/nvme[0-9]*n1; do
      [ -b "$nvmedev" ] || continue
      MAPPED=$(ebsnvme-id -b "$nvmedev" 2>/dev/null | sed 's|^/dev/||')
      if [ "$MAPPED" = "$EXPECTED_SHORT" ]; then DATA_DEV="$nvmedev"; break 2; fi
    done
  fi
  if [ -n "$VOL_SERIAL" ]; then
    for nvmedev in /dev/nvme[0-9]*n1; do
      [ -b "$nvmedev" ] || continue
      SERIAL=$(cat "/sys/block/$(basename "$nvmedev")/device/serial" 2>/dev/null | tr -d ' ')
      if [ "$SERIAL" = "$VOL_SERIAL" ]; then DATA_DEV="$nvmedev"; break 2; fi
    done
  fi
  sleep 2; TRIES=$((TRIES + 1))
done
if [ ! -b "$DATA_DEV" ]; then
  echo "ERROR: data volume device @DEVICE@ (volume $VOLUME_ID) not found" >&2; exit 1
fi
mkdir -p "@MOUNT_PATH@"
if ! blkid "$DATA_DEV" >/dev/null 2>&1; then
  if [ -n "$SNAPSHOT_ID" ]; then
    echo "ERROR: snapshot volume $DATA_DEV has no recognizable filesystem" >&2; exit 1
  fi
  mkfs.ext4 -q "$DATA_DEV"
fi
DATA_FSTYPE=$(blkid -s TYPE -o value "$DATA_DEV")
if [ -z "$DATA_FSTYPE" ]; then
  echo "ERROR: failed to detect filesystem type for $DATA_DEV" >&2; exit 1
fi
DATA_UUID=$(blkid -s UUID -o value "$DATA_DEV")
if [ -z "$DATA_UUID" ]; then
  echo "ERROR: failed to get UUID for data volume $DATA_DEV" >&2; exit 1
fi
if ! grep -q "UUID=$DATA_UUID" /etc/fstab; then
  echo "UUID=$DATA_UUID @MOUNT_PATH@ $DATA_FSTYPE defaults,nofail 0 2" >> /etc/fstab
fi
mount -a
if ! mountpoint -q "@MOUNT_PATH@"; then
  echo "ERROR: failed to mount data volume at @MOUNT_PATH@" >&2; exit 1
fi
case "$DATA_FSTYPE" in ext4) resize2fs "$DATA_DEV" 2>/dev/null;; xfs) xfs_growfs "@MOUNT_PATH@" 2>/dev/null;; esac
chown devsy:devsy "@MOUNT_PATH@"
mkdir -p "@MOUNT_PATH@/.containerd-root" || { echo "ERROR: failed to create containerd root dir" >&2; exit 1; }
mkdir -p /var/lib/containerd || { echo "ERROR: failed to create /var/lib/containerd" >&2; exit 1; }
if ! mountpoint -q /var/lib/containerd; then
  if ! mount --bind "@MOUNT_PATH@/.containerd-root" /var/lib/containerd; then
    echo "ERROR: failed to bind-mount containerd root" >&2; exit 1
  fi
fi
if ! grep -qF '@MOUNT_PATH@/.containerd-root /var/lib/containerd' /etc/fstab; then
  FSTAB_ENTRY="@MOUNT_PATH@/.containerd-root /var/lib/containerd none bind 0 0"
  echo "$FSTAB_ENTRY" >> /etc/fstab || { echo "ERROR: failed to update /etc/fstab" >&2; exit 1; }
fi
if [ -n "$SNAPSHOT_ID" ] && [ -d "@MOUNT_PATH@/containers" ]; then
  rm -rf "@MOUNT_PATH@/containers"/* || true
  rm -rf "@MOUNT_PATH@/network/files"/* || true
fi
