# --- K3s install (kubernetes deployment mode) ---
{
  @VERSION_ENV@export INSTALL_K3S_EXEC="@EXEC_ARGS@"
  curl -sfL https://get.k3s.io | sh -
} >> @LOG@ 2>&1 || { echo "ERROR: K3s install failed (see @LOG@)" >&2; exit 1; }

# Restrict the cluster-admin kubeconfig to root and the devsy agent user.
{
  chown root:devsy @KUBECONFIG@
  chmod 0640 @KUBECONFIG@
} >> @LOG@ 2>&1 || { echo "ERROR: failed to restrict kubeconfig permissions (see @LOG@)" >&2; exit 1; }

# Wait for the K3s API server and the node to become Ready.
K3S_TRIES=0
until k3s kubectl wait --for=condition=Ready node --all --timeout=10s >> @LOG@ 2>&1; do
  K3S_TRIES=$((K3S_TRIES + 1))
  if [ "$K3S_TRIES" -ge 30 ]; then
    echo "ERROR: K3s node did not become Ready (see @LOG@)" >&2; exit 1
  fi
  sleep 5
done
