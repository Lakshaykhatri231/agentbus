- **`agentbus up -name NAME` names this machine** on the Machines page, as
  `agentbus runner -name` does; without it the name is the host name, as
  before. A machine keeps the name it first registered with: to rename up's,
  stop `up`, run `agentbus server`, remove the machine once it has been
  offline a minute, then start `up -name` again.
