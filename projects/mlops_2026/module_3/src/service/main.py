"""Create the taxi fare application and serve it with Gunicorn."""

import collections.abc
import os

import fastapi
from gunicorn.app import base

from src.service import app, predictor


class _GunicornApplication(base.BaseApplication):
    """Serve the constructed FastAPI application with Gunicorn."""

    def __init__(self, application: fastapi.FastAPI) -> None:
        """Attach the application before initializing the server."""
        self._application: fastapi.FastAPI = application
        """ASGI application supplied to the worker."""
        super().__init__()

    def load_config(self) -> None:
        """Configure the listener and its single ASGI worker."""
        self.cfg.set("bind", os.environ.get("MODULE_3_BIND", "0.0.0.0:32000"))
        self.cfg.set("workers", 1)
        self.cfg.set("worker_class", "asgi")
        self.cfg.set("asgi_lifespan", "on")

    def load(self) -> fastapi.FastAPI:
        """Return the ASGI application for the worker to serve."""
        return self._application


def create_app(
    load_model: collections.abc.Callable[[], predictor.FareModel] = (
        predictor.load_model
    ),
) -> fastapi.FastAPI:
    """Create an independent taxi fare application."""
    return app.TaxiApplication(load_model).app


def main() -> None:
    """Create the ASGI application and serve it through Gunicorn's API."""
    _GunicornApplication(create_app()).run()


if __name__ == "__main__":
    main()
