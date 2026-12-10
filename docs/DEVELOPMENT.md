# Development

## Requirements

In addition to the [build requirements](../README.md#building):

- Podman (for integration tests and the interactive environment)

## Development commands

| Command                  | Description                                       |
| ------------------------ | ------------------------------------------------- |
| `make build`             | Build the application.                            |
| `make test`              | Run unit tests with the race detector.            |
| `make coverage`          | Generate and display test coverage.               |
| `make clean`             | Remove generated build artifacts.                 |
| `make integration-build` | Build the application and integration test image. |
| `make integration-test`  | Run the integration tests.                        |
| `make start`             | Start the interactive environment.                |
| `make shell`             | Open a shell in the running container.            |
| `make stop`              | Stop and remove the interactive environment.      |

Generated build artifacts are stored in the `bin/` directory.

## Interactive environment

The interactive environment runs in an isolated container with D-Bus and Avahi, allowing manual testing and debugging without modifying the host configuration.

Start the environment:

```sh
make start
```

Open a shell:

```sh
make shell
```

Run the application using the integration configuration fixtures:

```sh
cd /workspace/integration/fixtures
/workspace/bin/avahi-aliases
```

Additional shells can be opened by running `make shell` from another terminal.

The binary and integration fixtures are mounted from the host, allowing the application to be rebuilt without rebuilding the container image.

Stop the environment when finished:

```sh
make stop
```

## Integration tests

The integration tests run in an isolated Debian container with D-Bus and Avahi. They verify alias registration, mDNS resolution and graceful shutdown using an unprivileged application process.

To run the integration tests:

```sh
make integration-test
```

The test environment is created and removed automatically. No host Avahi configuration or privileged container is required.

Integration test scripts and configuration fixtures are located in `tests/integration/`.

Podman is currently the supported container engine.
