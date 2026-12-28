- **`agentbus runner`, `join` and `up` check `-name` as they start**: a name
  over 128 bytes, not UTF-8, or with a control character exits 2 with a
  message, also on a machine that has already joined, which keeps its name.
