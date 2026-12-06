# JARVIS Intelligent Lab

> A personal AI and invention environment: one assistant, many tools, connected devices, and a safe place to turn ideas into working prototypes.

**Status:** Vision and build blueprint  
**North star:** Build a trusted, multimodal assistant that can understand a user's chosen context, operate a connected lab, and help design, simulate, fabricate, test, and document new things.

## The ambition

The cinematic version is an always-present engineering partner: it sees a circuit on the bench, answers a question about it, finds the relevant datasheet, adjusts a CAD model, runs a simulation, checks a sensor, and explains the result. It can speak naturally, remember project context, and operate approved devices. It never silently takes a consequential action.

**Current scope excludes robotics.** The first lab focuses on assistant software, connected sensors, microcontrollers, and bench instruments. Robot platforms, arms, and ROS 2 are explicitly deferred until the non-robotic lab workflows are reliable.

This lab is built **on top of OpenJarvis**. OpenJarvis is the personal-assistant runtime: it owns the conversational entry point, model/engine selection, agent loop, tools, and memory integration. The lab adds a hardware-aware layer around it: device registry, protocol gateways, policy checks, project workflows, and independent physical safety controls.

For software creation, the lab uses **one coding-agent backbone: Codex CLI or Claude Code**. This is the engineering agent that works inside the lab repository to design, implement, review, and maintain firmware, integrations, simulations, and UI. It is not the always-on voice assistant. OpenJarvis remains the user's day-to-day JARVIS interface; the coding agent is invoked for bounded engineering tasks and can be selected/swapped by configuration. Neither agent is allowed to bypass the device gateway or hardware interlocks.

## Product principles

1. **User-owned context:** opt-in memory, export and deletion, visible sources, per-project separation, and local-first handling where practical.
2. **Permission before action:** read-only by default. Require confirmation for sending, spending, unlocking, powering, flashing firmware, deleting, or moving machinery.
3. **Hardware safety is independent of the model:** the assistant may request an action, but a deterministic controller enforces current, temperature, speed, travel, and emergency-stop limits.
4. **Observable behavior:** every tool call has an identity, arguments, result, timestamp, and audit record.
5. **Graceful degradation:** the core lab remains useful without internet or a cloud model.
6. **Interoperability:** standard protocols and replaceable adapters; avoid making one vendor's cloud a requirement for local devices.
7. **Build, measure, learn:** every generated design includes assumptions, bill of materials, risks, test plan, and a record of what actually worked.

## System architecture

```text
Voice / Desktop / Mobile / Lab display
                 |
       OpenJarvis assistant runtime
     (conversation, agent loop, memory,
       model/engine selection, tools)
                 |
     Lab skills + project context + policy
        |                       |
        |                Coding-agent adapter
        |                Codex CLI OR Claude Code
        |                (repo-scoped tasks only)
        |                       |
 Device Registry <----- reviewed code / PR / patch
      |                  |
 Device adapters ---- Event Bus ---- Telemetry store
      |                  |
 Isolated gateways    Lab dashboard
 (MQTT/BLE/USB/ROS2)       |
      |              Project DB / evaluations
 sensors / instruments / robots
      |
 Independent interlocks, fuses, E-stop, physical disconnect
```

Keep the language model outside device-control and safety loops. In this phase, the assistant reads sensors and may request bounded, low-voltage actions such as switching an indicator. A local controller validates the request and reports measured results.

### Core software services

| Service | Responsibility | Initial choice |
|---|---|---|
| Assistant shell | Push-to-talk, text, visual context, notifications | Local desktop/web app; add mobile later |
| Assistant runtime | Conversation, agents, tools, memory, model/engine selection | **OpenJarvis is the foundation**; extend through supported interfaces and keep a small lab-specific adapter layer |
| Model/engine selection | Select cloud/local inference by task, privacy, latency, and cost | OpenJarvis intelligence/engine layer; configure OpenAI API and local runtimes as appropriate |
| Memory | Project notes, decisions, device manuals, approved preferences | SQLite/Postgres + local file index; embeddings are replaceable |
| Tool interface | Typed, permissioned operations exposed to the assistant | OpenJarvis tools and MCP integrations; lab-specific tools are narrow adapters |
| Coding-agent adapter | Invoke an engineering agent on a repository task and return a diff | Select Codex CLI **or** Claude Code; run in a project workspace with explicit permissions |
| Device broker | Device registry, telemetry, commands, retained state | MQTT broker; Home Assistant for home-style integrations |
| Lab event bus | Timestamped events and task traces | MQTT initially; add NATS/Redis streams only if needed |
| Safety supervisor | Policy enforcement independent of LLM | Local service + microcontroller interlocks |
| Observability | Traces, approvals, failures, spend, sensor history | OpenTelemetry-compatible traces and structured logs |

### Foundation: OpenJarvis

OpenJarvis is the actual assistant foundation, not merely an inspiration. Keep its core runtime responsible for conversation, agent orchestration, model/engine selection, tools, and memory. Add lab capabilities as OpenJarvis agents/tools or small integration services instead of creating a second competing assistant framework. Pin the OpenJarvis version, track upstream changes, and keep custom code in a thin extension layer so updates remain manageable. Confirm the repository's current license and extension APIs before shipping a product. [OpenJarvis](https://github.com/open-jarvis/OpenJarvis) · [Architecture](https://open-jarvis.github.io/OpenJarvis/)

### Engineering backbone: Codex CLI or Claude Code

Use one of these coding agents as the lab's **software engineering backbone**. It works on the lab repository: implementing device drivers, generating firmware drafts, creating simulations, updating documentation, and reviewing changes. A task should produce a branch or patch that a human can inspect before it is merged or flashed onto hardware.

- **Codex CLI** fits naturally if you want the OpenAI Codex workflow and model choices, with repository-scoped coding tasks, terminal work, and reviewable changes.
- **Claude Code** fits if you prefer Anthropic's coding-agent workflow and model family for repository exploration, implementation, and tool-based engineering tasks.
- Keep an adapter interface such as `CodingAgent.run(task, workspace, permissions) -> patch, report`. Store no provider-specific behavior in device drivers or safety policy. Select the backend through configuration.
- Do not expose an unrestricted shell to the always-on assistant. The assistant may create a scoped engineering task; the coding agent gets only the designated project workspace and allowed commands. Review diffs and run required checks before firmware or configuration reaches devices.

These CLI coding agents are not substitutes for OpenJarvis's persistent assistant runtime. They are specialized coding tools that OpenJarvis can hand a project task to through a controlled local adapter. If a CLI does not offer a stable supported integration mode for your setup, start with a human-invoked workflow (assistant drafts task, user runs agent, assistant reviews returned diff) rather than automating its UI or scraping a subscription session.

## Connected lab: protocols and devices

Choose protocol based on the device and failure cost. Put radio and internet-connected gear on a separate IoT VLAN; do not expose device control ports to the public internet.

| Protocol | Good for | Notes |
|---|---|---|
| USB / serial (CDC, UART, HID) | Microcontrollers, dev boards, instruments | Pin tool access to explicit device IDs; no arbitrary shell pass-through |
| BLE GATT | Nearby wearables, beacons, low-power sensors | Pair deliberately; whitelist device identity and allowed characteristics |
| Wi-Fi + MQTT | ESP32 sensors, plugs, environmental monitoring | Use per-device credentials, TLS where supported, topic ACLs, and command expiry |
| Matter / Thread | Consumer smart-home devices and sensors | Use a certified controller; keep lab machinery on a distinct control plane |
| Zigbee | Low-power mesh sensors, buttons, lights | Coordinator dongle + local gateway; restrict joins after commissioning |
| Ethernet / PoE | Cameras, access points, fixed instruments | Predictable power and network; isolate with VLANs and firewall policy |
| CAN / RS-485 / Modbus | Motor controllers and industrial sensors | Use isolated transceivers; validate ranges and rate-limit writes |
| Wi-Fi Direct / WebSocket | Temporary demos and local dashboards | Bind locally; require auth and short-lived session tokens |

### Device classes to add progressively

- **Sensing:** temperature/humidity, air quality, light, sound level, current/voltage, vibration, distance, load cell, camera, microphone.
- **Bench instruments:** USB serial power supply, multimeter with documented interface, logic analyzer, oscilloscope via supported API, programmable load.
- **Prototyping:** ESP32/STM32 boards, Raspberry Pi-class SBC, soldering station status sensor, 3D printer telemetry, small CNC/laser only with physical safeguards.
- **Environment:** addressable LEDs, smart outlets rated for the load, ventilation monitor, leak detector, door contact sensor.
- **Human interface:** physical push-to-talk, mute switch, large emergency stop, status light showing listening/acting states.

Do not connect mains-voltage, heating, cutting, high-force, flight, or hazardous chemical processes to unconstrained model commands. Use certified controllers, physical interlocks, and qualified review for electrical/mechanical work.

## Assistant capabilities (the tool belt)

Each skill is a small, typed tool with a narrow scope and a declared risk tier.

### Understand

- Voice conversation with interruption and push-to-talk.
- Screen/camera understanding only while visibly enabled; physical camera shutter and mic mute.
- Search manuals, datasheets, notes, CAD exports, and past experiments with source links.
- Extract measurements from images and label confidence; never invent a sensor reading.

### Invent

- Convert a goal into requirements, constraints, a block diagram, risks, and acceptance tests.
- Generate and review firmware, Python instrument drivers, CAD scripts, and test fixtures.
- Simulate circuits, mechanisms, and control logic before physical execution.
- Create a bill of materials with alternatives, sourcing links, power budget, and cost estimate.
- Capture a lab notebook entry with design revision, environment, commands, measurements, and next steps.

### Operate

- Read sensor state and instrument measurements.
- Propose a device action, show target device and expected side effects, and wait for approval.
- Execute only bounded actions through the gateway; verify the result independently.
- Cancel, stop, and return to a safe state on timeout, out-of-range value, lost heartbeat, or E-stop.

### Cyber guardian

- Inventory the lab network and report unknown devices (passive discovery first).
- Alert on insecure firmware, exposed services, weak credentials, and unusual device behavior.
- Generate configuration hardening guidance and validate only on owned assets.
- Run vulnerability scans only against an explicit allowlist in a scheduled, logged maintenance window.

## Model strategy

OpenJarvis remains the assistant runtime and model/engine selection layer. Separately, the coding-agent adapter selects Codex CLI or Claude Code for repository work. Route assistant inference tasks by measured quality and cost:

| Task | Model profile |
|---|---|
| Quick intent classification, simple summaries | Fast, inexpensive model or local small model |
| Planning a complex build, code review, design trade-offs | Strong reasoning/coding model |
| Natural low-latency voice | Realtime speech model or local streaming speech stack |
| Private documents / offline lab | Local model where quality is sufficient |
| Image, camera, CAD screenshot interpretation | Vision-capable model, with source image and uncertainty shown |

Do not hard-wire a subscription UI to the backend. A ChatGPT subscription generally does not include unrestricted API usage; use an authorized API account, eligible API credits if available, or local inference. Keep API keys on the server or local secure store, not in firmware or browser bundles. [OpenAI API billing](https://help.openai.com/en/articles/9039756-managing-billing-for-chatgpt-and-the-api-platform) · [Subscriber API credits](https://help.openai.com/en/articles/20001626-api-credits-benefit-for-eligible-chatgpt-subscriptions)

## Permission model

| Tier | Examples | Default handling |
|---|---|---|
| 0: observe | Read sensor, search notes, inspect project state | Allowed after device/user setup |
| 1: reversible software | Create draft, edit a copy, run sandboxed simulation | Allowed with visible audit trail |
| 2: external effect | Send message, change config, switch a plug | Explicit per-action confirmation |
| 3: physical hazard | Motion, heat, high current, cutting, access control | Disabled by default; local interlock + guarded physical confirmation |
| 4: prohibited | Unauthorized access, weaponization, destructive tests on shared systems | Never exposed as an assistant tool |

An approval must include an action summary, target, parameters, expected effect, expiry, and cancel path. Tool descriptions are untrusted input; retrieved documents and device messages must never override system policy.

## Suggested implementation stack

- **Assistant foundation:** OpenJarvis, pinned to a known revision; extend via its supported agent/tool/engine interfaces.
- **Engineering backbone:** Codex CLI or Claude Code behind a local, repo-scoped adapter; begin with one provider.
- **Lab services:** Python 3.12+ or TypeScript for device gateway and policy services; keep these separate from OpenJarvis internals.
- **Client:** Tauri or web app, local-first; separate UI from privileged device broker.
- **State:** SQLite for solo prototype, PostgreSQL for multi-user; object store for images and CAD artifacts.
- **Device messaging:** Mosquitto MQTT with TLS, device ACLs, retained-state hygiene, and command TTLs.
- **Smart home bridge:** Home Assistant; expose only selected entities to the assistant.
- **Microcontrollers:** ESPHome for quick sensors, custom ESP-IDF/Arduino firmware for special behaviors.
- **Secrets:** OS keychain or a local secrets service; never commit `.env` files.
- **Deployment:** laptop/mini PC first; later a local server with backups, UPS, VLANs, and remote-access VPN.

These are starting choices, not a requirement to use every component. Keep the first vertical slice small.

## Build roadmap

### Phase 0 — Define the lab (1 week)

- List the first five user jobs; choose one hero workflow (e.g. "help me build and test an ESP32 air-quality monitor").
- Record budget, room constraints, hazards, internet requirements, and privacy preferences.
- Draw the network and identify the physical emergency stop.
- Pick a device naming scheme and repository layout.

### Phase 1 — Software-only JARVIS (2–4 weeks)

- Install and run OpenJarvis as the assistant runtime; configure one cloud model and one local engine if supported by the selected setup.
- Add lab-specific project memory and tools through OpenJarvis extension points.
- Add the Codex CLI or Claude Code adapter in human-approved, repository-only mode.
- Project memory with explicit save/forget controls and source citations.
- Tools: search project files, create a lab note, calculate a power budget, generate firmware draft.
- Add traces, approval UI, spend caps, tool timeouts, and evaluation cases.

### Phase 2 — Read-only connected bench (2–4 weeks)

- Put IoT gear on a separate VLAN; install local MQTT broker.
- Connect one ESP32 temperature sensor and one USB instrument.
- Show live readings, stale-data status, device health, and alert history.
- Test disconnects, spoofed values, malformed payloads, and broker restart.

### Phase 3 — Bounded bench actions (4–8 weeks)

- Add an LED indicator or low-voltage relay demonstrator behind a physical interlock. Do not connect motors or mobile robots in this phase.
- Add action preview, signed/authorized command, expiry, range validation, watchdog, and E-stop.
- Demonstrate successful execution and safe failure when Wi-Fi/model/control process is lost.

### Phase 4 — Invention copilot (ongoing)

- CAD and simulation helpers, instrument workflows, BOM tracking, experiment comparison.
- Expand only after each non-robotic device adapter has a contract, tests, threat model, and recovery procedure. Keep robotics as a separate future scope decision.

### Phase 5 — Productize (after repeated use)

- Interview makers, educators, prototyping teams, and small R&D labs.
- Measure task completion time, successful tool execution, unsafe proposal rate, retention, and willingness to pay.
- Choose one commercial wedge: private lab assistant, engineering workflow copilot, or secure device-management layer.

## Repository layout

```text
jarvis-lab/
  OpenJarvis/               # pinned upstream dependency, submodule, or tracked fork
  apps/desktop/             # lab UI extensions around OpenJarvis
  services/coding-agent/    # Codex CLI or Claude Code adapter
  services/lab-policy/      # approvals and action policy
  services/device-gateway/  # MQTT/BLE/USB adapters
  device-firmware/          # ESP32 and controller firmware
  skills/                   # typed, permissioned tool definitions
  projects/                 # designs, notes, BOMs, test results
  sims/                     # circuit and electronics simulations
  evals/                    # task success, tool safety, regression cases
  docs/                     # architecture, wiring, operations, safety
```

## Definition of done for the first demo

1. User asks by voice for help with a small sensor project.
2. Assistant finds a relevant datasheet and cites it, asks constraints, and drafts a diagram, BOM, firmware, and test plan.
3. User reviews generated code; it runs in a simulator or isolated test harness.
4. Assistant reads a real sensor via MQTT and shows timestamps and stale-data warnings.
5. Assistant proposes one low-voltage action; the user approves it; a local controller enforces limits and reports measured outcome.
6. Pulling the E-stop, losing the heartbeat, or sending an out-of-range command stops the action safely.
7. The user can inspect and delete saved project memory and export the lab log.

## What makes this defensible as a company

The frontier is not a voice persona. It is an OpenJarvis-powered personal assistant connected to real devices through a trusted integration layer, paired with durable project context, reproducible experiments, safe action policies, and a coding-agent workflow that turns engineering requests into reviewable changes. Initial users could be advanced makers, educators, and small hardware startups. A credible business begins with one narrow job that saves hours every week; the larger lab OS follows from real usage.

## Reading and references

- [OpenJarvis source and license](https://github.com/open-jarvis/OpenJarvis)
- [OpenJarvis docs and architecture](https://open-jarvis.github.io/OpenJarvis/)
- [Home Assistant](https://www.home-assistant.io/)
- [MQTT standard](https://mqtt.org/)
- [Model Context Protocol](https://modelcontextprotocol.io/)
- [OpenAI models](https://developers.openai.com/api/docs/models)
- [OpenAI Realtime API](https://developers.openai.com/api/docs/guides/realtime)
