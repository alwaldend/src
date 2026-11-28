"""Query and stop the QEMU guest associated with the current run directory."""

import argparse
import contextlib
import json
import pathlib
import re
import socket
import typing


def _response(stream: typing.BinaryIO) -> object:
    """Read the next QMP response, skipping asynchronous events."""
    line: bytes
    while line := stream.readline():
        message: dict[str, object] = json.loads(line)
        if "return" in message:
            return message["return"]
        if "error" in message:
            raise RuntimeError(f"QMP returned {message['error']}")
    raise RuntimeError("QMP closed before returning a response")


def _execute(stream: typing.BinaryIO, **command: object) -> object:
    """Send a command to QMP and read its response."""
    stream.write(json.dumps(command).encode() + b"\n")
    stream.flush()
    return _response(stream)


def _ssh_port(stream: typing.BinaryIO) -> str:
    """Find the run's loopback port forwarded to guest SSH."""
    report: object = _execute(
        stream,
        execute="human-monitor-command",
        arguments={"command-line": "info usernet"},
    )
    if not isinstance(report, str):
        raise RuntimeError("QEMU did not return the user network report")
    forwarded_ports: list[str] = re.findall(
        r"(?m)^\s*TCP\[HOST_FORWARD\]\s+\d+\s+127\.0\.0\.1\s+(\d+)\s+\S+\s+22\s",
        report,
    )
    if len(forwarded_ports) != 1:
        raise RuntimeError(
            "Expected one loopback forwarding rule for guest SSH"
        )
    return forwarded_ports[0]


def _main() -> None:
    """Read the port or request shutdown through the private monitor."""
    parser: argparse.ArgumentParser = argparse.ArgumentParser(
        description=__doc__
    )
    parser.add_argument("command", choices=("ssh-port", "quit"))
    arguments: argparse.Namespace = parser.parse_args()
    with socket.socket(socket.AF_UNIX) as monitor:
        monitor.settimeout(10)
        try:
            monitor.connect("qmp.sock")
        except (FileNotFoundError, ConnectionRefusedError):
            if arguments.command == "quit":
                pathlib.Path("qmp.sock").unlink(missing_ok=True)
                return
            raise
        with monitor.makefile("rwb") as stream:
            greeting: dict[str, object] = json.loads(stream.readline())
            if "QMP" not in greeting:
                raise RuntimeError(
                    "The guest socket did not send a QMP greeting"
                )
            _execute(stream, execute="qmp_capabilities")
            if arguments.command == "ssh-port":
                print(_ssh_port(stream))
                return
            _execute(stream, execute="quit")
            with contextlib.suppress(ConnectionResetError):
                stream.read()
            print("stopped")


if __name__ == "__main__":
    _main()
