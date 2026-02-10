FROM envoyproxy/envoy:v1.28-latest

# Copy configuration and proto descriptor
COPY envoy.yaml /etc/envoy/envoy.yaml
COPY workflow.pb /etc/envoy/workflow.pb

# Run as root to avoid permission issues
USER root

# Direct command without entrypoint
ENTRYPOINT []
CMD ["/usr/local/bin/envoy", "-c", "/etc/envoy/envoy.yaml", "--log-level", "info"]
