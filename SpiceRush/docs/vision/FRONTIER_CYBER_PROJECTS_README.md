# Frontier Cybersecurity, AI & Defense Projects

> A portfolio of audacious, technically serious projects that can begin as solo prototypes and grow into a research lab or venture-backed company.

**Edition:** December 2026  
**Purpose:** Choose a frontier project with a visible demo, a credible path to users, and a safety boundary that holds as capability grows.

## The thesis

The biggest opportunity is to build an **AI-native cyber range and defense platform**: a continuously running digital twin of an organization's software, identities, cloud, devices, and network. It simulates attacks safely, measures defenses, prioritizes real exposures, and lets defenders rehearse response before an incident.

That is the moonshot. The first wedge should be narrow: a self-contained enterprise cyber range that generates a realistic miniature company, runs authorized attack simulations inside it, and produces evidence-backed remediation. It can later connect to customers' real assets in read-only mode. This combines AI, software, hardware, and security while creating a product people can understand and buy.

## Portfolio at a glance

| Project | Ambition | First build | Buyer / backer |
|---|---|---|---|
| **Aegis: Autonomous Cyber Range** | Flight simulator for cyber defense | Cloud lab with synthetic company and safe attack/defend scenarios | CISOs, MSSPs, universities, cyber insurers |
| **Sentinel Mesh: AI Defense Fabric** | JARVIS for an organization's security operations | Connect identity + cloud logs; explain and queue verified response actions | Mid-market security teams, MSPs |
| **Digital Immune System for Devices** | Self-healing security for IoT/OT fleets | Asset inventory, behavior baseline, signed policy update in simulated plant | Manufacturers, utilities, robotics makers |
| **AgentShield: AI Agent Containment** | Zero-trust runtime for AI agents | Tool proxy that scopes, observes, and can revoke agent permissions | Enterprises adopting agents |
| **Cybernetic Security Lab** | Physical proving ground for AI and robotics defense | Sensor network, SDR receive-only experiments, robot test cell, digital twin | Research grants, universities, defense innovation |
| **RoboSentinel: Cyber-Physical Red Team Range** | Flight simulator for robot security and resilience | Simulated mobile robot + digital twin with injected faults and defender agent | Robotics vendors, insurers, universities, critical infrastructure |
| **SwarmShield: Resilient Robot Teams** | Cooperative robots that remain safe when one unit or network link is compromised | Simulated 3-robot fleet with spoofed telemetry, dropouts, and safe regrouping | Warehousing, inspection, emergency response R&D |
| **VisionGuard: Adversarial Perception Defense** | Test and protect robot perception against environmental deception | Gazebo/Isaac-style scenes with simulated occlusion, lighting, sensor noise, and detector uncertainty | Autonomous systems developers, research labs |
| **Post-Quantum Migration Autopilot** | Map and replace cryptographic risk before deadlines | Discover certificates/protocols in owned repos and test migration plans | Banks, government suppliers, cloud operators |
| **Personal Digital Bodyguard** | Private guardian for a person's full digital life | Browser/email warning assistant with explainable evidence | Consumers, banks, insurers, family safety providers |

## 1. Aegis — Autonomous Cyber Range

### Vision

An always-on, rewindable digital twin of a business where defenders can safely run realistic incident drills. Synthetic employees, cloud services, endpoints, identity providers, and decoy data create a believable environment without touching production systems.

### First prototype

- One-click deploy a miniature company stack into isolated disposable environments.
- Generate threat scenarios from a library of safe, deterministic playbooks.
- Let AI red-team agents attempt only pre-authorized objectives inside the range.
- Let blue-team agents investigate telemetry, propose containment, and explain evidence.
- Score detection coverage, time to understand, time to contain, and collateral effects.
- Snapshot/restore the entire range and replay the same incident for fair comparison.

### Advanced frontier

Translate a customer's sanitized architecture into a digital twin; continuously test defenses against a changing library of simulated tactics; prove whether each high-severity control works; produce board-ready evidence and prioritized fixes. Add hardware later: a small OT/robotics cell with PLC simulators, sensors, and industrial protocol emulators.

### Why it could matter

Security teams buy tools but often cannot tell whether their controls actually work together. A range that converts abstract risk into repeatable, measurable exercises can become a training platform, control-validation product, and eventually a security assurance layer.

### Guardrails

All adversary behavior stays in owned, isolated, resettable labs. Customer integrations begin read-only. No payloads designed to persist, evade detection, steal credentials, or target third parties. Every scenario has a scope manifest, network egress deny-by-default, time limit, kill switch, and event log.

## 2. Sentinel Mesh — AI Defense Fabric

### Vision

An intelligent defense coordinator that understands identity, endpoint, cloud, email, and network evidence as one system. It detects a suspicious chain rather than producing another disconnected alert, then proposes a response with proof and blast-radius estimates.

### First prototype

- Ingest sample or customer-approved read-only identity and cloud audit logs.
- Normalize identities, devices, sessions, and resources into a graph.
- Detect an explainable scenario such as unusual token use plus risky permission change.
- Present evidence timeline, confidence, missing evidence, and likely impact.
- Offer reversible containment actions for a human to approve; verify outcome afterward.

### Big version

An organization-wide defensive nervous system, using agents to triage, investigate, contain, and restore with policy-bound authority. The model recommends; deterministic policy and a human approval gate control high-impact actions.

### Business path

Start as an alert investigation co-pilot for one stack (e.g. Microsoft 365 + one cloud). Sell through MSSPs or mid-market security teams. Expand only where measured reduction in analyst time and false escalation is clear.

## 3. Digital Immune System for Connected Devices

### Vision

Every device has a verifiable identity, known-good behavior profile, signed software, and a safe recovery path. A fleet can quarantine a compromised sensor or robot without shutting down the whole operation.

### First prototype

- Simulated factory network plus ESP32/Raspberry Pi devices on an isolated VLAN.
- Device identity registry, firmware inventory, signed update workflow, and telemetry baseline.
- Detect a deliberately misconfigured or compromised test node using behavior deviations.
- Quarantine it at the gateway and recover from a known-good image.
- Demonstrate that loss of cloud connectivity does not disable local safety functions.

### Expansion

Move from lab to small manufacturers, building systems, labs, and robotics fleets. Develop tamper-evident inventory and policy attestations. Never let an AI model directly operate safety-critical control loops.

## 4. AgentShield — Zero-Trust Runtime for AI Agents

### Vision

An operating system security boundary for agents: each model gets only the tools, data, time, and action budget necessary for a task. Every read and write is mediated, auditable, revocable, and attributable.

### First prototype

- Place a proxy between an agent and its tools (files, shell, browser, APIs, MCP servers).
- Apply per-task allowlists, read/write boundaries, token and time budgets.
- Require human approval for external messages, purchases, deletion, permission changes, or device actions.
- Detect prompt injection from retrieved content and prevent it from changing policy.
- Provide a replayable event trace and a one-click revoke/kill action.

### Hard problem worth solving

Translate business intent into least-privilege tool permissions and explain why an agent was allowed or denied. Measure unsafe actions prevented, task completion, and user friction. This can become an enterprise agent gateway as organizations deploy more autonomous software.

## 5. Cybernetic Security Lab

### Vision

A physical lab where cyber defense meets robotics, embedded systems, radio, and AI. The lab tests how connected machines fail and how to make them resilient.

### Safe equipment path

1. Isolated router/firewall, managed switch, compute host, and separate IoT VLAN.
2. ESP32/STM32 boards, environmental sensors, USB logic analyzer, programmable low-voltage supply.
3. Small wheeled robot and robot simulator; cameras and motion sensors.
4. Receive-only SDR experiments first; transmit only in legally permitted bands with compliant equipment and authorization.
5. PLC/Modbus simulator and industrial protocol testbed; never attach experiments to production infrastructure.
6. Physical emergency stop, power cutoff, fire-safe battery storage, current limiting, and documented operating procedures.

### Research questions

- Can an AI diagnose a fault from correlated cyber and physical telemetry?
- Can a robot safely continue in a degraded network state?
- Can a defender distinguish benign model-driven automation from hostile control?
- Can firmware provenance and signed updates be made practical for inexpensive devices?

## 6. RoboSentinel — Cyber-Physical Red Team Range

### Vision

A robotics equivalent of an aviation simulator: a digital twin where teams rehearse cyber-physical incidents without risking people or machines. A simulated attacker injects bounded faults into the test world; a defender agent diagnoses the event, contains the affected component, and proves that the robot reached a safe state.

### First prototype

- Build a small ROS 2 mobile robot in Gazebo with a camera, lidar, odometry, and a simple mission.
- Create scenario switches for simulated sensor dropout, stale telemetry, command delay, malformed messages, and unauthorized-but-synthetic command attempts.
- Log ground truth, robot observations, network events, planner decisions, and safety-controller actions on one timeline.
- Have an AI defender classify the incident, cite the relevant telemetry, and recommend a bounded response such as stop, return to checkpoint, or isolate a simulated node.
- Score detection latency, safe-stop time, mission recovery, false alarms, and collateral disruption.
- Reset the world and replay identical scenarios to compare firmware, policies, and AI models.

### Advanced version

Connect simulation to a low-speed, low-mass rover in a guarded test area. Keep all fault injection in a local test network and use a physical emergency stop. Add a fleet dashboard, hardware-in-the-loop tests, signed robot configurations, incident replay, and evidence reports. Sell the range as a validation and training platform for robotics makers and industrial integrators.

## 7. SwarmShield — Resilient Robot Teams

Simulate a fleet of small inspection rovers coordinating over ROS 2. Inject benign lab-only conditions such as packet loss, delay, a missing teammate, conflicting map updates, and simulated identity mismatch. Build a defensive coordinator that detects degraded trust, limits the affected robot's privileges, maintains separation, and safely regroups. Measure task completion, safe spacing, recovery time, and whether the system fails safely when communications are lost. Keep the swarm non-kinetic and confined to simulation or a closed test arena.

## 8. VisionGuard — Adversarial Perception Defense

Test whether a robot's perception pipeline remains dependable when its environment changes. In simulation, vary lighting, camera exposure, dust-like visual noise, partial occlusion, reflective surfaces, and sensor disagreement. The AI layer should express uncertainty, cross-check sensors, request a second view, or stop in a known-safe state. The goal is robust perception testing and defense; do not build real-world concealment, targeting, or evasion systems.

## 9. Safe Robotics + AI Course Path (Udemy)

Course listings and ratings change. The links below were checked in December 2026; verify current ROS distribution compatibility, course contents, reviews, and price before enrolling. Prefer courses with simulation labs and downloadable code so you can learn before buying hardware.

### Recommended sequence

1. **ROS 2 foundations and simulation:** [ROS 2 Nav2: Navigation 2 Stack with SLAM and Navigation](https://www.udemy.com/course/ros2-nav2-stack/) by Edouard Renard. Covers ROS 2 navigation, Gazebo simulation, mapping/SLAM, obstacle avoidance, and Python control. The listing showed a 4.7/5 rating and a November 2025 update when checked. Confirm which ROS 2 distribution the course expects; the listing's learner feedback notes version-specific setup differences.
2. **Mobile robot planning:** [Self Driving and ROS 2 - Learn by Doing! Plan & Navigation](https://www.udemy.com/course/self-driving-and-ros-2-learn-by-doing-plan-navigation/) by Antonio Brandi. A longer practical path through ROS 2, Nav2, path and motion planning, behavior trees, Gazebo, and Python/C++. The listing showed a 4.8/5 rating and September 2026 update when checked.
3. **Robot arms and manipulation:** [Robotics and ROS 2 - Learn by Doing! Manipulators](https://www.udemy.com/course/robotics-and-ros-2-learn-by-doing-manipulators/) by Antonio Brandi. Covers ROS 2, kinematics, MoveIt 2, ros2_control, Gazebo, and digital twins. The listing showed a 4.4/5 rating and January 2026 update when checked; inspect recent reviews and environment setup before purchase.
4. **AI / perception complement:** [Udemy ROS + computer vision course search](https://www.udemy.com/courses/search/?q=ROS%202%20computer%20vision%20OpenCV) and [robotics machine learning course search](https://www.udemy.com/courses/search/?q=robotics%20machine%20learning%20reinforcement%20learning). Treat these as search links, then select a recently updated course that teaches OpenCV/perception, dataset evaluation, and simulation-based reinforcement learning. Avoid courses promising physical autonomy without covering safety, testing, and failure handling.

### Study plan tied to the projects

- **Weeks 1–2:** Python/C++ refresh, Linux, Git, basic electronics, coordinate frames, ROS 2 nodes/topics/services/actions. Complete a simulated publisher/subscriber exercise.
- **Weeks 3–5:** Gazebo world, URDF robot, camera/lidar, teleoperation, odometry. Build RoboSentinel's baseline robot and save a repeatable scenario.
- **Weeks 6–8:** SLAM, Nav2, path planning, behavior trees, obstacle avoidance. Add safe-stop and checkpoint recovery behaviors.
- **Weeks 9–10:** Computer vision and sensor fusion. Measure perception confidence under simulated lighting and sensor failures.
- **Weeks 11–12:** Security scenarios and defender telemetry. Add simulated packet loss/stale messages, event timelines, a bounded response policy, and evaluation metrics.
- **After simulation:** only then buy/build a small low-speed rover. Add physical E-stop, speed limits, guarded test area, and a human operator before running any experiment.

### Hardware/software starter kit

Begin with a computer capable of running Linux and a simulator; add ROS 2-compatible lidar/camera and a small differential-drive chassis only after the simulation works. Use a fused or current ROS 2 distribution supported by the selected courses, pin package versions in a container, and keep a reproducible setup guide. Use simulation as the default attack-injection target; do not inject faults into public networks or robots you do not own.

## 10. Post-Quantum Migration Autopilot

### Vision

Give an organization a living map of where cryptography is used, what data needs long-term confidentiality, and how to migrate protocols and libraries without breaking production.

### First prototype

- Scan only repositories, certificates, and endpoints explicitly owned/authorized.
- Build an inventory of algorithms, libraries, certificates, TLS configurations, and dependencies.
- Prioritize by exposure, data lifetime, and migration difficulty.
- Generate an upgrade branch and test matrix; never auto-merge crypto changes.
- Track policy milestones, exceptions, and evidence.

This is a less cinematic starting point than a robot defense fabric, but it can create immediate enterprise value and a strong bridge to a larger cyber resilience platform.

## 11. Personal Digital Bodyguard

### Vision

A private, user-controlled assistant that watches for phishing, account takeover clues, unsafe app permissions, identity exposure, and suspicious household devices. It explains the signal and provides a guided fix rather than silently acting.

### First prototype

Browser extension plus local desktop service; analyze a clicked link before navigation, explain suspicious indicators, check user-approved account security posture, and create a personalized remediation checklist. Keep sensitive mail and browsing context local where possible. Do not impersonate a user or autonomously send messages.

## Build strategy: moonshot without fantasy economics

### Stage 1 — Prove a vivid demo (0–3 months)

Choose Aegis or AgentShield. Build one end-to-end loop, with a video showing setup, a realistic scenario, the evidence, and a measurable outcome. Use synthetic data and a lab. Interview at least 20 security practitioners before expanding scope.

### Stage 2 — Prove repeated pain (3–9 months)

Run design-partner pilots. Track activation, weekly use, time saved, false positives, containment safety, and renewal intent. Ask customers to pay for the pilot, even if modestly. Build integrations only when multiple buyers request them.

### Stage 3 — Prove a business (9–18 months)

Develop repeatable onboarding, support, security documentation, data handling controls, and an integration ecosystem. Pursue grants, accelerators, or seed investment with user evidence and a clear wedge, not only a cinematic demo.

### Stage 4 — Expand the platform

Unify identity, cloud, endpoint, agent, and device signals into a permissioned defensive graph. Add physical cyber range modules and hardware only when customers or research partners pull them in.

## Claude vs Codex: which helps where?

**Important distinction:** Claude is a family of models and products from Anthropic. Codex is OpenAI's coding-agent experience and ecosystem; it uses OpenAI models, and its available model choices vary over time and by plan. So this is not a clean model-versus-model comparison. Compare **Claude models / Claude Code** with **the model selected inside Codex / the Codex agent workflow**.

| Work | Claude / Claude Code may be a strong fit when… | Codex may be a strong fit when… |
|---|---|---|
| Large codebase orientation | You want to discuss architecture, inspect long context, and iterate conversationally | You want an agent to inspect a repo, make a patch, run commands, and return a reviewable diff |
| Long autonomous implementation | Claude Code's tool loop and your configured MCP/tooling fit the repo | You want a coding-focused agent with sandboxed execution, task delegation, and integrated review workflow |
| Writing/design exploration | You want a high-context dialogue to explore product requirements and alternative designs | You want the same workspace to turn a design brief into files, code, tests, and deliverables |
| OpenAI-specific integration | You need Anthropic models or Claude Code workflows | You want native alignment with OpenAI APIs, Codex SDK/CLI/app and OpenAI model capabilities |
| Cost, speed, and access | You can evaluate Anthropic API, Claude plan limits, context, and tool access for your workload | You can evaluate the selected Codex model, plan quotas, API price, and execution environment |

### Practical recommendation for this project

- Use **Codex** for repo-grounded implementation: architecture spikes, device adapters, UI wiring, tests you request, and code review of concrete diffs.
- Use **Claude** as a second opinion for product specs, threat models, long-document synthesis, alternative architecture, and code review from an independent model family.
- For critical security findings, have both models cite exact code/evidence, then verify manually and with deterministic tools. Agreement is not proof.
- Run a small bake-off with five real tasks from this project. Score correctness, completeness, tool safety, latency, cost, and how much cleanup you needed. Product defaults and model generations change quickly; recheck current model catalogs before choosing.

Codex currently combines a model selector with an agent experience for software development; OpenAI's documentation recommends choosing among models based on task difficulty, cost, and available tools. Anthropic documents Claude models and Claude Code as long-horizon agentic workflows with tool and subagent controls. These are vendor descriptions, not an independent benchmark, so the table above is a workflow-based recommendation rather than a universal ranking. [OpenAI Codex overview](https://help.openai.com/en/articles/20001275-chatgpt-work-and-codex) · [OpenAI model selection](https://developers.openai.com/api/docs/guides/model-selection) · [Anthropic model lifecycle](https://docs.anthropic.com/en/docs/about-claude/model-deprecations) · [Anthropic agentic prompting guidance](https://docs.anthropic.com/en/docs/build-with-claude/prompt-engineering/prompt-templates-and-variables)

## Safety and authorization charter

This portfolio includes offensive security research, but offensive capability is confined to **authorized, isolated environments**. The intended work is defensive validation, education, and resilience engineering. Explicitly exclude:

- Unauthorized access, scanning, or exploitation of third-party systems.
- Credential theft, persistence, stealth/evasion, destructive payloads, or exfiltration.
- Malware deployment, botnets, ransomware, or instructions to bypass protections.
- Weapon guidance, targeting, autonomous force, or offensive physical systems.
- RF jamming, interception, or transmission without legal authority and compliant equipment.

Every lab exercise should declare owner, scope, allowed targets, network boundary, time window, rollback, logging, and emergency stop. Use synthetic identities and data. For defense-sector work, keep prototypes non-kinetic and focused on cyber resilience, simulation, sensing, communications security, and safety assurance; seek qualified legal, export-control, and safety review before institutional partnerships.

## Investor narrative

**Problem:** Security stacks emit alerts while organizations still lack proof that their defenses work, safe practice environments, and visibility into newly deployed AI agents and connected devices.

**Product:** A cyber range and defensive control plane that simulates realistic threats, verifies controls, and converts evidence into bounded, auditable response.

**Why now:** AI agents and connected devices are expanding the number of identities, tools, and actions defenders must govern. Buyers are looking for automation, but trust and verification determine adoption.

**Wedge:** Start with a repeatable, isolated cyber range or agent-permission gateway. Expand into continuous validation only after customer pull.

**Proof investors will expect:** Design partners, paid pilots, weekly use, measurable time-to-investigation improvement, safe action reliability, integration depth, and evidence that distribution is repeatable.

## Success measures

- Time to deploy a range and replay a scenario.
- Percentage of simulated attack paths detected and correctly explained.
- Analyst time saved per investigated incident.
- False positive and unsafe-action proposal rates.
- Human approval rate and rollback success for bounded actions.
- Weekly active teams, pilot conversion, retention, and expansion revenue.
- Number of device/model integrations maintained per engineering hour.

## Source notes

Current market and model statements are deliberately kept modest because funding, model capabilities, and product limits change rapidly. Verify model availability, API prices, and local legal requirements before implementation. This is a project strategy document, not a financial or legal forecast.

- [OpenAI Codex and Work](https://help.openai.com/en/articles/20001275-chatgpt-work-and-codex)
- [OpenAI model selection](https://developers.openai.com/api/docs/guides/model-selection)
- [Anthropic model lifecycle](https://docs.anthropic.com/en/docs/about-claude/model-deprecations)
- [Anthropic agent workflows](https://docs.anthropic.com/en/docs/build-with-claude/prompt-engineering/prompt-templates-and-variables)
- [NIST Cybersecurity Framework](https://www.nist.gov/cyberframework)
- [MITRE ATT&CK](https://attack.mitre.org/)
- [CISA Secure by Design](https://www.cisa.gov/securebydesign)
