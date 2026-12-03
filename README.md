# classload

Load and stress testing for systems you own. One static Go binary, tests as YAML files, pass/fail exit codes for CI. HTTP, WebSocket, GraphQL and gRPC steps.

```sh
classload mock                         # terminal 1: a local target, nothing leaves your machine
classload run examples/local.yaml      # terminal 2: 20 virtual users for 5 seconds
```

## Start here on Windows

You downloaded `classload-windows-amd64.exe`. It is one portable file: no installer, no setup, no folder of extras. Put it wherever you like.

1. Open the folder that holds the file in File Explorer.
2. Click the address bar at the top, type `powershell` and press Enter. A terminal opens in that folder.
3. Run:

   ```powershell
   .\classload-windows-amd64.exe serve
   ```

4. It prints the address it is listening on (`127.0.0.1` and a port). Open that address in your browser: that is the live dashboard, and you can start and stop a run from it.

To watch a test run without setting anything up, open a second terminal the same way and run `mock` in one window and `run examples\local.yaml` in the other:

```powershell
.\classload-windows-amd64.exe mock
.\classload-windows-amd64.exe run examples\local.yaml
```

`classload --help` lists every command. Double-clicking the file used to flash a window and vanish; it now prints what the program is and the commands above, and waits for Enter before closing. It is a command-line tool, so it always needs a command to do anything.

![A passing run](docs/img/qs-run.png)

Output shows latency twice: **response** (measured from when the request was due to start, which counts queueing) and **service** (send to last byte). They differ when the target falls behind. See [reference](docs/reference.md#latency).

## Live dashboard

`classload serve` opens a local panel that shows a run while it happens: requests per second, latency percentiles, error rate, active VUs, throughput, the response mix and each threshold's verdict. Start and stop from the panel, or start from the CLI and watch.

![The live dashboard during a run](docs/img/dashboard-live-1440.png)

It is the same single binary, with no Node and no cloud, and it stacks into one column on a narrow screen:

<img src="docs/img/dashboard-live-390.png" width="300" alt="The dashboard at phone width">

## Safety first

classload only sends traffic to `localhost` unless you say otherwise, and saying otherwise takes three separate confirmations: `safety.i_own_this: true` and `safety.host` in the test file, `--yes <host:port>` on the command line, and `--allow <host>`. Hard caps (1000 VUs, 1000 iterations/s, 2000 requests/s, 1 hour) lift only with an explicit flag. There is no default config for any real site. Test only systems you own or have written permission to test.

![A refused run](docs/img/refuse.png)

## Docs

- [Quickstart](docs/quickstart.md): first run, thresholds, CI gate in five minutes
- [Scenarios](docs/scenarios.md), [templates](docs/templates.md), [mock](docs/mock.md), [check](docs/check.md), [migration](docs/migration.md), [performance tips](docs/performance-tips.md)
- [Reference](docs/reference.md): every command, flag, test-file field, check and metric
- [Cookbook](docs/cookbook.md): login journey, feeders, open arrival rate, regression gate, curl import, live dashboard, security check
- [FAQ](docs/faq.md): coordinated omission, exit codes, what classload does not do
- [Importers](docs/importers.md), [Cluster](docs/CLUSTER.md)
- [Changelog](CHANGELOG.md)
- [Architecture](docs/ARCHITECTURE.md), [feature status](docs/parity.md)

Every command and output in these docs was run against the built-in mock. Docs list only what runs in the current build; see "Status of this build" in the reference.

## What it will not do

Managed multi-region cloud load zones, SAP/Citrix/RDP/Oracle protocols, real-browser load at scale, millions of managed VUs, vendor support. If you need those, use a paid product.

Made by Lumiocraft - https://github.com/lumiocraft
