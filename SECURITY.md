# Local data and security reports

The controller binds an HTTP listener to a random port on IPv4 loopback. A random per-session token authorizes display, settings and exit requests. The browser removes the URL fragment after opening the panel. The URL printed by `deskflow-switch url` grants access to the current controller. Never forward the port, publish the URL or include it in a screenshot.

The user configuration contains monitor identifiers, labels, the Deskflow log path and computer names. Session metadata lives in the user's cache under `Deskflow Monitor Switch/sessions`. Processes with access to the same user account can access that metadata. Use only trusted applications in that account.

The default controller reads new lines from the selected local Deskflow server log. Click mode observes left-button presses. The optional Windows shortcuts use OS hotkey registration. The controller has no keyboard recording, remote analytics or cloud sync. Runtime display access depends on the OS and on the selected local DDC backend.

The KTC kit is separate. It carries the existing Deskflow connection over Classic Bluetooth, authenticating the pairing before allowing the local stream. Keep Deskflow TLS and fingerprint verification enabled. Store `pair.conf` and `direct.conf` privately on both computers. If pairing material is exposed, stop the helpers, revoke the old pairing on both computers and generate a new one. Do not reuse leaked credentials.

For a security-sensitive issue, use [private vulnerability reporting](https://github.com/mouseshuo/deskflow-monitor-switch/security/advisories/new) when available. Please include the version, operating system, steps with a virtual monitor when possible, and expected behavior. Exclude tokens, addresses, device serials, usernames, log files, certificates and pairing material. For ordinary bugs, a short redacted report in the issue tracker is enough.
